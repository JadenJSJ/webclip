package main

import "testing"

func TestDefaultHealthURLUsesConfiguredPort(t *testing.T) {
	t.Setenv("WEBCLIP_ADDR", "0.0.0.0:9090")
	if got := defaultHealthURL(); got != "http://127.0.0.1:9090/healthz" {
		t.Fatalf("health URL = %q", got)
	}
}
