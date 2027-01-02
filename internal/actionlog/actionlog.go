package actionlog

import (
	"fmt"
	"strconv"
	"strings"
	"sync"
	"time"

	"TcNo-Acc-Switcher/internal/logredact"
)

const (
	maxLines          = 10_000
	DefaultPruneFirst = 100
	DefaultPruneLast  = 300
)

var (
	mu    sync.Mutex
	lines []string
	ready bool
)

// Init resets the session action log. Call once at startup.
func Init() {
	mu.Lock()
	defer mu.Unlock()
	lines = nil
	switchAttempts = nil
	nextSwitchID = 0
	ready = true
}

// Record appends a single-line action entry. value may be empty for operations without payload.
func Record(op, target, value string, err error) {
	if !ready {
		return
	}
	op = strings.TrimSpace(op)
	target = strings.TrimSpace(target)
	if op == "" {
		op = "unknown"
	}
	outcome := "ok"
	errMsg := ""
	if err != nil {
		outcome = "fail"
		errMsg = strings.TrimSpace(logredact.FormatValue(err))
	}
	op = logredact.RedactText(op)
	target = logredact.RedactText(target)
	value = logredact.RedactText(value)

	var b strings.Builder
	b.Grow(64 + len(op) + len(target) + len(value) + len(errMsg))
	var scratch [128]byte
	b.Write(time.Now().UTC().AppendFormat(scratch[:0], time.RFC3339Nano))
	b.WriteString(" op=")
	b.WriteString(op)
	b.WriteString(" target=")
	b.Write(strconv.AppendQuote(scratch[:0], target))
	b.WriteString(" outcome=")
	b.WriteString(outcome)
	if value != "" {
		b.WriteString(" value=")
		b.Write(strconv.AppendQuote(scratch[:0], value))
	}
	if errMsg != "" {
		b.WriteString(" err=")
		b.Write(strconv.AppendQuote(scratch[:0], errMsg))
	}
	line := b.String()

	mu.Lock()
	defer mu.Unlock()
	if len(lines) >= maxLines {
		lines = append(lines[1:], line)
		return
	}
	lines = append(lines, line)
}

// SnapshotPruned returns the buffered log, keeping the first firstN and last lastN lines when truncated.
// Every line stored in lines is redacted on Record, so no redundant full-buffer RedactText pass is needed.
func SnapshotPruned(firstN, lastN int) string {
	mu.Lock()
	defer mu.Unlock()
	if len(lines) == 0 {
		return ""
	}
	if firstN < 0 {
		firstN = 0
	}
	if lastN < 0 {
		lastN = 0
	}
	if firstN+lastN >= len(lines) {
		return strings.Join(lines, "\n")
	}
	head := lines[:firstN]
	tail := lines[len(lines)-lastN:]
	omitted := len(lines) - firstN - lastN
	totalLen := 48
	for _, ln := range head {
		totalLen += len(ln) + 1
	}
	for _, ln := range tail {
		totalLen += len(ln) + 1
	}
	var b strings.Builder
	b.Grow(totalLen)
	for i, ln := range head {
		if i > 0 {
			b.WriteByte('\n')
		}
		b.WriteString(ln)
	}
	if b.Len() > 0 {
		b.WriteByte('\n')
	}
	fmt.Fprintf(&b, "--- … %d lines omitted … ---", omitted)
	for _, ln := range tail {
		b.WriteByte('\n')
		b.WriteString(ln)
	}
	return b.String()
}
