package evaluator

import (
	"monkey/object"
	"monkey/typing"
	"os"
	"path/filepath"
	"strings"
)

var (
	// NULL is the shared Monkey null value.
	NULL = &object.Null{}
	// TRUE is the shared Monkey boolean true value.
	TRUE = &object.Boolean{Value: true}
	// FALSE is the shared Monkey boolean false value.
	FALSE = &object.Boolean{Value: false}
	// VERSION is the interpreter version exposed to Monkey programs.
	VERSION = &object.String{Value: "v0.2.7"}
)

func init() {
	builtins["VERSION"] = VERSION

	builtins["error"] = &object.Builtin{
		Fn: func(env *object.Environment, args ...object.Object) object.Object {
			if err := typing.Check("error", args, typing.RangeOfArgs(1, 2), typing.AllOfType(object.STRING_OBJ)); err != nil {
				return newError("%s", err)
			}

			kind := object.RuntimeError
			if len(args) == 2 {
				kind = object.ErrorKind(args[1].(*object.String).Value)
				if strings.TrimSpace(string(kind)) == "" {
					return newError("error: kind must not be empty")
				}
			}
			return object.NewErrorValue(args[0].(*object.String).Value, kind)
		},
	}

	builtins["require"] = &object.Builtin{
		Fn: func(env *object.Environment, args ...object.Object) object.Object {
			if err := typing.Check(
				"require",
				args,
				typing.ExactArgs(1),
				typing.WithTypes(object.STRING_OBJ),
			); err != nil {
				return newError("%s", err.Error())
			}

			file := args[0].Inspect()
			abs, err := filepath.Abs(file)
			if err != nil {
				return newError("require: failed to get absolute path for file: %s", err.Error())
			}
			key := moduleCacheKey(abs)
			if cached, ok := env.CachedModule(key); ok {
				if cached == nil {
					return newError("require: circular load of %q", abs)
				}
				return cached
			}

			data, err := os.ReadFile(abs)
			if err != nil {
				return newError("require: failed to read file: %s", err)
			}

			env.CacheModule(key, nil)
			moduleEnv := object.NewModuleEnvironment(env)
			evaluated := Run(string(data), abs, filepath.Dir(abs), false, moduleEnv)
			return cacheModuleResult(moduleEnv, key, evaluated)
		},
	}

	builtins["len"] = &object.Builtin{
		Fn: func(env *object.Environment, args ...object.Object) object.Object {
			if err := typing.Check(
				"len",
				args,
				typing.ExactArgs(1),
			); err != nil {
				return newError("%s", err.Error())
			}

			switch arg := args[0].(type) {
			case *object.Array:
				return &object.Integer{Value: int64(len(arg.Elements))}
			case *object.String:
				return &object.Integer{Value: int64(len(arg.Value))}
			case *object.Hash:
				return &object.Integer{Value: int64(len(arg.Pairs))}
			default:
				return newError("len: expected an ARRAY, a HASH, or a STRING, got %s",
					args[0].Type())
			}
		},
	}

	builtins["type"] = &object.Builtin{
		Fn: func(env *object.Environment, args ...object.Object) object.Object {
			if err := typing.Check(
				"type",
				args,
				typing.ExactArgs(1),
			); err != nil {
				return newError("%s", err.Error())
			}

			return &object.String{Value: string(args[0].Type())}
		},
	}
}

func moduleCacheKey(abs string) string {
	if resolved, err := filepath.EvalSymlinks(abs); err == nil {
		return resolved
	}
	return abs
}

func cacheModuleResult(env *object.Environment, key string, result object.Object) object.Object {
	if !isRaisedError(result) {
		result = env.Exports()
	}
	env.CacheModule(key, result)
	return result
}
