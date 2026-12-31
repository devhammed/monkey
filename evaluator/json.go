package evaluator

import (
	"encoding/json"
	"fmt"
	"io"
	"monkey/object"
	"monkey/typing"
	"strings"
)

func init() {
	builtins["json_encode"] = &object.Builtin{
		Fn: func(env *object.Environment, args ...object.Object) object.Object {
			if err := typing.Check(
				"json_encode",
				args,
				typing.RangeOfArgs(1, 2),
				typing.WithTypes(typing.AnyType, object.INTEGER_OBJ),
			); err != nil {
				return newError("%s", err.Error())
			}

			depth, err := jsonDepth(args)
			if err != nil {
				return newError("json_encode: %s", err)
			}
			writer := jsonWriter{maxDepth: depth, active: make(map[object.Object]bool)}
			value, err := writer.convert(args[0], 0)
			if err != nil {
				return newError("json_encode: %s", err)
			}
			encoded, err := json.Marshal(value)
			if err != nil {
				return newError("json_encode: %s", err)
			}
			return &object.String{Value: string(encoded)}
		},
	}

	builtins["json_decode"] = &object.Builtin{
		Fn: func(env *object.Environment, args ...object.Object) object.Object {
			if err := typing.Check(
				"json_decode",
				args,
				typing.RangeOfArgs(1, 2),
				typing.WithTypes(object.STRING_OBJ, object.INTEGER_OBJ),
			); err != nil {
				return newError("%s", err.Error())
			}

			depth, err := jsonDepth(args)
			if err != nil {
				return newError("json_decode: %s", err)
			}

			source := args[0].(*object.String).Value
			decoder := json.NewDecoder(strings.NewReader(source))
			decoder.UseNumber()
			reader := jsonReader{source: source, decoder: decoder, maxDepth: depth}
			value, err := reader.readValue(0)
			if err != nil {
				switch err := err.(type) {
				case *object.Error:
					return err
				case *json.SyntaxError:
					// Token may report an offset relative to the scanned scalar tokens,
					// omitting punctuation and whitespace. On malformed input only,
					// use the whole-document validator to get its absolute offset.
					var raw json.RawMessage
					if syntax, ok := json.Unmarshal([]byte(source), &raw).(*json.SyntaxError); ok {
						if syntax.Error() == "unexpected end of JSON input" {
							return reader.errorAt(int64(len(source)), syntax.Error())
						}
						return reader.errorAt(syntax.Offset-1, syntax.Error())
					}
					return reader.errorAt(decoder.InputOffset(), err.Error())
				default:
					if err == io.EOF || err == io.ErrUnexpectedEOF {
						return reader.errorAt(int64(len(source)), "unexpected end of JSON input")
					}
					return reader.errorAt(decoder.InputOffset(), err.Error())
				}
			}

			// Only whitespace may follow the first JSON value.
			rest := strings.TrimLeft(source[decoder.InputOffset():], " \t\r\n")
			if rest != "" {
				return reader.errorAt(int64(len(source)-len(rest)), "invalid trailing data")
			}
			return value
		},
	}
}

// jsonWriter prepares Monkey values for encoding/json.
type jsonWriter struct {
	// maxDepth limits how many arrays or objects may be nested.
	maxDepth int64
	// active tracks containers on the current recursion path to detect cycles.
	active map[object.Object]bool
}

// convert builds a Go value suitable for JSON marshaling. The depth is the
// number of enclosing containers, and hash keys use their displayed text.
func (w jsonWriter) convert(value object.Object, depth int64) (any, error) {
	switch value.(type) {
	case *object.Array, *object.Hash:
		if w.active[value] {
			return nil, fmt.Errorf("cyclic reference in %s", value.Type())
		}
		if depth >= w.maxDepth {
			return nil, fmt.Errorf("exceeded maximum JSON nesting depth of %d", w.maxDepth)
		}
		w.active[value] = true
		defer delete(w.active, value)
	}

	switch value := value.(type) {
	case *object.Null:
		return nil, nil
	case *object.Boolean:
		return value.Value, nil
	case *object.Integer:
		return value.Value, nil
	case *object.Float:
		return value.Value, nil
	case *object.String:
		return value.Value, nil
	case *object.Array:
		result := make([]any, len(value.Elements))
		for i, element := range value.Elements {
			converted, err := w.convert(element, depth+1)
			if err != nil {
				return nil, err
			}
			result[i] = converted
		}
		return result, nil
	case *object.Hash:
		result := make(map[string]any, len(value.Pairs))
		for _, pair := range value.Pairs {
			converted, err := w.convert(pair.Value, depth+1)
			if err != nil {
				return nil, err
			}
			result[pair.Key.Inspect()] = converted
		}
		return result, nil
	default:
		return nil, fmt.Errorf("unsupported object type %s", value.Type())
	}
}

