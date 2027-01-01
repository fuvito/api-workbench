package grpccheck

import (
	"fmt"

	"google.golang.org/protobuf/reflect/protoreflect"
)

// difference is one way the server is not what the contract says.
type difference struct {
	id     string
	detail string
}

type comparison struct {
	found []difference
	// seen stops at messages that refer to themselves, and reports a shared one once.
	seen map[string]bool
}

func (c *comparison) note(id, format string, args ...any) {
	c.found = append(c.found, difference{id, fmt.Sprintf(format, args...)})
}

// compare says how the server's services differ from the contract's.
func compare(contract, server []protoreflect.ServiceDescriptor) []difference {
	c := &comparison{seen: map[string]bool{}}
	offered := map[protoreflect.FullName]protoreflect.ServiceDescriptor{}
	for _, s := range server {
		offered[s.FullName()] = s
	}
	wanted := map[protoreflect.FullName]bool{}
	for _, want := range contract {
		wanted[want.FullName()] = true
		have, ok := offered[want.FullName()]
		if !ok {
			c.note("CS-GRPC-011", "service %s is not on the server", want.FullName())
			continue
		}
		c.service(want, have)
	}
	for _, s := range server {
		if !wanted[s.FullName()] {
			c.note("CS-GRPC-014", "the server also has service %s", s.FullName())
		}
	}
	return c.found
}

func (c *comparison) service(want, have protoreflect.ServiceDescriptor) {
	methods := want.Methods()
	for i := range methods.Len() {
		w := methods.Get(i)
		h := have.Methods().ByName(w.Name())
		if h == nil {
			c.note("CS-GRPC-011", "method %s is not on the server", w.FullName())
			continue
		}
		if w.IsStreamingClient() != h.IsStreamingClient() || w.IsStreamingServer() != h.IsStreamingServer() {
			c.note("CS-GRPC-012", "method %s is %s in the contract and %s on the server", w.FullName(), shape(w), shape(h))
		}
		c.typeOf("request of "+string(w.FullName()), w.Input(), h.Input())
		c.typeOf("response of "+string(w.FullName()), w.Output(), h.Output())
	}
	others := have.Methods()
	for i := range others.Len() {
		if m := others.Get(i); methods.ByName(m.Name()) == nil {
			c.note("CS-GRPC-014", "the server also has method %s", m.FullName())
		}
	}
}

func shape(m protoreflect.MethodDescriptor) string {
	switch {
	case m.IsStreamingClient() && m.IsStreamingServer():
		return "streaming both ways"
	case m.IsStreamingClient():
		return "client streaming"
	case m.IsStreamingServer():
		return "server streaming"
	}
	return "unary"
}

func (c *comparison) typeOf(where string, want, have protoreflect.MessageDescriptor) {
	if want.FullName() != have.FullName() {
		c.note("CS-GRPC-012", "the %s is %s in the contract and %s on the server", where, want.FullName(), have.FullName())
		return
	}
	c.message(want, have)
}

// message compares fields by number, which is what travels on the wire.
func (c *comparison) message(want, have protoreflect.MessageDescriptor) {
	if c.seen[string(want.FullName())] {
		return
	}
	c.seen[string(want.FullName())] = true

	fields := want.Fields()
	for i := range fields.Len() {
		w := fields.Get(i)
		h := have.Fields().ByNumber(w.Number())
		if h == nil {
			c.note("CS-GRPC-012", "field %s (number %d) is not on the server", w.FullName(), w.Number())
			continue
		}
		if fieldType(w) != fieldType(h) {
			if condition := stillReads(w, h); condition != "" {
				c.note("CS-GRPC-022", "field %s (number %d) is %s in the contract and %s on the server: %s", w.FullName(), w.Number(), fieldType(w), fieldType(h), condition)
			} else {
				c.note("CS-GRPC-012", "field %s (number %d) is %s in the contract and %s on the server", w.FullName(), w.Number(), fieldType(w), fieldType(h))
				continue
			}
		}
		if w.Name() != h.Name() {
			c.note("CS-GRPC-013", "field %d of %s is %s in the contract and %s on the server", w.Number(), want.FullName(), w.Name(), h.Name())
		}
		switch {
		case w.Message() != nil:
			c.message(w.Message(), h.Message())
		case w.Enum() != nil && h.Enum() != nil:
			c.enum(w.Enum(), h.Enum())
		}
	}
	others := have.Fields()
	for i := range others.Len() {
		if f := others.Get(i); fields.ByNumber(f.Number()) == nil {
			c.note("CS-GRPC-014", "the server also has field %s (number %d)", f.FullName(), f.Number())
		}
	}
}

// stillReads says on what condition one side still reads what the other wrote, for a type change
// that protobuf lists as wire-compatible. It is empty for a change that can lose or garble data for
// ordinary values too: repeated to single, a map, a message, or types that are written differently.
func stillReads(want, have protoreflect.FieldDescriptor) string {
	if want.IsList() != have.IsList() || want.IsMap() || have.IsMap() {
		return ""
	}
	a, b := wireGroup(want.Kind()), wireGroup(have.Kind())
	if a != b || a == "" || want.Kind() == have.Kind() {
		return ""
	}
	if a == "text" {
		return "the bytes read, as long as they are valid UTF-8 where a string is expected"
	}
	return "the bytes read, and a value that does not fit the other type is read as a different one"
}

func wireGroup(k protoreflect.Kind) string {
	switch k {
	case protoreflect.Int32Kind, protoreflect.Int64Kind, protoreflect.Uint32Kind, protoreflect.Uint64Kind, protoreflect.BoolKind, protoreflect.EnumKind:
		return "integer"
	case protoreflect.Sint32Kind, protoreflect.Sint64Kind:
		return "zigzag"
	case protoreflect.Fixed32Kind, protoreflect.Sfixed32Kind:
		return "four bytes"
	case protoreflect.Fixed64Kind, protoreflect.Sfixed64Kind:
		return "eight bytes"
	case protoreflect.StringKind, protoreflect.BytesKind:
		return "text"
	}
	return ""
}

func fieldType(f protoreflect.FieldDescriptor) string {
	text := f.Kind().String()
	if f.Message() != nil {
		text = string(f.Message().FullName())
	} else if f.Enum() != nil {
		text = string(f.Enum().FullName())
	}
	switch {
	case f.IsMap():
		return "map<" + fieldType(f.MapKey()) + ", " + fieldType(f.MapValue()) + ">"
	case f.IsList():
		return "repeated " + text
	}
	return text
}

func (c *comparison) enum(want, have protoreflect.EnumDescriptor) {
	if c.seen[string(want.FullName())] {
		return
	}
	c.seen[string(want.FullName())] = true
	values := want.Values()
	for i := range values.Len() {
		if v := values.Get(i); have.Values().ByNumber(v.Number()) == nil {
			c.note("CS-GRPC-012", "value %s (%d) of %s is not on the server", v.Name(), v.Number(), want.FullName())
		}
	}
}
