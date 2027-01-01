package interop

import (
	"encoding/json"
	"strings"
	"time"
)

// StepCalls is the name of the steps of the named calls.
const StepCalls = "Calls"

// CallResult is what came of one named call.
type CallResult struct {
	Protocol string `json:"protocol"`
	// Tool is the tool, operation or method; "message" for A2A.
	Tool   string `json:"tool"`
	Expect string `json:"expect"`
	Status Status `json:"status"`
	// Steps are what was found, the same as in the report's list.
	Steps []Step `json:"steps"`
	// Reply is what came back, with credentials masked.
	Reply string `json:"reply,omitempty"`
}

// CallRecorder gathers what is found about one call.
type CallRecorder struct {
	Result  CallResult
	report  *Report
	hide    func(string) string
	started time.Time
}

// NewCall starts the record of a call. hide masks credentials and cuts long text.
func NewCall(report *Report, protocol, tool, expect string, hide func(string) string) *CallRecorder {
	if expect == "" {
		expect = "success"
	}
	return &CallRecorder{report: report, hide: hide, started: time.Now(),
		Result: CallResult{Protocol: protocol, Tool: Clean(tool), Expect: expect, Status: Passed, Steps: []Step{}}}
}

// Add records one finding; id is empty for what went as it should.
func (c *CallRecorder) Add(status Status, id, detail, why, fix string) {
	step := Step{Name: StepCalls, Status: status, CheckID: id, Detail: CleanLong(c.hide(c.Result.Tool + ": " + detail)), Why: why, Fix: fix,
		DurationMS: time.Since(c.started).Milliseconds()}
	c.started = time.Now()
	c.Result.Steps = append(c.Result.Steps, step)
	c.report.Steps = append(c.report.Steps, step)
	// a check that was asked for and could not be made is not a pass
	switch {
	case status == Failed, status == Warned && c.Result.Status != Failed, status == NotChecked && c.Result.Status == Passed:
		c.Result.Status = status
	}
}

// Done puts the call in the report.
func (c *CallRecorder) Done() { c.report.Calls = append(c.report.Calls, c.Result) }

// Refusal says whether the call was expected to be refused, and judges it when it was: refused
// says the server said no, said is what came back.
func (c *CallRecorder) Refusal(refused bool, said string) bool {
	if c.Result.Expect != "refused" {
		return false
	}
	if refused {
		c.Add(Passed, "", "refused, as expected", "", "")
	} else {
		c.Add(Failed, "CS-CALL-001", "expected to be refused, and the answer was "+said, "Something that should not be possible is, or the call did not arrive.", "Refuse it with an error that says why.")
	}
	return true
}

// Unsuccessful records a call that was to succeed and did not.
func (c *CallRecorder) Unsuccessful(said string) {
	c.Add(Failed, "CS-CALL-001", "expected to succeed, and the answer was "+said, "Another agent does not get what it asked for.", "Read the message; check the input.")
}

// Lacks records a reply without the expected text. reply is JSON.
func (c *CallRecorder) Lacks(reply, want string) {
	data, _ := json.Marshal(want)
	if want != "" && !strings.Contains(reply, string(data[1:len(data)-1])) && !strings.Contains(reply, want) {
		c.Add(Failed, "CS-CALL-003", `the reply does not contain "`+want+`"`, "The call was answered, and not with what you expect.", "Look at the reply.")
	}
}

// Answered closes a call that succeeded with nothing to say against it.
func (c *CallRecorder) Answered() {
	if len(c.Result.Steps) == 0 {
		c.Add(Passed, "", "answered, as expected", "", "")
	}
}

// NotTried says why no wrong input was sent.
func (c *CallRecorder) NotTried(why string) {
	c.Add(Passed, "CS-CALL-006", "wrong input was not tried: "+why, "", "")
}
