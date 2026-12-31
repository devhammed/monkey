package evaluator

import (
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

	builtins["ARGV"] = ARGV

	builtins["STDIN"] = STDIN

	builtins["STDOUT"] = STDOUT

	builtins["STDERR"] = STDERR

	builtins["SEEK_START"] = SEEK_START

	builtins["SEEK_CURRENT"] = SEEK_CURRENT

	builtins["SEEK_END"] = SEEK_END

	builtins["print"] = &object.Builtin{
		Fn: func(env *object.Environment, args ...object.Object) object.Object {
			if err := typing.Check(
				"print",
				args,
				typing.MinimumArgs(1),
			); err != nil {
				return newError("%s", err.Error())
			}

			stdout, ok := lookupBinding(env, "STDOUT")
			if !ok {
				return newError("print: STDOUT is not defined")
			}

			resource, ok := stdout.(*object.Resource)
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
				stdout, ok := lookupBinding(env, "STDOUT")
				if !ok {
					return newError("input: STDOUT is not defined")
				}

				resource, ok := stdout.(*object.Resource)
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

			stdin, ok := lookupBinding(env, "STDIN")
			if !ok {
				return newError("input: STDIN is not defined")
			}

			resource, ok := stdin.(*object.Resource)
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
