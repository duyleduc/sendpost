//go:build loadtest

// Command loadtest drives a running Sandpost instance: SMTP ingest throughput,
// list/search/get latency on a large project over the native and the Mailpit
// compatible API, and SSE/wait behaviour under ingest. See README.md.
//
// It is built only with the "loadtest" build tag, so `go test ./...` and
// `go build ./...` never see it.
package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"net/http"
	"net/http/cookiejar"
	"os"
	"os/signal"
	"strings"
	"time"
)

type config struct {
	baseURL      string
	smtpAddr     string
	adminEmail   string
	adminPass    string
	projectID    int64
	token        string
	smtpUser     string
	smtpPass     string
	databaseURL  string
	scenarios    string
	duration     time.Duration
	concurrency  int
	attachmentKB int
	seedCount    int
	seedVia      string
	requests     int
	queryConc    int
	subscribers  int
	probes       int
	targetIngest float64
	targetP95    time.Duration
	skipSeed     bool
	jsonOut      string
	failOnMiss   bool
}

// env is a provisioned project the scenarios run against.
type env struct {
	base      string // http base URL
	smtpAddr  string
	projectID int64
	token     string // read token of the project
	tokens    []string
	smtpUser  string
	smtpPass  string
	hc        *http.Client
}

func parseFlags(args []string) (*config, error) {
	c := &config{}
	fs := flag.NewFlagSet("loadtest", flag.ContinueOnError)
	fs.StringVar(&c.baseURL, "base-url", getenv("LOADTEST_BASE_URL", "http://127.0.0.1:8080"), "HTTP base URL of the instance")
	fs.StringVar(&c.smtpAddr, "smtp-addr", getenv("LOADTEST_SMTP_ADDR", "127.0.0.1:1025"), "SMTP host:port")
	fs.StringVar(&c.adminEmail, "admin-email", getenv("LOADTEST_ADMIN_EMAIL", ""), "administrator email, used to provision projects (the password must already be changed)")
	fs.StringVar(&c.adminPass, "admin-password", getenv("LOADTEST_ADMIN_PASSWORD", ""), "administrator password")
	fs.Int64Var(&c.projectID, "project", 0, "existing project id (default: create one per scenario)")
	fs.StringVar(&c.token, "token", getenv("LOADTEST_TOKEN", ""), "project API token with read scope (skips provisioning of tokens)")
	fs.StringVar(&c.smtpUser, "smtp-user", getenv("LOADTEST_SMTP_USER", ""), "SMTP username of the project")
	fs.StringVar(&c.smtpPass, "smtp-pass", getenv("LOADTEST_SMTP_PASS", ""), "SMTP secret of the project")
	fs.StringVar(&c.databaseURL, "database-url", getenv("LOADTEST_DATABASE_URL", ""), "Postgres URL for bulk seeding (default: seed through SMTP, slow)")
	fs.StringVar(&c.scenarios, "scenarios", "ingest,query,stream", "comma separated: ingest, query, stream")
	fs.DurationVar(&c.duration, "duration", 30*time.Second, "duration of the ingest and stream scenarios")
	fs.IntVar(&c.concurrency, "concurrency", 16, "concurrent SMTP senders (ingest, and background load of stream)")
	fs.IntVar(&c.attachmentKB, "attachment-kb", 16, "attachment size of generated messages")
	fs.IntVar(&c.seedCount, "seed-count", 100_000, "messages to seed for the query scenario")
	fs.StringVar(&c.seedVia, "seed-via", "", "sql or smtp (default sql when -database-url is set)")
	fs.IntVar(&c.requests, "requests", 300, "requests per query operation")
	fs.IntVar(&c.queryConc, "query-concurrency", 4, "concurrent HTTP clients of the query scenario")
	fs.IntVar(&c.subscribers, "subscribers", 10, "SSE subscribers of the stream scenario")
	fs.IntVar(&c.probes, "probes", 50, "wait probes of the stream scenario")
	fs.Float64Var(&c.targetIngest, "target-ingest", 200, "ingest target, messages per second")
	fs.DurationVar(&c.targetP95, "target-p95", 500*time.Millisecond, "p95 target of every query operation")
	fs.BoolVar(&c.skipSeed, "skip-seed", false, "query: do not seed, use the messages already in -project (seed-count must match their number)")
	fs.StringVar(&c.jsonOut, "json", "", "also write the results as JSON to this file")
	fs.BoolVar(&c.failOnMiss, "fail-on-miss", false, "exit 1 when a target is missed")
	if err := fs.Parse(args); err != nil {
		return nil, err
	}
	if c.concurrency < 1 || c.queryConc < 1 || c.requests < 1 || c.seedCount < 1 {
		return nil, errors.New("concurrency, query-concurrency, requests and seed-count must be positive")
	}
	if c.seedVia == "" {
		c.seedVia = "smtp"
		if c.databaseURL != "" {
			c.seedVia = "sql"
		}
	}
	if c.seedVia == "sql" && c.databaseURL == "" {
		return nil, errors.New("-seed-via sql needs -database-url")
	}
	c.baseURL = strings.TrimRight(c.baseURL, "/")
	return c, nil
}

