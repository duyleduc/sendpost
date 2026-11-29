package smtpd

import (
	"bufio"
	"context"
	"encoding/base64"
	"net"
	"strings"
	"testing"
	"time"
)

// TestBDATChunkKeepsTheCommandLineLimit: go-smtp before v0.25.1
// (GO-2026-7029) lifted the command line limit while reading a BDAT chunk and
// left it lifted after a chunk that was not the last one. The next command
// line of an authenticated client could then be arbitrarily long and was
// buffered in memory.
func TestBDATChunkKeepsTheCommandLineLimit(t *testing.T) {
	srv := newServer(t, Options{})
	addr, _ := serveWith(t, srv)

	conn, err := (&net.Dialer{}).DialContext(context.Background(), "tcp", addr)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = conn.Close() }()
	_ = conn.SetDeadline(time.Now().Add(20 * time.Second))
	r := bufio.NewReader(conn)
	readReply := func() string {
		for {
			line, err := r.ReadString('\n')
			if err != nil {
				return "EOF " + err.Error()
			}
			if len(line) < 4 || line[3] == ' ' {
				return line
			}
		}
	}
	send := func(s string) string {
		t.Helper()
		if _, err := conn.Write([]byte(s)); err != nil {
			t.Fatal(err)
		}
		return readReply()
	}
	readReply() // greeting
	send("EHLO client.test\r\n")
	plain := base64.StdEncoding.EncodeToString([]byte("\x00" + goodUser + "\x00" + goodPass))
	if got := send("AUTH PLAIN " + plain + "\r\n"); !strings.HasPrefix(got, "235") {
		t.Fatalf("auth: %q", got)
	}
	send("MAIL FROM:<a@example.com>\r\n")
	send("RCPT TO:<b@example.com>\r\n")
	if got := send("BDAT 4\r\nabcd"); !strings.HasPrefix(got, "250") {
		t.Fatalf("first BDAT chunk: %q", got)
	}

	// One command line of 3 MiB, three times maxLineLength.
	// A fixed server answers with an error or drops the connection, so a
	// failed write is as good as a refusal.
	reply := "refused"
	if _, err := conn.Write([]byte("NOOP " + strings.Repeat("a", 3<<20) + "\r\n")); err == nil {
		reply = readReply()
	}
	if strings.HasPrefix(reply, "250") {
		t.Fatalf("an over-long command line was processed after a BDAT chunk: %q", reply)
	}
}
