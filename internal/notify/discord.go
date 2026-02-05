package notify

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strings"
	"time"
)

// Discord sends alerts via webhook.
type Discord struct {
	WebhookURL string
	Mention    string
	client     *http.Client
}

// NewDiscord creates a Discord notifier. Empty webhookURL disables sending.
func NewDiscord(webhookURL, mention string) *Discord {
	return &Discord{
		WebhookURL: strings.TrimSpace(webhookURL),
		Mention:    strings.TrimSpace(mention),
		client:     &http.Client{Timeout: 10 * time.Second},
	}
}

// Enabled returns true if webhook is configured.
func (d *Discord) Enabled() bool {
	return d.WebhookURL != ""
}

// MaskedURL returns a safe string for logging (e.g. "https://discord.com/.../***").
func MaskedURL(url string) string {
	s := strings.TrimSpace(url)
	if len(s) < 30 {
		return "***"
	}
	return s[:30] + "/***"
}

type discordPayload struct {
	Content string         `json:"content,omitempty"`
	Embeds  []discordEmbed `json:"embeds,omitempty"`
}

type discordEmbed struct {
	Title       string              `json:"title"`
	Description string              `json:"description"`
	Color       int                 `json:"color"`
	Fields      []discordEmbedField `json:"fields"`
	Timestamp   string              `json:"timestamp"`
}

type discordEmbedField struct {
	Name   string `json:"name"`
	Value  string `json:"value"`
	Inline bool   `json:"inline"`
}

func (d *Discord) send(content string, embed *discordEmbed) error {
	if !d.Enabled() {
		return nil
	}
	payload := discordPayload{Content: content}
	if embed != nil {
		embed.Timestamp = time.Now().UTC().Format(time.RFC3339)
		payload.Embeds = []discordEmbed{*embed}
	}
	body, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	req, err := http.NewRequest(http.MethodPost, d.WebhookURL, bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := d.client.Do(req)
	if err != nil {
		return err
	}
	defer func() { _ = resp.Body.Close() }() //nolint:errcheck // best-effort close after read
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("webhook status %d", resp.StatusCode)
	}
	return nil
}

// NotifyTransition implements agent.Notifier.
func (d *Discord) NotifyTransition(chainName, chainType, rpcURL string, healthy bool, latencyMs int64, blockOrSlot int64, errMsg string) {
	title := "Recovery"
	color := 0x00ff00
	if !healthy {
		title = "Chain Unhealthy"
		color = 0xff0000
	}
	msg := fmt.Sprintf("**%s** (%s)", chainName, chainType)
	if d.Mention != "" {
		msg = d.Mention + " " + msg
	}
	emb := &discordEmbed{
		Title:       title,
		Description: msg,
		Color:       color,
		Fields: []discordEmbedField{
			{Name: "Chain", Value: chainName, Inline: true},
			{Name: "Type", Value: chainType, Inline: true},
			{Name: "RPC", Value: MaskedURL(rpcURL), Inline: false},
			{Name: "Latency (ms)", Value: fmt.Sprintf("%d", latencyMs), Inline: true},
			{Name: "Height/Slot", Value: fmt.Sprintf("%d", blockOrSlot), Inline: true},
			{Name: "Error", Value: errMsg, Inline: false},
		},
	}
	if err := d.send(d.Mention, emb); err != nil {
		log.Printf("discord notify: %v", err)
	}
}

// NotifyLatencyCrit implements agent.Notifier.
func (d *Discord) NotifyLatencyCrit(chainName, chainType, rpcURL string, latencyMs int64) {
	msg := fmt.Sprintf("**Latency critical**: %s (%s) — %d ms", chainName, chainType, latencyMs)
	if d.Mention != "" {
		msg = d.Mention + " " + msg
	}
	emb := &discordEmbed{
		Title:       "High Latency",
		Description: msg,
		Color:       0xffa500,
		Fields: []discordEmbedField{
			{Name: "Chain", Value: chainName, Inline: true},
			{Name: "RPC", Value: MaskedURL(rpcURL), Inline: false},
			{Name: "Latency (ms)", Value: fmt.Sprintf("%d", latencyMs), Inline: true},
		},
	}
	if err := d.send("", emb); err != nil {
		log.Printf("discord notify: %v", err)
	}
}

// NotifyConsecutiveFailures implements agent.Notifier.
func (d *Discord) NotifyConsecutiveFailures(chainName, chainType, rpcURL string, count int) {
	msg := fmt.Sprintf("**Consecutive failures** (%d): %s (%s)", count, chainName, chainType)
	if d.Mention != "" {
		msg = d.Mention + " " + msg
	}
	emb := &discordEmbed{
		Title:       "Probe Failures",
		Description: msg,
		Color:       0xff0000,
		Fields: []discordEmbedField{
			{Name: "Chain", Value: chainName, Inline: true},
			{Name: "RPC", Value: MaskedURL(rpcURL), Inline: false},
			{Name: "Failures", Value: fmt.Sprintf("%d", count), Inline: true},
		},
	}
	if err := d.send("", emb); err != nil {
		log.Printf("discord notify: %v", err)
	}
}
