package main

import (
	"context"
	"embed"
	"encoding/json"
	"flag"
	"fmt"
	"io/fs"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gorusys/chainwatch/internal/agent"
	"github.com/gorusys/chainwatch/internal/api"
	"github.com/gorusys/chainwatch/internal/config"
	"github.com/gorusys/chainwatch/internal/metrics"
	"github.com/gorusys/chainwatch/internal/notify"
	"github.com/gorusys/chainwatch/internal/store"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

//go:embed web/*
var webFS embed.FS

func main() {
	if len(os.Args) < 2 {
		printUsage()
		os.Exit(2)
	}
	cmd := os.Args[1]
	rest := os.Args[2:]
	fs := flag.NewFlagSet(cmd, flag.ExitOnError)
	configPath := fs.String("config", "", "Path to YAML config file")
	jsonOut := fs.Bool("json", false, "Output as JSON (for check command)")
	if err := fs.Parse(rest); err != nil {
		printUsage()
		os.Exit(2)
	}

	switch cmd {
	case "validate-config":
		if *configPath == "" {
			fmt.Fprintln(os.Stderr, "validate-config requires --config")
			os.Exit(2)
		}
		cfg, err := config.Load(*configPath)
		if err != nil {
			fmt.Fprintln(os.Stderr, "load config:", err)
			os.Exit(1)
		}
		if err := config.Validate(cfg); err != nil {
			fmt.Fprintln(os.Stderr, "invalid config:", err)
			os.Exit(1)
		}
		fmt.Println("Config valid.")
	case "check":
		if *configPath == "" {
			fmt.Fprintln(os.Stderr, "check requires --config")
			os.Exit(2)
		}
		if err := runCheck(*configPath, *jsonOut); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	case "serve":
		if *configPath == "" {
			fmt.Fprintln(os.Stderr, "serve requires --config")
			os.Exit(2)
		}
		if err := runServe(*configPath); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	default:
		fmt.Fprintf(os.Stderr, "unknown command: %s\n", cmd)
		printUsage()
		os.Exit(2)
	}
}

func printUsage() {
	fmt.Fprintf(os.Stderr, "Usage: chainwatch <command> [options]\n")
	fmt.Fprintf(os.Stderr, "  validate-config --config <path>\n")
	fmt.Fprintf(os.Stderr, "  check --config <path> [--json]\n")
	fmt.Fprintf(os.Stderr, "  serve --config <path>\n")
}

func runCheck(configPath string, jsonOut bool) error {
	cfg, err := config.Load(configPath)
	if err != nil {
		return fmt.Errorf("load config: %w", err)
	}
	if err := config.Validate(cfg); err != nil {
		return fmt.Errorf("validate: %w", err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	results := agent.RunOnce(ctx, cfg)
	if jsonOut {
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		return enc.Encode(map[string]interface{}{"status": results})
	}
	// Table
	fmt.Printf("%-18s %-8s %-6s %10s %12s %6s\n", "CHAIN", "TYPE", "STATUS", "LATENCY_MS", "HEIGHT/SLOT", "PEERS")
	fmt.Printf("%s\n", "----------------------------------------------------------------------------")
	for _, s := range results {
		status := "OK"
		if !s.Healthy {
			status = "FAIL"
		}
		ht := s.BlockHeight
		if ht == 0 {
			ht = s.Slot
		}
		fmt.Printf("%-18s %-8s %-6s %10d %12d %6d\n", s.ChainName, s.Type, status, s.LatencyMs, ht, s.PeerCount)
	}
	return nil
}

func runServe(configPath string) error {
	cfg, err := config.Load(configPath)
	if err != nil {
		return fmt.Errorf("load config: %w", err)
	}
	if err := config.Validate(cfg); err != nil {
		return fmt.Errorf("validate: %w", err)
	}
	st := store.New()
	discord := notify.NewDiscord(cfg.Discord.WebhookURL, cfg.Discord.Mention)
	metrics.SetBuildInfo("dev", "none", "unknown")
	runner := agent.NewRunner(cfg, st, discord, metrics.Collector{})
	apiServer := api.NewServer(cfg, st)

	topMux := http.NewServeMux()
	metricsPath := cfg.Server.MetricsPath
	if metricsPath == "" {
		metricsPath = "/metrics"
	}
	topMux.Handle(metricsPath, promhttp.Handler())
	topMux.HandleFunc("/healthz", apiServer.ServeHTTP)
	topMux.HandleFunc("/v1/", func(w http.ResponseWriter, r *http.Request) { apiServer.ServeHTTP(w, r) })
	webRoot, err := fs.Sub(webFS, "web")
	if err != nil {
		return fmt.Errorf("embed web: %w", err)
	}
	webHandler := http.FileServer(http.FS(webRoot))
	topMux.Handle("/index.html", webHandler)
	topMux.Handle("/app.js", webHandler)
	topMux.Handle("/", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			apiServer.ServeHTTP(w, r)
			return
		}
		// Serve index.html directly to avoid any redirect (ERR_TOO_MANY_REDIRECTS)
		index, err := fs.ReadFile(webRoot, "index.html")
		if err != nil {
			http.Error(w, "not found", http.StatusNotFound)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.WriteHeader(http.StatusOK)
		if _, err := w.Write(index); err != nil {
			log.Printf("write index: %v", err)
		}
	}))

	addr := fmt.Sprintf("%s:%d", cfg.Server.Host, cfg.Server.Port)
	log.Printf("chainwatch listening on http://%s (dashboard at /)", addr)
	srv := &http.Server{Addr: addr, Handler: topMux}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	go func() {
		<-ctx.Done()
		if err := srv.Shutdown(context.Background()); err != nil && err != http.ErrServerClosed {
			fmt.Fprintf(os.Stderr, "server shutdown: %v\n", err)
		}
	}()
	go runner.Run(ctx)
	if cfg.Server.EnablePprof && cfg.Server.PprofBind != "" {
		go func() {
			if err := http.ListenAndServe(cfg.Server.PprofBind, nil); err != nil && err != http.ErrServerClosed {
				fmt.Fprintf(os.Stderr, "pprof listen: %v\n", err)
			}
		}()
	}
	return srv.ListenAndServe()
}