func getenv(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}

func main() {
	cfg, err := parseFlags(os.Args[1:])
	if err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return
		}
		fmt.Fprintln(os.Stderr, "loadtest:", err)
		os.Exit(2)
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	if err := run(ctx, cfg); err != nil {
		fmt.Fprintln(os.Stderr, "loadtest:", err)
		os.Exit(1)
	}
}

func newHTTPClient(conc int) *http.Client {
	tr := http.DefaultTransport.(*http.Transport).Clone()
	tr.MaxIdleConnsPerHost = max(conc, 64)
	tr.MaxIdleConns = 0
	return &http.Client{Transport: tr}
}

// report collects the results of all scenarios.
type report struct {
	Started   time.Time `json:"started"`
	Summaries []Summary `json:"summaries"`
	Notes     []string  `json:"notes"`
	Misses    []string  `json:"misses"`
}

func run(ctx context.Context, cfg *config) error {
	rep := &report{Started: time.Now().UTC()}
	want := map[string]bool{}
	for _, s := range strings.Split(cfg.scenarios, ",") {
		want[strings.TrimSpace(s)] = true
	}
	hc := newHTTPClient(max(cfg.concurrency, cfg.queryConc))
	admin, err := newAdmin(ctx, cfg, hc)
	if err != nil {
		return err
	}

	if want["ingest"] {
		e, err := provision(ctx, cfg, admin, "ingest", 1)
		if err != nil {
			return fmt.Errorf("provision ingest project: %w", err)
		}
		sums := scenarioIngest(ctx, cfg, e)
		rep.Summaries = append(rep.Summaries, sums...)
		if sums[0].PerSec < cfg.targetIngest || sums[0].Errors > 0 {
			rep.Misses = append(rep.Misses, fmt.Sprintf("ingest %.1f msg/s with %d errors (target %.0f msg/s, 0 errors)", sums[0].PerSec, sums[0].Errors, cfg.targetIngest))
		}
	}
	if want["query"] {
		e, err := provision(ctx, cfg, admin, "query", 1)
		if err != nil {
			return fmt.Errorf("provision query project: %w", err)
		}
		sums, notes, err := scenarioQuery(ctx, cfg, e)
		if err != nil {
			return fmt.Errorf("query scenario: %w", err)
		}
		rep.Summaries = append(rep.Summaries, sums...)
		rep.Notes = append(rep.Notes, notes...)
		for _, s := range sums {
			if s.P95 > cfg.targetP95 || s.Errors > 0 {
				rep.Misses = append(rep.Misses, fmt.Sprintf("%s p95 %sms, %d errors (target %sms)", s.Name, ms(s.P95), s.Errors, ms(cfg.targetP95)))
			}
		}
	}
	if want["stream"] {
		tokens := 1 + (cfg.subscribers+9)/10
		e, err := provision(ctx, cfg, admin, "stream", tokens)
		if err != nil {
			return fmt.Errorf("provision stream project: %w", err)
		}
		sums, notes, err := scenarioStream(ctx, cfg, e)
		if err != nil {
			return fmt.Errorf("stream scenario: %w", err)
		}
		rep.Summaries = append(rep.Summaries, sums...)
		rep.Notes = append(rep.Notes, notes...)
	}

	fmt.Println()
	printSummaries(os.Stdout, rep.Summaries)
	for _, n := range rep.Notes {
		fmt.Println("note:", n)
	}
	for _, m := range rep.Misses {
		fmt.Println("MISSED:", m)
	}
	if cfg.jsonOut != "" {
		b, _ := json.MarshalIndent(rep, "", "  ")
		if err := os.WriteFile(cfg.jsonOut, b, 0o600); err != nil {
			return fmt.Errorf("write %s: %w", cfg.jsonOut, err)
		}
	}
	if cfg.failOnMiss && len(rep.Misses) > 0 {
		return errors.New("targets missed")
	}
	return nil
}

// admin is a logged-in session of an instance administrator.
type admin struct {
	hc   *http.Client
	base string
	csrf string
}

