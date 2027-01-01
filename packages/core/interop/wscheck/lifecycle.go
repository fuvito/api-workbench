package wscheck

import (
	"time"

	"github.com/fuvito/api-workbench/packages/core/interop"
	"github.com/fuvito/api-workbench/packages/core/interop/lifecheck"
)

// opReserved is a frame type the standard does not define: a server has to end the connection.
const opReserved = 0x3

// broken sends a frame no server may accept, on its own connection, and opens another one.
func (r *run) broken() {
	started := time.Now()
	r.Doing("sending a broken frame")
	h, err := r.dial(r.Headers, "")
	if h.socket == nil {
		saw := "the WebSocket did not open a second time"
		if err != nil {
			saw = err.Error()
		}
		r.Add(lifecheck.Unknown(saw), started)
		return
	}
	s := h.socket
	defer s.close()
	s.deadline(r.Opts.Timeout)
	if err = writeFrame(s.body, opReserved, []byte("clrsig")); err == nil {
		err = writeFrame(s.body, opPing, []byte("clrsig"))
	}
	var kind byte
	asked := time.Now()
	if err == nil {
		kind, _, err = wait(s.body, opPong, opClose)
	}
	// a pong means the broken frame was passed over; a close or a dropped connection refuses it
	switch {
	case err == nil && kind == opPong:
		r.Add(lifecheck.NotRefused("(a frame of an undefined type) was ignored and the connection stayed open"), started)
	case err != nil && time.Since(asked) >= r.Opts.Timeout:
		r.Add(lifecheck.NotRefused("(a frame of an undefined type) got no answer"), started)
	default:
		r.Add(interop.Step{Name: lifecheck.StepName, Status: interop.Passed, Detail: "a broken frame ends the connection"}, started)
	}

	started = time.Now()
	again, err := r.dial(r.Headers, "")
	saw := "the WebSocket does not open"
	if err != nil {
		saw = err.Error()
	}
	if again.socket != nil {
		again.socket.close()
	}
	r.Add(lifecheck.After(again.socket != nil, saw), started)
}
