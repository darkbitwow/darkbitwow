package notify

import (
	"testing"
)

func TestMaskedURL(t *testing.T) {
	if out := MaskedURL(""); out != "***" {
		t.Errorf("empty: got %q", out)
	}
	short := "https://short"
	if out := MaskedURL(short); out != "***" {
		t.Errorf("short: got %q", out)
	}
	long := "https://discord.com/api/webhooks/123456/abcdef"
	out := MaskedURL(long)
	if len(out) < 30 || out[len(out)-3:] != "***" {
		t.Errorf("long: got %q", out)
	}
}

func TestNewDiscord_EmptyDisabled(t *testing.T) {
	d := NewDiscord("", "")
	if d.Enabled() {
		t.Fatal("expected disabled")
	}
}

func TestNewDiscord_Enabled(t *testing.T) {
	d := NewDiscord("https://discord.com/api/webhooks/x/y", "")
	if !d.Enabled() {
		t.Fatal("expected enabled")
	}
}
