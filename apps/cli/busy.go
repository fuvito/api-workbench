package main

import (
	"fmt"
	"io"
	"os"
	"strings"
	"sync"
	"time"
	"unicode/utf8"
)

// The status line shown while clrsig waits. It is for a person at a terminal only: it goes to
// stderr, and not at all when that is a file or a pipe, so reports and CI logs do not change.
var (
	busyOut      io.Writer = os.Stderr
	busyTerminal           = func() bool {
		info, err := os.Stderr.Stat()
		return err == nil && info.Mode()&os.ModeCharDevice != 0 && os.Getenv("TERM") != "dumb"
	}
	busyDelay = time.Second
	busyTick  = 200 * time.Millisecond

	busyMu     sync.Mutex
	busyActive bool
)

// stdinTerminal says that a person typed the command, not a program that speaks to it.
var stdinTerminal = func() bool {
	info, err := os.Stdin.Stat()
	return err == nil && info.Mode()&os.ModeCharDevice != 0
}

const busyWidth = 79

type busy struct {
	mu     sync.Mutex
	label  string
	status string
	done   chan struct{}
	gone   chan struct{}
}

// startBusy shows label with the time spent once the wait is longer than a second. The caller calls
// stop before writing anything else. A second one inside a first shows nothing of its own.
func startBusy(label string) *busy {
	busyMu.Lock()
	defer busyMu.Unlock()
	if busyActive || !busyTerminal() {
		return nil
	}
	busyActive = true
	b := &busy{label: label, done: make(chan struct{}), gone: make(chan struct{})}
	go b.draw()
	return b
}

// set says how far the work is.
func (b *busy) set(status string) {
	if b == nil {
		return
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	b.status = status
}

// stop removes the line; it is safe on nil.
func (b *busy) stop() {
	if b == nil {
		return
	}
	close(b.done)
	<-b.gone
	busyMu.Lock()
	defer busyMu.Unlock()
	busyActive = false
}

func (b *busy) draw() {
	defer close(b.gone)
	started := time.Now()
	shown := 0
	wait := time.NewTimer(busyDelay)
	defer wait.Stop()
	for i := 0; ; i++ {
		select {
		case <-b.done:
			if shown > 0 {
				fmt.Fprintf(busyOut, "\r%s\r", strings.Repeat(" ", shown))
			}
			return
		case <-wait.C:
		}
		b.mu.Lock()
		text := b.label
		if b.status != "" {
			text += ": " + b.status
		}
		b.mu.Unlock()
		line := busyLine(`|/-\`[i%4], text, time.Since(started))
		n := utf8.RuneCountInString(line)
		fmt.Fprintf(busyOut, "\r%s%s", line, strings.Repeat(" ", max(0, shown-n)))
		shown = n
		wait.Reset(busyTick)
	}
}

// busyLine fits on one row, since a line that wraps cannot be drawn over.
func busyLine(spin byte, text string, spent time.Duration) string {
	head := string(spin) + " "
	tail := fmt.Sprintf("  %ds", int(spent.Seconds()))
	text = strings.Join(strings.Fields(text), " ")
	if room := busyWidth - len(head) - len(tail); utf8.RuneCountInString(text) > room {
		text = string([]rune(text)[:room-3]) + "..."
	}
	return head + text + tail
}
