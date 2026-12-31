package evaluator

import (
	"encoding/json"
	"fmt"
	"io"
	"monkey/object"
	"monkey/typing"
	"net/url"
	"os"
	"path/filepath"
	"strings"
)

var (
	// ARGV holds the command-line arguments after the interpreter executable.
	ARGV = &object.Array{}
	// STDIN wraps the process's standard input stream.
	STDIN = &object.Resource{Kind: "STDIN", Handle: os.Stdin}
	// STDOUT wraps the process's standard output stream.
	STDOUT = &object.Resource{Kind: "STDOUT", Handle: os.Stdout}
	// STDERR wraps the process's standard error stream.
	STDERR = &object.Resource{Kind: "STDERR", Handle: os.Stderr}
	// SEEK_START seeks relative to the beginning of a resource.
	SEEK_START = &object.Integer{Value: io.SeekStart}
	// SEEK_CURRENT seeks relative to the current position in a resource.
	SEEK_CURRENT = &object.Integer{Value: io.SeekCurrent}
	// SEEK_END seeks relative to the end of a resource.
	SEEK_END = &object.Integer{Value: io.SeekEnd}
)

func init() {
	for _, arg := range os.Args[1:] {
		ARGV.Elements = append(ARGV.Elements, &object.String{Value: arg})
	}

	superGlobals["ARGV"] = ARGV

	superGlobals["STDIN"] = STDIN

	superGlobals["STDOUT"] = STDOUT

	superGlobals["STDERR"] = STDERR

	superGlobals["SEEK_START"] = SEEK_START

	superGlobals["SEEK_CURRENT"] = SEEK_CURRENT

	superGlobals["SEEK_END"] = SEEK_END

	builtins["print"] = &object.Builtin{
		Fn: func(env *object.Environment, args ...object.Object) object.Object {
			if err := typing.Check(
				"print",
				args,
				typing.MinimumArgs(1),
			); err != nil {
				return newError("%s", err.Error())
			}

			stdout, ok := env.Get("STDOUT")
			if !ok {
				return newError("print: STDOUT is not defined")
			}

			resource, ok := stdout.Value.(*object.Resource)
			if !ok {
				return newError("print: STDOUT is not a resource")
			}

			writer, ok := resource.Handle.(io.Writer)
			if !ok {
				return newError("print: STDOUT is not writable")
			}

			if err := checkContainerCycles(args...); err != nil {
				return newError("print: %s", err)
			}
			for _, arg := range args {
				if _, err := io.WriteString(writer, arg.Inspect()); err != nil {
					return newError("print: %s", err)
				}
			}

			if _, err := io.WriteString(writer, "\n"); err != nil {
				return newError("print: %s", err)
			}

			return NULL
		},
	}

	builtins["input"] = &object.Builtin{
		Fn: func(env *object.Environment, args ...object.Object) object.Object {
			if err := typing.Check(
				"input",
				args,
				typing.RangeOfArgs(0, 1),
				typing.WithTypes(object.STRING_OBJ),
			); err != nil {
				return newError("%s", err.Error())
			}

			if len(args) == 1 {
				stdout, ok := env.Get("STDOUT")
				if !ok {
					return newError("input: STDOUT is not defined")
				}

				resource, ok := stdout.Value.(*object.Resource)
				if !ok {
					return newError("input: STDOUT is not a resource")
				}

				writer, ok := resource.Handle.(io.Writer)
				if !ok {
					return newError("input: STDOUT is not writable")
				}

				if _, err := io.WriteString(writer, args[0].(*object.String).Value); err != nil {
					return newError("input: %s", err)
				}
			}

			stdin, ok := env.Get("STDIN")
			if !ok {
				return newError("input: STDIN is not defined")
			}

			resource, ok := stdin.Value.(*object.Resource)
			if !ok {
				return newError("input: STDIN is not a resource")
			}

			reader, ok := resource.Handle.(io.Reader)
			if !ok {
				return newError("input: STDIN is not readable")
			}

			var line strings.Builder
			var buffer [1]byte
			for {
				n, err := reader.Read(buffer[:])
				if n > 0 {
					if buffer[0] == '\n' {
						break
					}
					line.WriteByte(buffer[0])
				}
				if err != nil {
					if err != io.EOF {
						return newError("input: %s", err)
					}
					break
				}
			}

			return &object.String{Value: strings.TrimSuffix(line.String(), "\r")}
		},
	}

	builtins["kind"] = &object.Builtin{
		Fn: func(env *object.Environment, args ...object.Object) object.Object {
			if err := typing.Check("kind", args, typing.ExactArgs(1), typing.WithTypes(object.RESOURCE_OBJ)); err != nil {
				return newError("%s", err.Error())
			}

			return &object.String{Value: args[0].(*object.Resource).Kind}
		},
	}

	builtins["open"] = &object.Builtin{
		Fn: func(env *object.Environment, args ...object.Object) object.Object {
			if err := typing.Check("open", args, typing.RangeOfArgs(1, 2), typing.AllOfType(object.STRING_OBJ)); err != nil {
				return newError("%s", err.Error())
			}

			path := args[0].(*object.String).Value

			if filepath.IsAbs(path) || filepath.VolumeName(path) != "" {
				path = "file://" + filepath.ToSlash(path)
			}

			u, err := url.Parse(path)
			if err != nil {
				return newError("open: %s", err)
			}

			if u.Scheme == "" {
				u.Scheme = "file"
				u.Path = path
			}

			mode := ""

			if len(args) == 2 {
				mode = args[1].(*object.String).Value
			}

			switch u.Scheme {
			case "file":
				var flags int

				if mode == "" {
					mode = "r"
				}

				switch mode {
				case "r":
					flags = os.O_RDONLY
				case "r+":
					flags = os.O_RDWR
				case "w":
					flags = os.O_WRONLY | os.O_CREATE | os.O_TRUNC
				case "w+":
					flags = os.O_RDWR | os.O_CREATE | os.O_TRUNC
				case "a":
					flags = os.O_WRONLY | os.O_CREATE | os.O_APPEND
				case "a+":
					flags = os.O_RDWR | os.O_CREATE | os.O_APPEND
				default:
					return newError("open: invalid mode %q", mode)
				}

				handle, err := os.OpenFile(filepath.FromSlash(u.Path), flags, 0644)
				if err != nil {
					return newError("open: %s", err.Error())
				}

				return &object.Resource{Kind: "FILE", Handle: handle}
			default:
				return newError("open: unsupported protocol %q", u.Scheme)
			}
		},
	}

	builtins["write"] = &object.Builtin{
		Fn: func(env *object.Environment, args ...object.Object) object.Object {
			if err := typing.Check("write", args, typing.RangeOfArgs(2, 3), typing.WithTypes(object.RESOURCE_OBJ, object.STRING_OBJ, object.INTEGER_OBJ)); err != nil {
				return newError("%s", err.Error())
			}

			resource := args[0].(*object.Resource)
			writer, ok := resource.Handle.(io.Writer)
			if !ok {
				return newError("write: resource is not writable")
			}

			data := args[1].(*object.String).Value
			if len(args) == 3 {
				length := args[2].(*object.Integer).Value
				if length < 0 {
					return newError("write: length must not be negative")
				}
				if length < int64(len(data)) {
					data = data[:length]
				}
			}

			n, err := io.WriteString(writer, data)
			if err != nil {
				return newError("write: %s", err)
			}
			return &object.Integer{Value: int64(n)}
		},
	}

	builtins["read"] = &object.Builtin{
		Fn: func(env *object.Environment, args ...object.Object) object.Object {
			if err := typing.Check("read", args, typing.ExactArgs(2), typing.WithTypes(object.RESOURCE_OBJ, object.INTEGER_OBJ)); err != nil {
				return newError("%s", err.Error())
			}

			length := args[1].(*object.Integer).Value
			if length < 0 {
				return newError("read: length must not be negative")
			}

			resource := args[0].(*object.Resource)
			reader, ok := resource.Handle.(io.Reader)
			if !ok {
				return newError("read: resource is not readable")
			}

			buffer := make([]byte, length)
			n, err := reader.Read(buffer)
			if err != nil && err != io.EOF {
				return newError("read: %s", err)
			}
			return &object.String{Value: string(buffer[:n])}
		},
	}

	builtins["seek"] = &object.Builtin{
		Fn: func(env *object.Environment, args ...object.Object) object.Object {
			if err := typing.Check("seek", args, typing.RangeOfArgs(2, 3), typing.WithTypes(object.RESOURCE_OBJ, object.INTEGER_OBJ, object.INTEGER_OBJ)); err != nil {
				return newError("%s", err.Error())
			}

			resource := args[0].(*object.Resource)
			seeker, ok := resource.Handle.(io.Seeker)
			if !ok {
				return newError("seek: resource is not seekable")
			}

			whence := int64(io.SeekStart)
			if len(args) == 3 {
				whence = args[2].(*object.Integer).Value
			}
			switch whence {
			case io.SeekStart, io.SeekCurrent, io.SeekEnd:
			default:
				return newError("seek: invalid whence %d (use SEEK_START, SEEK_CURRENT, or SEEK_END)", whence)
			}

			position, err := seeker.Seek(args[1].(*object.Integer).Value, int(whence))
			if err != nil {
				return newError("seek: %s", err)
			}
			return &object.Integer{Value: position}
		},
	}

	builtins["close"] = &object.Builtin{
		Fn: func(env *object.Environment, args ...object.Object) object.Object {
			if err := typing.Check("close", args, typing.ExactArgs(1), typing.WithTypes(object.RESOURCE_OBJ)); err != nil {
				return newError("%s", err.Error())
			}

			resource := args[0].(*object.Resource)
			closer, ok := resource.Handle.(io.Closer)
			if !ok {
				return newError("close: resource is not closable")
			}
			if err := closer.Close(); err != nil {
				return newError("close: %s", err)
			}
			return NULL
		},
	}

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
			return decodeJSON(args[0].(*object.String).Value, depth)
		},
	}
}

