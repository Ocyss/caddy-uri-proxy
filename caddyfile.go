package caddyup

import (
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/caddyserver/caddy/v2"
	"github.com/caddyserver/caddy/v2/caddyconfig/caddyfile"
	"go.uber.org/zap"
)

type UriProxy struct {
	Entrance  *string       `json:"entrance,omitempty"`
	Privacy   bool          `json:"privacy,omitempty"`
	Timeout   time.Duration `json:"timeout,omitempty"`
	UserAgent *string       `json:"user_agent,omitempty"`

	ctx    caddy.Context
	client *http.Client
	logger *zap.Logger
}

func (h *UriProxy) UnmarshalCaddyfile(d *caddyfile.Dispenser) error {
	h.Privacy = true
	h.Timeout = time.Duration(60 * time.Second)

	for d.Next() {

		if d.NextArg() {
			v := d.Val()
			h.Entrance = &v
		}

		for nesting := d.Nesting(); d.NextBlock(nesting); {
			switch d.Val() {
			case "entrance":
				if !d.NextArg() {
					return d.ArgErr()
				}
				v := d.Val()
				h.Entrance = &v
			case "privacy":
				if !d.NextArg() {
					return d.ArgErr()
				}
				p, err := strconv.ParseBool(d.Val())
				if err != nil {
					return d.Errf("invalid privacy value: %s", d.Val())
				}
				h.Privacy = p
			case "timeout":
				if !d.NextArg() {
					return d.ArgErr()
				}
				v := d.Val()
				dur, err := time.ParseDuration(v)
				if err != nil {
					return d.Errf("invalid timeout value: %s", v)
				}
				h.Timeout = dur
			case "user_agent":
				if !d.NextArg() {
					return d.ArgErr()
				}
				v := d.Val()
				h.UserAgent = &v
			default:
				return d.Errf("unknown directive: %s", d.Val())
			}
		}
	}
	return nil
}

func (h *UriProxy) Validate() error {
	if h.Entrance != nil {
		if len(*h.Entrance) > 32 {
			return fmt.Errorf("entrance path too long, maximum length is 32 characters")
		}
	}
	return nil
}
