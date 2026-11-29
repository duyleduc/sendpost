package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"net"
	"net/http"
	"strings"
	"time"
)

const (
	defaultHealthListen = ":8080"
	healthcheckTimeout  = 3 * time.Second
)

const usageHealthcheck = `Usage: sandpost healthcheck [--url URL]

Probe GET /readyz and exit 0 when the server and its database are ready, 1
otherwise. Meant for container healthchecks, since the distroless image has
no shell or curl.

Options:
  --url URL    readiness address (default: built from $HTTP_LISTEN, which
               defaults to :8080, on the loopback address)
`

// healthcheckURL turns a listen address into a loopback readiness URL.
// An empty or wildcard host is replaced by 127.0.0.1.
func healthcheckURL(listen string) string {
	if listen == "" {
		listen = defaultHealthListen
	}
	host, port, err := net.SplitHostPort(listen)
	if err != nil {
		return "http://127.0.0.1:8080/readyz"
	}
	switch host {
	case "", "0.0.0.0", "::":
		host = "127.0.0.1"
	}
	return "http://" + net.JoinHostPort(host, port) + "/readyz"
}

func runHealthcheck(ctx context.Context, e env, args []string) error {
	fs := flag.NewFlagSet("healthcheck", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	url := fs.String("url", "", "")
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			_, _ = fmt.Fprint(e.stdout, usageHealthcheck)
			return nil
		}
		return &codedError{code: exitUsage, msg: err.Error() + "\n\n" + usageHealthcheck}
	}
	target := *url
	if target == "" {
		target = healthcheckURL(e.getenv("HTTP_LISTEN"))
	}

	ctx, cancel := context.WithTimeout(ctx, healthcheckTimeout)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, target, nil)
	if err != nil {
		return fmt.Errorf("build request: %w", err)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return fmt.Errorf("probe %s: %w", target, err)
	}
	defer func() { _ = resp.Body.Close() }()
	_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 1<<10))
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("%s answered %s", strings.TrimSpace(target), resp.Status)
	}
	return nil
}
