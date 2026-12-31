package object

import (
	"fmt"
	"monkey/token"
	"strings"
)

type ErrorKind string

const (
	LexicalError ErrorKind = "LexicalError"
	SyntaxError  ErrorKind = "SyntaxError"
	RuntimeError ErrorKind = "RuntimeError"
)

type Diagnostic struct {
	Kind       ErrorKind
	Position   token.Position
	Message    string
	Incomplete bool
}

func (d Diagnostic) String() string {
	message := string(d.Kind) + ": " + d.Message
	if d.Position.Line > 0 {
		return d.Position.String() + ": " + message
	}
	return message
}

type Error struct {
	Diagnostic
	Additional []Diagnostic
	Trace      []CallFrame
	unraised   bool
	origin     *Error
}

func NewErrorValue(message string, kind ErrorKind) *Error {
	return &Error{Diagnostic: Diagnostic{Kind: kind, Message: message}, unraised: true}
}

func AsRaisedError(value Object) (*Error, bool) {
	err, ok := value.(*Error)
	if !ok || err == nil || err.unraised {
		return nil, false
	}
	return err, true
}

func (e *Error) Same(other *Error) bool {
	return e.identity() == other.identity()
}

func (e *Error) identity() *Error {
	if e != nil && e.origin != nil {
		return e.origin
	}
	return e
}

func (e *Error) copy() *Error {
	copied := *e
	copied.origin = e.identity()
	return &copied
}

func (e *Error) Catch() *Error {
	caught := e.copy()
	caught.unraised = true
	return caught
}

func (e *Error) Raise() *Error {
	raised := e.copy()
	raised.unraised = false
	return raised
}

type CallFrame struct {
	Position token.Position
	Name     string
}

func (e *Error) CalledFrom(frame CallFrame) *Error {
	if frame.Position.Line == 0 {
		return e
	}
	withFrame := e.copy()
	withFrame.Trace = append([]CallFrame(nil), e.Trace...)
	withFrame.Trace = append(withFrame.Trace, frame)
	return withFrame
}

func (e *Error) At(position token.Position) *Error {
	if e.Position.Line > 0 || position.Line == 0 {
		return e
	}
	located := e.copy()
	located.Position = position
	return located
}

func (e *Error) Type() Type {
	return ERROR_OBJ
}

func (e *Error) Inspect() string { return e.Error() }

func (e *Error) Error() string {
	if len(e.Additional) == 0 && len(e.Trace) == 0 {
		return e.Diagnostic.String()
	}
	var out strings.Builder
	out.WriteString(e.Diagnostic.String())
	for _, d := range e.Additional {
		out.WriteByte('\n')
		out.WriteString(d.String())
	}
	for _, frame := range e.Trace {
		if frame.Name == "" {
			fmt.Fprintf(&out, "\n  called from %s", frame.Position)
		} else {
			fmt.Fprintf(&out, "\n  called from %s (%s)", frame.Position, frame.Name)
		}
	}
	return out.String()
}

func (e *Error) NeedsMoreInput() bool {
	if !e.Incomplete || len(e.Trace) != 0 {
		return false
	}
	for _, d := range e.Additional {
		if !d.Incomplete {
			return false
		}
	}
	return true
}

func (e *Error) Property(name string) Object {
	switch name {
	case "message":
		return &String{Value: e.Message}
	case "kind":
		return &String{Value: string(e.Kind)}
	case "file":
		return &String{Value: e.Position.File}
	case "line":
		return &Integer{Value: int64(e.Position.Line)}
	case "column":
		return &Integer{Value: int64(e.Position.Column)}
	default:
		return nil
	}
}
