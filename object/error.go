package object

import (
	"fmt"
	"monkey/token"
	"strings"
)

// ErrorKind classifies a Monkey diagnostic.
type ErrorKind string

const (
	// LexicalError identifies an error encountered while tokenizing source text.
	LexicalError ErrorKind = "LexicalError"
	// SyntaxError identifies an error encountered while parsing tokens.
	SyntaxError ErrorKind = "SyntaxError"
	// RuntimeError identifies an error encountered during evaluation.
	RuntimeError ErrorKind = "RuntimeError"
)

// Diagnostic describes an error and its optional source location.
type Diagnostic struct {
	// Kind classifies the error.
	Kind ErrorKind
	// Position is the source location, when known.
	Position token.Position
	// Message describes the error without the kind or location prefix.
	Message string
	// Incomplete reports whether the diagnostic indicates incomplete input.
	Incomplete bool
}

// String formats the kind and message, prefixing the position if its line is positive.
func (d Diagnostic) String() string {
	message := string(d.Kind) + ": " + d.Message
	if d.Position.Line > 0 {
		return d.Position.String() + ": " + message
	}
	return message
}

// Error is a Monkey error that can be raised or used as an ordinary value.
type Error struct {
	// Diagnostic is the primary error diagnostic.
	Diagnostic
	// Additional holds any other diagnostics, in display order.
	Additional []Diagnostic
	// Trace holds recorded call frames, in display order.
	Trace []CallFrame
	// unraised distinguishes an ordinary error value from a raised error
	// that interrupts evaluation. The zero value denotes a raised error.
	unraised bool
	// origin points to the original error when this is a copy, so changes to
	// raised state or diagnostic context do not change its identity.
	origin *Error
}

// NewErrorValue constructs an unraised error with the given message and kind.
func NewErrorValue(message string, kind ErrorKind) *Error {
	return &Error{Diagnostic: Diagnostic{Kind: kind, Message: message}, unraised: true}
}

// AsRaisedError returns value as an *Error if it is non-nil and raised.
func AsRaisedError(value Object) (*Error, bool) {
	err, ok := value.(*Error)
	if !ok || err == nil || err.unraised {
		return nil, false
	}
	return err, true
}

// Same reports whether e and other share an original error rather than
// comparing their diagnostics. Two nil errors also compare as the same.
func (e *Error) Same(other *Error) bool {
	return e.identity() == other.identity()
}

// identity returns the original error, or e itself if it has no origin.
func (e *Error) identity() *Error {
	if e != nil && e.origin != nil {
		return e.origin
	}
	return e
}

// copy makes a shallow copy without changing the error's identity.
// The copy shares the diagnostic and trace slices until replaced.
func (e *Error) copy() *Error {
	copied := *e
	copied.origin = e.identity()
	return &copied
}

// Catch returns an unraised copy of e with the same error identity.
func (e *Error) Catch() *Error {
	caught := e.copy()
	caught.unraised = true
	return caught
}

// Raise returns a raised copy of e with the same error identity.
func (e *Error) Raise() *Error {
	raised := e.copy()
	raised.unraised = false
	return raised
}

// CallFrame describes a call site in an error trace.
type CallFrame struct {
	// Position is the source location of the call.
	Position token.Position
	// Name is an optional label for the call.
	Name string
}

// CalledFrom returns a copy of e with frame appended to its trace.
// If the frame's position has a zero line number, it returns e unchanged.
func (e *Error) CalledFrom(frame CallFrame) *Error {
	if frame.Position.Line == 0 {
		return e
	}
	withFrame := e.copy()
	withFrame.Trace = append([]CallFrame(nil), e.Trace...)
	withFrame.Trace = append(withFrame.Trace, frame)
	return withFrame
}

// At returns a copy of e with the given position. It returns e unchanged if
// the error already has a positive line number or position has a zero line number.
func (e *Error) At(position token.Position) *Error {
	if e.Position.Line > 0 || position.Line == 0 {
		return e
	}
	located := e.copy()
	located.Position = position
	return located
}

// Type returns ERROR_OBJ.
func (e *Error) Type() Type {
	return ERROR_OBJ
}

// Inspect returns the same diagnostic text as Error.
func (e *Error) Inspect() string { return e.Error() }

// Error formats the primary diagnostic, any additional diagnostics, and the call trace.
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

// NeedsMoreInput reports whether all diagnostics indicate incomplete input
// and no call trace has been recorded.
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

// Property returns the named error property. Additional diagnostics and trace
// frames are returned as fresh arrays of hashes. Unknown names return nil.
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
	case "additional":
		entries := make([]Object, len(e.Additional))
		for i, d := range e.Additional {
			entries[i] = errorDetail(d.Position, map[string]string{"kind": string(d.Kind), "message": d.Message})
		}
		return &Array{Elements: entries}
	case "trace":
		entries := make([]Object, len(e.Trace))
		for i, frame := range e.Trace {
			entries[i] = errorDetail(frame.Position, map[string]string{"name": frame.Name})
		}
		return &Array{Elements: entries}
	default:
		return nil
	}
}

// errorDetail builds a fresh hash for a diagnostic or call frame, combining
// its string fields with file, line, and column from position.
func errorDetail(position token.Position, fields map[string]string) *Hash {
	pairs := make(map[HashKey]HashPair, len(fields)+3)
	put := func(name string, value Object) {
		key := &String{Value: name}
		hash, _ := key.HashKey()
		pairs[hash] = HashPair{Key: key, Value: value}
	}
	for name, value := range fields {
		put(name, &String{Value: value})
	}
	put("file", &String{Value: position.File})
	put("line", &Integer{Value: int64(position.Line)})
	put("column", &Integer{Value: int64(position.Column)})
	return &Hash{Pairs: pairs}
}