// defaultJSONDepth is the nesting limit when the caller supplies no depth.
const defaultJSONDepth int64 = 512

// jsonDepth selects the default or validates the positive depth argument.
// The caller has already checked the argument count and types.
func jsonDepth(args []object.Object) (int64, error) {
	if len(args) == 1 {
		return defaultJSONDepth, nil
	}
	depth := args[1].(*object.Integer).Value
	if depth < 1 {
		return 0, fmt.Errorf("depth must be positive, got %d", depth)
	}
	return depth, nil
}

// jsonReader converts JSON tokens to Monkey values and locates payload errors.
type jsonReader struct {
	// source is the original JSON text used to turn byte offsets into locations.
	source string
	// decoder supplies successive tokens and the current byte offset.
	decoder *json.Decoder
	// maxDepth limits how many arrays or objects may be nested.
	maxDepth int64
}

// readValue consumes one JSON value from the decoder, including any nested
// elements. The depth is the number of enclosing containers.
func (r jsonReader) readValue(depth int64) (object.Object, error) {
	tok, err := r.decoder.Token()
	if err != nil {
		return nil, err
	}
	switch value := tok.(type) {
	case nil:
		return NULL, nil
	case bool:
		return nativeBoolToBooleanObject(value), nil
	case string:
		return &object.String{Value: value}, nil
	case json.Number:
		if !strings.ContainsAny(string(value), ".eE") {
			if integer, err := value.Int64(); err == nil {
				return &object.Integer{Value: integer}, nil
			}
		}
		if number, err := value.Float64(); err == nil {
			return &object.Float{Value: number}, nil
		}
		return nil, r.errorAt(r.decoder.InputOffset()-int64(len(value)), fmt.Sprintf("JSON number %q is out of range", value))
	case json.Delim:
		if depth >= r.maxDepth {
			return nil, r.errorAt(r.decoder.InputOffset()-1, fmt.Sprintf("exceeded maximum JSON nesting depth of %d", r.maxDepth))
		}
		switch value {
		case '[':
			array := &object.Array{}
			for r.decoder.More() {
				item, err := r.readValue(depth + 1)
				if err != nil {
					return nil, err
				}
				array.Elements = append(array.Elements, item)
			}
			_, err := r.decoder.Token() // Checks the closing bracket.
			return array, err
		case '{':
			hash := &object.Hash{Pairs: make(map[object.HashKey]object.HashPair)}
			for r.decoder.More() {
				key, err := r.decoder.Token()
				if err != nil {
					return nil, err
				}
				// Decoder.Token enforces that object keys are strings.
				stringKey := &object.String{Value: key.(string)}
				keyOffset := r.decoder.InputOffset()
				keyHash, err := stringKey.HashKey()
				if err != nil {
					return nil, r.errorAt(keyOffset, err.Error())
				}
				item, err := r.readValue(depth + 1)
				if err != nil {
					return nil, err
				}
				hash.Pairs[keyHash] = object.HashPair{Key: stringKey, Value: item}
			}
			_, err := r.decoder.Token() // Checks the closing brace.
			return hash, err
		}
	}
	return nil, r.errorAt(r.decoder.InputOffset(), fmt.Sprintf("unexpected JSON token %v", tok))
}

// errorAt builds a raised decoding error with a one-based JSON line and
// column from a payload byte offset. The Monkey call-site position is separate.
func (r jsonReader) errorAt(offset int64, message string) *object.Error {
	line, column := 1, 1
	for i, ch := range r.source[:min(max(offset, 0), int64(len(r.source)))] {
		switch ch {
		case '\r':
			line++
			column = 1
		case '\n':
			if i == 0 || r.source[i-1] != '\r' {
				line++
			}
			column = 1
		default:
			column++
		}
	}
	return newError("json_decode: JSON line %d, column %d: %s", line, column, message)
}