func checkContainerCycles(values ...object.Object) error {
	visiting := make(map[object.Object]bool)
	var visit func(object.Object) error
	visit = func(value object.Object) error {
		switch value.(type) {
		case *object.Array, *object.Hash:
		default:
			return nil
		}
		if active, seen := visiting[value]; seen {
			if active {
				return fmt.Errorf("cyclic reference in %s", value.Type())
			}
			return nil
		}
		visiting[value] = true
		switch value := value.(type) {
		case *object.Array:
			for _, item := range value.Elements {
				if err := visit(item); err != nil {
					return err
				}
			}
		case *object.Hash:
			for _, pair := range value.Pairs {
				if err := visit(pair.Value); err != nil {
					return err
				}
			}
		}
		visiting[value] = false
		return nil
	}
	for _, value := range values {
		if err := visit(value); err != nil {
			return err
		}
	}
	return nil
}

type jsonWriter struct {
	maxDepth int64
	active   map[object.Object]bool
}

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

const defaultJSONDepth int64 = 512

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

type jsonReader struct {
	source   string
	decoder  *json.Decoder
	maxDepth int64
}

func decodeJSON(source string, maxDepth int64) object.Object {
	decoder := json.NewDecoder(strings.NewReader(source))
	decoder.UseNumber()
	reader := jsonReader{source: source, decoder: decoder, maxDepth: maxDepth}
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
					return reader.failure(int64(len(source)), syntax.Error())
				}
				return reader.failure(syntax.Offset-1, syntax.Error())
			}
			return reader.failure(decoder.InputOffset(), err.Error())
		default:
			if err == io.EOF || err == io.ErrUnexpectedEOF {
				return reader.failure(int64(len(source)), "unexpected end of JSON input")
			}
			return reader.failure(decoder.InputOffset(), err.Error())
		}
	}

	// Only whitespace may follow the first JSON value.
	rest := strings.TrimLeft(source[decoder.InputOffset():], " \t\r\n")
	if rest != "" {
		return reader.failure(int64(len(source)-len(rest)), "invalid trailing data")
	}
	return value
}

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
		return nil, r.failure(r.decoder.InputOffset()-int64(len(value)), fmt.Sprintf("JSON number %q is out of range", value))
	case json.Delim:
		if depth >= r.maxDepth {
			return nil, r.failure(r.decoder.InputOffset()-1, fmt.Sprintf("exceeded maximum JSON nesting depth of %d", r.maxDepth))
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
					return nil, r.failure(keyOffset, err.Error())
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
	return nil, r.failure(r.decoder.InputOffset(), fmt.Sprintf("unexpected JSON token %v", tok))
}

func (r jsonReader) failure(offset int64, message string) *object.Error {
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
