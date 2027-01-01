package main

import (
	"go/scanner"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/fuvito/api-workbench/packages/core/interop"
)

var flag = regexp.MustCompile(`--[a-z][a-z-]+`)

// Every piece of advice of the checks that names a flag has words for the app. A new one that is
// not in appPhrases fails here.
func TestTheAppGivesNoCommandLineAdvice(t *testing.T) {
	root := filepath.Join("..", "..", "..", "packages", "core", "interop")
	seen := 0
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return err
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		set := token.NewFileSet()
		var s scanner.Scanner
		s.Init(set.AddFile(path, set.Base(), len(data)), data, nil, 0)
		for {
			_, kind, literal := s.Scan()
			if kind == token.EOF {
				return nil
			}
			if kind != token.STRING {
				continue
			}
			text, err := strconv.Unquote(literal)
			if err != nil || !flag.MatchString(text) {
				continue
			}
			seen++
			// protoc is a command of its own: the app cannot write the file for the user
			if left := flag.FindString(strings.ReplaceAll(appText(text), "protoc --include_imports", "protoc")); left != "" {
				t.Errorf("%s: %q still says %s in the app", path, text, left)
			}
		}
	})
	if err != nil {
		t.Fatal(err)
	}
	if seen == 0 {
		t.Fatal("no advice was read")
	}
}

func TestAReportIsPutInTheWordsOfTheApp(t *testing.T) {
	r := &interop.Report{
		Steps: []interop.Step{{Detail: "no answer within 10s", Fix: "Check that the server answers, or give it longer with --timeout."}},
		Call:  &interop.Call{Reply: "use --timeout"},
	}
	appReport(r)
	if r.Steps[0].Fix != "Check that the server answers, or give it longer with “Wait at each step”." {
		t.Errorf("fix: %s", r.Steps[0].Fix)
	}
	if r.Call.Reply != "use --timeout" {
		t.Errorf("what the server sent was changed: %s", r.Call.Reply)
	}
}
