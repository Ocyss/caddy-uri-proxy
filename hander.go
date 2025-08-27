package caddyup

import (
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/caddyserver/caddy/v2"
	"github.com/caddyserver/caddy/v2/modules/caddyhttp"
	"go.uber.org/zap"
)

func (h *UriProxy) Provision(ctx caddy.Context) error {
	h.ctx = ctx
	h.logger = ctx.Logger(h)

	transport := &http.Transport{
		Proxy:               http.ProxyFromEnvironment,
		MaxIdleConns:        50,
		MaxIdleConnsPerHost: 10,
		IdleConnTimeout:     60 * time.Second,
		TLSHandshakeTimeout: 10 * time.Second,
		DisableKeepAlives:   false,
		ForceAttemptHTTP2:   true,
	}

	h.client = &http.Client{
		Transport: transport,
		Timeout:   h.Timeout,
	}

	h.logger.Info(
		"uri_proxy module initialized",
		zap.Stringp("entrance", h.Entrance),
		zap.Bool("privacy", h.Privacy),
		zap.Duration("timeout", h.Timeout),
		zap.Stringp("user_agent", h.UserAgent),
	)

	return nil
}

func (h UriProxy) ServeHTTP(w http.ResponseWriter, r *http.Request, next caddyhttp.Handler) error {
	path := strings.TrimPrefix(r.URL.Path, "/")

	if h.Entrance != nil {
		if !strings.HasPrefix(path, *h.Entrance+"/") {
			return caddyhttp.Error(http.StatusNotFound, fmt.Errorf("Not Found"))
		}
		path = strings.TrimPrefix(path, *h.Entrance+"/")
	}

	targetURL, err := url.Parse(path)
	if err != nil {
		h.logger.Error("failed to parse target URL",
			zap.String("path", path),
			zap.Error(err))
		return caddyhttp.Error(http.StatusBadRequest, fmt.Errorf("invalid URL path: %s", path))
	}

	if targetURL.Scheme == "" {
		targetURL.Scheme = "https"
	}
	if targetURL.Scheme != "https" && targetURL.Scheme != "http" {
		h.logger.Debug("path is not a valid HTTP URL, passing to next handler",
			zap.String("path", path))
		return caddyhttp.Error(http.StatusNotFound, fmt.Errorf("Not Found"))
	}

	if r.URL.RawQuery != "" {
		if targetURL.RawQuery != "" {
			targetURL.RawQuery += "&" + r.URL.RawQuery
		} else {
			targetURL.RawQuery = r.URL.RawQuery
		}
	}

	proxyReq, err := http.NewRequestWithContext(r.Context(), r.Method, targetURL.String(), r.Body)
	if err != nil {
		h.logger.Error("failed to create proxy request",
			zap.String("target", targetURL.String()),
			zap.Error(err))
		return caddyhttp.Error(http.StatusInternalServerError, fmt.Errorf("failed to create proxy request: %v", err))
	}

	for key, values := range r.Header {
		switch key {
		case "Host", "Connection", "Proxy-Connection", "Upgrade", "Proxy-Authorization":
			continue
		}
		for _, value := range values {
			proxyReq.Header.Add(key, value)
		}
	}

	if !h.Privacy {
		if clientIP := r.Header.Get("X-Forwarded-For"); clientIP != "" {
			proxyReq.Header.Set("X-Forwarded-For", clientIP+", "+r.RemoteAddr)
		} else {
			proxyReq.Header.Set("X-Forwarded-For", r.RemoteAddr)
		}
	}
	if h.UserAgent != nil {
		proxyReq.Header.Set("User-Agent", *h.UserAgent)
	}

	h.logger.Debug("sending proxy request",
		zap.String("method", r.Method),
		zap.String("target", targetURL.String()),
		zap.String("user_agent", proxyReq.Header.Get("User-Agent")))

	resp, err := h.client.Do(proxyReq)
	if err != nil {
		h.logger.Error("proxy request failed",
			zap.String("target", targetURL.String()),
			zap.Error(err))
		return caddyhttp.Error(http.StatusBadGateway, fmt.Errorf("proxy request failed: %v", err))
	}
	defer resp.Body.Close()

	for key, values := range resp.Header {
		switch key {
		case "Connection", "Proxy-Connection", "Transfer-Encoding", "Upgrade":
			continue
		}
		for _, value := range values {
			w.Header().Add(key, value)
		}
	}

	w.WriteHeader(resp.StatusCode)

	_, err = io.Copy(w, resp.Body)
	if err != nil {
		h.logger.Error("failed to copy response body",
			zap.String("target", targetURL.String()),
			zap.Error(err))
		return fmt.Errorf("failed to copy response body: %v", err)
	}

	h.logger.Debug("proxy request completed successfully",
		zap.Int("status", resp.StatusCode),
		zap.String("target", targetURL.String()))

	return nil
}
