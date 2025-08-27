package caddyup_test

import (
	"testing"

	"github.com/caddyserver/caddy/v2/caddytest"
	_ "github.com/ocyss/caddy-uri-proxy"
)

// TODO

func TestUriProxyWithoutEntrance(t *testing.T) {
	server := caddytest.NewTester(t)
	server.InitServer(`
		:8080 {
			uri_proxy
		}
	`, "caddyfile")
}
