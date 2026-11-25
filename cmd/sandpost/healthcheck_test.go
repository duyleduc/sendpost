package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestVersionCommand(t *testing.T) {
	for _, arg := range []string{"version", "--version", "-v"} {
		e, out, _ := testEnv(nil)
		if code := run(context.Background(), e, []string{arg}); code != exitOK {
			t.Fatalf("%s: code %d", arg, code)
		}
		if got := strings.TrimSpace(out.String()); got != "sandpost "+version {
			t.Fatalf("%s: output %q", arg, got)
		}
	}
}

func TestHealthcheck(t *testing.T) {
	tests := []struct {
		name     string
		status   int
		wantCode int
	}{
		{"ready", http.StatusOK, exitOK},
		{"database down", http.StatusServiceUnavailable, exitError},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path != "/readyz" {
					t.Errorf("path %q", r.URL.Path)
				}
				w.WriteHeader(tc.status)
			}))
			defer srv.Close()
			e, _, _ := testEnv(nil)
			if code := run(context.Background(), e, []string{"healthcheck", "--url", srv.URL + "/readyz"}); code != tc.wantCode {
				t.Fatalf("code %d, want %d", code, tc.wantCode)
			}
		})
	}
}

func TestHealthcheckUnreachable(t *testing.T) {
	srv := httptest.NewServer(http.NotFoundHandler())
	url := srv.URL
	srv.Close()
	e, _, errb := testEnv(nil)
	if code := run(context.Background(), e, []string{"healthcheck", "--url", url}); code != exitError {
		t.Fatalf("code %d, want %d", code, exitError)
	}
	if errb.Len() == 0 {
		t.Fatal("expected an error message")
	}
}

func TestHealthcheckDefaultURL(t *testing.T) {
	tests := []struct{ listen, want string }{
		{"", "http://127.0.0.1:8080/readyz"},
		{":9090", "http://127.0.0.1:9090/readyz"},
		{"0.0.0.0:9090", "http://127.0.0.1:9090/readyz"},
		{"[::]:9090", "http://127.0.0.1:9090/readyz"},
		{"10.0.0.5:9090", "http://10.0.0.5:9090/readyz"},
	}
	for _, tc := range tests {
		if got := healthcheckURL(tc.listen); got != tc.want {
			t.Errorf("healthcheckURL(%q) = %q, want %q", tc.listen, got, tc.want)
		}
	}
}
