package main

import (
	"strings"

	"github.com/fuvito/api-workbench/packages/core/interop"
	"github.com/fuvito/api-workbench/packages/core/interop/overview"
)

// The checks advise in the words of the command line. The app says what to do on its screens
// instead. A longer phrase stands before a shorter one that it holds.
var appPhrases = strings.NewReplacer(
	`with --header-env, for example Authorization=TOKEN_VARIABLE (the variable holds "Bearer …")`, "in the Token field",
	"with --header-env, for example Authorization=TOKEN_VARIABLE", "in the Token field",
	"with --header-env", "in the Token field",
	"with --metadata-env, for example authorization=TOKEN_VARIABLE", "in the Token field",
	"(credentials can be given with --metadata-env)", "(a token can be given in the Token field)",
	"needs --metadata-env", "needs a token in the Token field",
	"with --timeout", "with “Wait at each step”",
	"(--show-reply shows the result)", "(tick “Show the reply” to see the result)",
	"Read the reply with --show-reply.", "Tick “Show the reply” and send it again to read it.",
	"not encrypted (--plaintext)", "not encrypted (No TLS)",
	"use --plaintext", "tick “No TLS (plaintext)”",
	"(leave --plaintext out)", "(untick “No TLS (plaintext)”)",
	"then send it with clrsig a2a check --allow-host.", "then send it on the A2A screen with “Send it even if the card names another host” ticked.",
	"give --proto or --descriptor-set", "give .proto files or a descriptor set",
	"Give --proto or --descriptor-set", "Give .proto files or a descriptor set",
	"add --import-path", "add it under “Import folders”",
	"give --client-cert and --client-key", "choose a client certificate and a client key",
	"with --ca-cert", "as “CA certificate”",
	"Correct the values of --arg.", "Correct the values in the request.",
	"Correct the JSON of --data.", "Correct the JSON of the request.",
	"check the values in --data.", "check the values in the request.",
)

func appText(s string) string { return appPhrases.Replace(s) }

// appReport puts the advice of a report in the words of the app. What the target sent, such as a
// reply, is left as it is.
func appReport(r *interop.Report) {
	if r == nil {
		return
	}
	for i := range r.Steps {
		s := &r.Steps[i]
		s.Detail, s.Why, s.Fix = appText(s.Detail), appText(s.Why), appText(s.Fix)
	}
	for i := range r.Calls {
		for j := range r.Calls[i].Steps {
			s := &r.Calls[i].Steps[j]
			s.Detail, s.Why, s.Fix = appText(s.Detail), appText(s.Why), appText(s.Fix)
		}
	}
}

func appOverview(r *overview.Report) {
	if r == nil {
		return
	}
	for i := range r.Findings {
		r.Findings[i].Detail, r.Findings[i].Fix = appText(r.Findings[i].Detail), appText(r.Findings[i].Fix)
	}
	for _, c := range r.Checks {
		appReport(c.Report)
	}
}
