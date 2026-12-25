package main

import (
	"context"
	"fmt"
	"net/url"
	"strings"
	"time"

	"github.com/fuvito/api-workbench/packages/core/openapi"
)

// pageSpecError is the error for a spec address that is a documentation page. It looks for the spec file
// behind the page and lists what it found. It never picks one: the person runs the command again with the
// address they choose. errors.Is(err, openapi.ErrWebPage) stays true.
func pageSpecError(src string) error {
	if raw := openapi.RawFileAddress(src); raw != "" {
		return fmt.Errorf("%w. That address is GitHub's page about the file; the file itself is at %s", openapi.ErrWebPage, raw)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 35*time.Second)
	defer cancel()
	found, err := openapi.FindSpecCandidates(ctx, nil, src)
	if err != nil {
		return openapi.ErrWebPage
	}
	var b strings.Builder
	if len(found.Candidates) > 0 {
		b.WriteString("that address is a documentation page (HTML), not a spec. These may be the spec behind it; clrsig does not choose, so run the command again with the address you choose:")
		for _, c := range found.Candidates {
			b.WriteString("\n  " + c.Address + "   " + describeCandidate(c, src))
		}
		return fmt.Errorf("%w%s", openapi.ErrWebPage, "\n"+b.String())
	}
	b.WriteString("\nNo spec was found behind that page. What was tried:")
	for _, a := range found.Tried {
		b.WriteString("\n  " + a.Address + ": " + a.Result)
	}
	return fmt.Errorf("%w%s", openapi.ErrWebPage, b.String())
}

func describeCandidate(c openapi.Candidate, page string) string {
	var parts []string
	if c.Checked {
		name := strings.TrimSpace(c.Title + " " + c.Version)
		if name == "" {
			name = "untitled"
		}
		parts = append(parts, fmt.Sprintf("%s, %d operations", name, c.Operations))
	} else {
		parts = append(parts, "not read: on another host")
	}
	if c.Example {
		parts = append(parts, "Swagger's example (the Petstore), not this page's own API")
	} else if c.OtherHost && c.Checked {
		if u, err := url.Parse(page); err == nil {
			parts = append(parts, "on another host than "+u.Host)
		}
	}
	return strings.Join(parts, "; ")
}
