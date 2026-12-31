package main

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/spf13/cobra"

	"github.com/fuvito/api-workbench/packages/core/checks"
	"github.com/fuvito/api-workbench/packages/core/interop"
)

// interopOutput is what every Agent Interoperability check has: where the report goes, in which
// form, and which findings fail the command.
type interopOutput struct {
	format, file, failOn string
}

func (o *interopOutput) flags(cmd *cobra.Command) {
	cmd.Flags().StringVarP(&o.format, "format", "f", "text", "report format: text, json or markdown")
	cmd.Flags().StringVarP(&o.file, "output", "o", "", "write the report to this file instead of the screen")
	cmd.Flags().StringVar(&o.failOn, "fail-on", "failure", "the least serious finding that fails the command: failure or warning")
}

func (o *interopOutput) check(command string) (checks.Severity, error) {
	failOn, err := checks.ParseFailOn(o.failOn)
	if err != nil {
		return failOn, fmt.Errorf("--fail-on %q is not valid for %s: use failure (the default) or warning", o.failOn, command)
	}
	switch strings.ToLower(o.format) {
	case "text", "json", "markdown":
		return failOn, nil
	}
	return failOn, fmt.Errorf("--format %q is not valid for %s: use text, json or markdown", o.format, command)
}

func (o *interopOutput) write(cmd *cobra.Command, report *interop.Report, failOn checks.Severity) error {
	out := cmd.OutOrStdout()
	if o.file != "" {
		if err := os.MkdirAll(filepath.Dir(o.file), 0o755); err != nil {
			return err
		}
		file, err := os.Create(o.file)
		if err != nil {
			return err
		}
		defer func() { _ = file.Close() }()
		out = file
	}
	var err error
	switch strings.ToLower(o.format) {
	case "markdown":
		_, err = io.WriteString(out, report.Markdown())
	case "json":
		enc := json.NewEncoder(out)
		enc.SetIndent("", "  ")
		err = enc.Encode(report)
	default:
		err = writeInteropText(out, report)
	}
	if err != nil {
		return err
	}
	if report.Fails(failOn) {
		return &exitError{1}
	}
	return nil
}

// namedValues puts the flags that give a value and the ones that name a variable holding it
// together. what is "header" or "metadata". Its messages never quote a value.
func namedValues(what, plainFlag, envFlag string, plain, fromEnv []string) (map[string]string, error) {
	out := map[string]string{}
	add := func(flag, pair string, value func(string) (string, error)) error {
		name, rest, ok := strings.Cut(pair, "=")
		if !ok || name == "" {
			return fmt.Errorf("%s is written name=…", flag)
		}
		v, err := value(rest)
		if err != nil {
			return err
		}
		name = strings.ToLower(name)
		if _, twice := out[name]; twice {
			return fmt.Errorf("%s %s is given twice", what, name)
		}
		out[name] = v
		return nil
	}
	for _, pair := range plain {
		if err := add(plainFlag, pair, func(v string) (string, error) { return v, nil }); err != nil {
			return nil, err
		}
	}
	for _, pair := range fromEnv {
		err := add(envFlag, pair, func(variable string) (string, error) {
			v := os.Getenv(variable)
			if v == "" {
				return "", fmt.Errorf("%s: the variable %s is not set", envFlag, variable)
			}
			return v, nil
		})
		if err != nil {
			return nil, err
		}
	}
	return out, nil
}