func newAdmin(ctx context.Context, cfg *config, base *http.Client) (*admin, error) {
	if cfg.adminEmail == "" {
		return nil, nil // everything must be given as flags
	}
	jar, err := cookiejar.New(nil)
	if err != nil {
		return nil, err
	}
	a := &admin{hc: &http.Client{Jar: jar, Transport: base.Transport}, base: cfg.baseURL}
	var out struct {
		CSRFToken string `json:"csrf_token"`
		User      struct {
			MustChange bool `json:"must_change_password"`
		} `json:"user"`
	}
	if err := a.do(ctx, http.MethodPost, "/_/api/v1/auth/login", map[string]string{"email": cfg.adminEmail, "password": cfg.adminPass}, &out); err != nil {
		return nil, fmt.Errorf("admin login: %w", err)
	}
	if out.User.MustChange {
		return nil, errors.New("the administrator must change the initial password first (log in to the UI), then retry")
	}
	a.csrf = out.CSRFToken
	return a, nil
}

func (a *admin) do(ctx context.Context, method, path string, body, out any) error {
	var rdr io.Reader
	if body != nil {
		b, _ := json.Marshal(body)
		rdr = bytes.NewReader(b)
	}
	req, err := http.NewRequestWithContext(ctx, method, a.base+path, rdr)
	if err != nil {
		return err
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if method != http.MethodGet && a.csrf != "" {
		req.Header.Set("X-CSRF-Token", a.csrf)
	}
	resp, err := a.hc.Do(req)
	if err != nil {
		return err
	}
	defer func() { _ = resp.Body.Close() }()
	data, _ := io.ReadAll(resp.Body)
	if resp.StatusCode/100 != 2 {
		return fmt.Errorf("%s %s: %d %s", method, path, resp.StatusCode, strings.TrimSpace(string(data)))
	}
	if out != nil {
		return json.Unmarshal(data, out)
	}
	return nil
}

// provision returns an env for a scenario: a fresh project with an SMTP
// credential and tokens read tokens, or the one given on the command line.
func provision(ctx context.Context, cfg *config, a *admin, name string, tokens int) (*env, error) {
	e := &env{base: cfg.baseURL, smtpAddr: cfg.smtpAddr, projectID: cfg.projectID, smtpUser: cfg.smtpUser, smtpPass: cfg.smtpPass}
	e.hc = newHTTPClient(max(cfg.concurrency, cfg.queryConc) + cfg.subscribers + 2)
	if cfg.token != "" {
		e.tokens = []string{cfg.token}
	}
	needProject := e.projectID == 0
	needSMTP := e.smtpUser == "" || e.smtpPass == ""
	needTokens := len(e.tokens) < 1
	if !needProject && !needSMTP && !needTokens {
		e.token = e.tokens[0]
		return e, nil
	}
	if a == nil {
		return nil, errors.New("give -admin-email/-admin-password, or -project, -token, -smtp-user and -smtp-pass")
	}
	if needProject {
		var p struct {
			ID int64 `json:"id"`
		}
		label := fmt.Sprintf("loadtest-%s-%d", name, time.Now().Unix())
		if err := a.do(ctx, http.MethodPost, "/_/api/v1/projects", map[string]string{"name": label}, &p); err != nil {
			return nil, err
		}
		e.projectID = p.ID
		fmt.Printf("project %d (%s)\n", p.ID, label)
	}
	pp := fmt.Sprintf("/_/api/v1/projects/%d", e.projectID)
	if needSMTP {
		var c struct {
			Username string `json:"username"`
			Secret   string `json:"secret"`
		}
		if err := a.do(ctx, http.MethodPost, pp+"/credentials", map[string]string{"label": "loadtest"}, &c); err != nil {
			return nil, err
		}
		e.smtpUser, e.smtpPass = c.Username, c.Secret
	}
	for len(e.tokens) < tokens || len(e.tokens) < 1 {
		var t struct {
			Secret string `json:"secret"`
		}
		if err := a.do(ctx, http.MethodPost, pp+"/tokens", map[string]any{"label": "loadtest", "scopes": []string{"read"}}, &t); err != nil {
			return nil, err
		}
		e.tokens = append(e.tokens, t.Secret)
	}
	e.token = e.tokens[0]
	return e, nil
}

// get issues an authenticated GET and drains the body, so connections are
// reused. It fails on any status other than 200.
func (e *env) get(ctx context.Context, token, path string) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, e.base+path, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+token)
	resp, err := e.hc.Do(req)
	if err != nil {
		return nil, err
	}
	defer func() { _ = resp.Body.Close() }()
	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("GET %s: %d %.120s", path, resp.StatusCode, data)
	}
	return data, nil
}
