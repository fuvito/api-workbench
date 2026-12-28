package main

import (
	"bytes"
	"strings"
	"testing"
	"time"
)

func withBusy(t *testing.T, terminal bool) *bytes.Buffer {
	t.Helper()
	out := &bytes.Buffer{}
	oldOut, oldTerm, oldDelay, oldTick := busyOut, busyTerminal, busyDelay, busyTick
	busyOut, busyTerminal, busyDelay, busyTick = out, func() bool { return terminal }, time.Millisecond, time.Millisecond
	t.Cleanup(func() { busyOut, busyTerminal, busyDelay, busyTick = oldOut, oldTerm, oldDelay, oldTick })
	return out
}

func TestBusyShowsWhatIsRunningAndClearsIt(t *testing.T) {
	out := withBusy(t, true)
	b := startBusy("clrsig conform")
	b.set("3 of 12 operations")
	if inner := startBusy("reading the spec"); inner != nil {
		t.Error("a second line would draw over the first")
	}
	time.Sleep(50 * time.Millisecond)
	b.stop()
	text := out.String()
	if !strings.Contains(text, "clrsig conform: 3 of 12 operations  0s") {
		t.Errorf("%q", text)
	}
	if last := strings.Split(strings.TrimSuffix(text, "\r"), "\r"); strings.TrimSpace(last[len(last)-1]) != "" {
		t.Errorf("the line was left on screen: %q", text)
	}
}

func TestBusyIsSilentAwayFromATerminalAndForShortWaits(t *testing.T) {
	out := withBusy(t, false)
	b := startBusy("x")
	b.set("y")
	b.stop()
	busyTerminal = func() bool { return true }
	busyDelay = time.Hour
	startBusy("x").stop()
	if out.Len() != 0 {
		t.Errorf("%q", out.String())
	}
}

func TestBusyLineFitsOneRow(t *testing.T) {
	if line := busyLine('|', strings.Repeat("é", 200), 75*time.Second); len([]rune(line)) != busyWidth || !strings.HasSuffix(line, "...  75s") {
		t.Errorf("%q", line)
	}
}
