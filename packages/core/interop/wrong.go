package interop

import "strings"

// WrongInput judges the answer to input that was broken on purpose. what says how, field which
// argument; fault says the server failed instead of refusing.
func (c *CallRecorder) WrongInput(what, field, message string, accepted, fault bool) {
	switch {
	case accepted:
		c.Add(Failed, "CS-CALL-004", what+" was accepted", "A caller that sends a mistake is not told, and gets an answer to something else.", "Validate the input against the schema and refuse it.")
	case fault:
		c.Add(Warned, "CS-CALL-005", what+" broke the server: "+message, "A caller cannot tell its own mistake from a fault of the server.", "Validate the input and refuse it with a message.")
	case !strings.Contains(strings.ToLower(message), strings.ToLower(field)):
		c.Add(Warned, "CS-CALL-005", what+" was refused without naming "+field+": "+message, "A caller cannot tell what to correct.", "Say in the error which argument is wrong and why.")
	default:
		c.Add(Passed, "", what+" is refused, and the message names it", "", "")
	}
}
