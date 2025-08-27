package caddyup

import (
	"github.com/caddyserver/caddy/v2"
	"github.com/caddyserver/caddy/v2/caddyconfig/caddyfile"
	"github.com/caddyserver/caddy/v2/caddyconfig/httpcaddyfile"
	"github.com/caddyserver/caddy/v2/modules/caddyhttp"
)

func init() {
	caddy.RegisterModule(UriProxy{})
	httpcaddyfile.RegisterHandlerDirective("uri_proxy", parseCaddyfile)
	httpcaddyfile.RegisterDirectiveOrder("uri_proxy", httpcaddyfile.After, "file_server")
}

func (UriProxy) CaddyModule() caddy.ModuleInfo {
	return caddy.ModuleInfo{
		ID:  "http.handlers.uri_proxy",
		New: func() caddy.Module { return new(UriProxy) },
	}
}

func parseCaddyfile(h httpcaddyfile.Helper) (caddyhttp.MiddlewareHandler, error) {
	var m UriProxy
	err := m.UnmarshalCaddyfile(h.Dispenser)
	return m, err
}

var (
	_ caddy.Provisioner           = (*UriProxy)(nil)
	_ caddy.Validator             = (*UriProxy)(nil)
	_ caddyhttp.MiddlewareHandler = (*UriProxy)(nil)
	_ caddyfile.Unmarshaler       = (*UriProxy)(nil)
)
