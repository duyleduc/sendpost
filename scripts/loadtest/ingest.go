//go:build loadtest

package main

import (
	"bytes"
	"context"
	"encoding/base64"
	"fmt"
	"math/rand/v2"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/emersion/go-sasl"
	"github.com/emersion/go-smtp"
)

var categories = []string{"Welcome", "Password reset", "Invoice", "Order shipped", "Verify email", "Receipt", "Newsletter", "Alert"}

const connectStagger = 15 * time.Millisecond

const lorem = "Lorem ipsum dolor sit amet, consectetur adipiscing elit, sed do eiusmod tempor incididunt ut labore et dolore magna aliqua. "

// generator builds realistic multipart messages: text, html and one attachment.
// The attachment is encoded once, the rest is cheap to format per message.
type generator struct {
	attachment string // base64, wrapped at 76 columns
}

func newGenerator(attachmentKB int) *generator {
	rng := rand.New(rand.NewPCG(1, 2))
	raw := make([]byte, attachmentKB*1024)
	for i := range raw {
		raw[i] = byte(rng.UintN(256))
	}
	enc := base64.StdEncoding.EncodeToString(raw)
	var b strings.Builder
	for len(enc) > 76 {
		b.WriteString(enc[:76])
		b.WriteString("\r\n")
		enc = enc[76:]
	}
	b.WriteString(enc)
	return &generator{attachment: b.String()}
}

// build returns message number seq. tag, when set, is part of the subject so a
// search or a wait can find this exact message.
func (g *generator) build(seq int64, tag string) []byte {
	cat := categories[seq%int64(len(categories))]
	subject := fmt.Sprintf("[%s] Order #%d for customer c%d", cat, seq, seq%1000)
	if tag != "" {
		subject += " " + tag
	}
	text := fmt.Sprintf("Hello customer c%d,\r\n\r\nYour %s reference is ref%dx.\r\n\r\n%s%s\r\n", seq%1000, strings.ToLower(cat), seq, lorem, lorem)
	html := fmt.Sprintf("<html><body><h1>%s</h1><p>Hello customer c%d, your <b>%s</b> reference is ref%dx.</p>"+
		"<p>%s</p><a href=\"https://app.example.test/verify?t=%d\">Open</a></body></html>", cat, seq%1000, strings.ToLower(cat), seq, lorem, seq)
	var b bytes.Buffer
	fmt.Fprintf(&b, "From: Sender %d <sender%d@example.test>\r\n", seq%500, seq%500)
	fmt.Fprintf(&b, "To: user%d@example.test\r\n", seq%1000)
	fmt.Fprintf(&b, "Subject: %s\r\n", subject)
	fmt.Fprintf(&b, "Message-ID: <lt-%d-%d@loadtest.example>\r\n", seq, time.Now().UnixNano())
	fmt.Fprintf(&b, "Date: %s\r\n", time.Now().UTC().Format(time.RFC1123Z))
	b.WriteString("MIME-Version: 1.0\r\nContent-Type: multipart/mixed; boundary=\"MIX\"\r\n\r\n")
	b.WriteString("--MIX\r\nContent-Type: multipart/alternative; boundary=\"ALT\"\r\n\r\n")
	b.WriteString("--ALT\r\nContent-Type: text/plain; charset=utf-8\r\n\r\n" + text)
	b.WriteString("--ALT\r\nContent-Type: text/html; charset=utf-8\r\n\r\n" + html + "\r\n")
	b.WriteString("--ALT--\r\n")
	b.WriteString("--MIX\r\nContent-Type: application/octet-stream; name=\"report.bin\"\r\n" +
		"Content-Transfer-Encoding: base64\r\nContent-Disposition: attachment; filename=\"report.bin\"\r\n\r\n")
	b.WriteString(g.attachment)
	b.WriteString("\r\n--MIX--\r\n")
	return b.Bytes()
}

// smtpConn dials and authenticates one sender connection.
func smtpConn(addr, user, pass string) (*smtp.Client, error) {
	c, err := smtp.Dial(addr)
	if err != nil {
		return nil, fmt.Errorf("dial: %w", err)
	}
	if err := c.Auth(sasl.NewPlainClient("", user, pass)); err != nil {
		_ = c.Close()
		return nil, fmt.Errorf("auth: %w", err)
	}
	return c, nil
}

// senderResult is what a sender pool did.
type senderResult struct {
	sent    atomic.Int64
	conn    Recorder // dial + auth time
	elapsed time.Duration
}

// runSenders starts n senders, each with one persistent connection, until ctx
// ends or limit messages (when > 0) were attempted. Per message latency (MAIL,
// RCPT, DATA, final reply) goes to rec, dial and auth to res.conn. A failed
// message closes the connection and the sender reconnects.
func runSenders(ctx context.Context, e *env, n int, limit int64, g *generator, rec *Recorder, res *senderResult) {
	var wg sync.WaitGroup
	var seq atomic.Int64
	start := time.Now()
	for i := range n {
		wg.Add(1)
		go func() {
			defer wg.Done()
			// Ramp the connections up: the server refuses more than 10 parallel
			// authentications per client address (see README, findings).
			sleepCtx(ctx, time.Duration(i)*connectStagger)
			var c *smtp.Client
			defer func() {
				if c != nil {
					_ = c.Quit()
				}
			}()
			for ctx.Err() == nil {
				if c == nil {
					t0 := time.Now()
					var err error
					c, err = smtpConn(e.smtpAddr, e.smtpUser, e.smtpPass)
					res.conn.Observe(time.Since(t0), 0, err)
					if err != nil {
						sleepCtx(ctx, 200*time.Millisecond)
						continue
					}
				}
				i := seq.Add(1)
				if limit > 0 && i > limit {
					return
				}
				msg := g.build(i, "")
				t0 := time.Now()
				err := c.SendMail("sender@example.test", []string{"dev@example.test"}, bytes.NewReader(msg))
				rec.Observe(time.Since(t0), len(msg), err)
				res.sent.Add(1)
				if err != nil {
					_ = c.Close()
					c = nil
				}
			}
		}()
	}
	wg.Wait()
	res.elapsed = time.Since(start)
}

func sleepCtx(ctx context.Context, d time.Duration) {
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-ctx.Done():
	case <-t.C:
	}
}

// scenarioIngest measures SMTP throughput with concurrent authenticated senders.
func scenarioIngest(ctx context.Context, cfg *config, e *env) []Summary {
	g := newGenerator(cfg.attachmentKB)
	fmt.Printf("ingest: %d senders for %s, attachment %d KiB\n", cfg.concurrency, cfg.duration, cfg.attachmentKB)
	// Warm-up: a few messages so connections, plans and the pool are hot.
	var warm Recorder
	var wres senderResult
	runSenders(ctx, e, min(cfg.concurrency, 4), 20, g, &warm, &wres)

	rctx, cancel := context.WithTimeout(ctx, cfg.duration)
	defer cancel()
	var rec Recorder
	var res senderResult
	runSenders(rctx, e, cfg.concurrency, 0, g, &rec, &res)
	return []Summary{
		rec.Summarize(fmt.Sprintf("smtp ingest (c=%d)", cfg.concurrency), res.elapsed),
		res.conn.Summarize("smtp dial+auth", res.elapsed),
	}
}
