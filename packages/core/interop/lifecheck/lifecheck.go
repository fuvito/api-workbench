// Package lifecheck is what the protocol checks share about State and Lifecycle and about
// resilience: how a broken message is judged and what the findings say.
package lifecheck

import (
	"bytes"
	"fmt"

	"github.com/fuvito/api-workbench/packages/core/interop"
)

// StepName is the name of the lifecycle steps.
const StepName = "Lifecycle"

// Broken is a message no server can read, so that nothing can be carried out because of it.
const Broken = `{"clearsignal": `

// MadeUpSession is a session ID no server has given.
const MadeUpSession = "clearsignal-made-up-session"

// Refusal judges the answer to a broken message: a client error, or an error in the protocol's
// form with any status, says clearly that it was not accepted.
func Refusal(status int, body []byte, err error) interop.Step {
	said := fmt.Sprintf("a broken message is refused with %d", status)
	if status < 400 {
		said = fmt.Sprintf("a broken message is answered with an error (HTTP %d)", status)
	}
	step := interop.Step{Name: StepName, Status: interop.Passed, Detail: said}
	if err == nil && ((status >= 400 && status < 500) || bytes.Contains(body, []byte(`"error"`))) {
		return step
	}
	saw := fmt.Sprintf("was answered with %d and no error", status)
	if err != nil {
		saw = "got no answer: " + err.Error()
	}
	return NotRefused(saw)
}

// NotRefused says what happened to a broken message instead of a clear refusal.
func NotRefused(saw string) interop.Step {
	return interop.Step{Name: StepName, Status: interop.Warned, CheckID: "CS-LIFE-004", Detail: "a broken message " + saw,
		Why: "A client cannot tell its own mistake from a failure of the agent.", Fix: "Answer a message that cannot be read with a client error that says so."}
}

// After judges whether a normal request is still answered once a broken one was sent.
func After(answered bool, saw string) interop.Step {
	if answered {
		return interop.Step{Name: StepName, Status: interop.Passed, Detail: "a normal request is answered after the broken one"}
	}
	return interop.Step{Name: StepName, Status: interop.Failed, CheckID: "CS-LIFE-005", Detail: "a normal request after a broken one: " + saw,
		Why: "One bad request stops other callers from being served.", Fix: "Handle a message that cannot be read without failing."}
}

// Absent says the agent does not have the feature, so there is nothing to pass.
func Absent(detail string) interop.Step {
	return interop.Step{Name: StepName, Status: interop.NotApplicable, CheckID: "CS-LIFE-006", Detail: detail}
}

// Unknown says the question could not be answered.
func Unknown(detail string) interop.Step {
	return interop.Step{Name: StepName, Status: interop.NotChecked, CheckID: "CS-LIFE-006", Detail: detail}
}
