package evaluator

import (
	"monkey/object"
	"monkey/typing"
	"regexp"
	"strings"
)

func init() {
	builtins["regex_match"] = &object.Builtin{
		Fn: func(_ *object.Environment, args ...object.Object) object.Object {
			if err := typing.Check("regex_match", args, typing.ExactArgs(2), typing.AllOfType(object.STRING_OBJ)); err != nil {
				return newError("%s", err)
			}
			pattern, err := compileRegex("regex_match", args[0].(*object.String).Value)
			if err != nil {
				return err
			}
			return nativeBoolToBooleanObject(pattern.MatchString(args[1].(*object.String).Value))
		},
	}

	builtins["regex_find"] = &object.Builtin{
		Fn: func(_ *object.Environment, args ...object.Object) object.Object {
			if err := typing.Check("regex_find", args, typing.ExactArgs(2), typing.AllOfType(object.STRING_OBJ)); err != nil {
				return newError("%s", err)
			}
			pattern, err := compileRegex("regex_find", args[0].(*object.String).Value)
			if err != nil {
				return err
			}
			text := args[1].(*object.String).Value
			match := pattern.FindStringSubmatchIndex(text)
			if match == nil {
				return NULL
			}
			return regexCaptures(text, match)
		},
	}

	builtins["regex_find_all"] = &object.Builtin{
		Fn: func(_ *object.Environment, args ...object.Object) object.Object {
			if err := typing.Check("regex_find_all", args, typing.ExactArgs(2), typing.AllOfType(object.STRING_OBJ)); err != nil {
				return newError("%s", err)
			}
			pattern, err := compileRegex("regex_find_all", args[0].(*object.String).Value)
			if err != nil {
				return err
			}
			text := args[1].(*object.String).Value
			matches := pattern.FindAllStringSubmatchIndex(text, -1)
			elements := make([]object.Object, len(matches))
			for i, match := range matches {
				elements[i] = regexCaptures(text, match)
			}
			return &object.Array{Elements: elements}
		},
	}

	builtins["regex_replace"] = &object.Builtin{
		Fn: func(_ *object.Environment, args ...object.Object) object.Object {
			if err := typing.Check("regex_replace", args, typing.ExactArgs(3), typing.AllOfType(object.STRING_OBJ)); err != nil {
				return newError("%s", err)
			}
			pattern, err := compileRegex("regex_replace", args[0].(*object.String).Value)
			if err != nil {
				return err
			}
			text, replacement := args[1].(*object.String).Value, args[2].(*object.String).Value
			return &object.String{Value: pattern.ReplaceAllString(text, replacement)}
		},
	}

	builtins["regex_replace_func"] = &object.Builtin{Fn: regexReplaceFunc}

	builtins["regex_split"] = &object.Builtin{
		Fn: func(_ *object.Environment, args ...object.Object) object.Object {
			if err := typing.Check("regex_split", args, typing.ExactArgs(2), typing.AllOfType(object.STRING_OBJ)); err != nil {
				return newError("%s", err)
			}
			pattern, err := compileRegex("regex_split", args[0].(*object.String).Value)
			if err != nil {
				return err
			}
			parts := pattern.Split(args[1].(*object.String).Value, -1)
			elements := make([]object.Object, len(parts))
			for i, part := range parts {
				elements[i] = &object.String{Value: part}
			}
			return &object.Array{Elements: elements}
		},
	}

	builtins["regex_quote"] = &object.Builtin{
		Fn: func(_ *object.Environment, args ...object.Object) object.Object {
			if err := typing.Check("regex_quote", args, typing.ExactArgs(1), typing.AllOfType(object.STRING_OBJ)); err != nil {
				return newError("%s", err)
			}
			return &object.String{Value: regexp.QuoteMeta(args[0].(*object.String).Value)}
		},
	}
}

func compileRegex(name, source string) (*regexp.Regexp, *object.Error) {
	pattern, err := regexp.Compile(source)
	if err != nil {
		return nil, newError("%s: invalid pattern: %s", name, err)
	}
	return pattern, nil
}

func regexCaptures(text string, match []int) *object.Array {
	captures := make([]object.Object, len(match)/2)
	for i := range captures {
		start, end := match[2*i], match[2*i+1]
		if start < 0 {
			captures[i] = NULL
		} else {
			captures[i] = &object.String{Value: text[start:end]}
		}
	}
	return &object.Array{Elements: captures}
}

func regexReplaceFunc(env *object.Environment, args ...object.Object) object.Object {
	const name = "regex_replace_func"
	if err := typing.Check(name, args, typing.ExactArgs(3), typing.WithTypes(object.STRING_OBJ, object.STRING_OBJ)); err != nil {
		return newError("%s", err)
	}
	callback := args[2]
	if !isCallable(callback) {
		return newError("%s: third argument must be callable, got %s", name, callback.Type())
	}
	pattern, err := compileRegex(name, args[0].(*object.String).Value)
	if err != nil {
		return err
	}
	text := args[1].(*object.String).Value
	matches := pattern.FindAllStringSubmatchIndex(text, -1)
	if len(matches) == 0 {
		return args[1]
	}

	var result strings.Builder
	previous := 0
	for _, match := range matches {
		captures := regexCaptures(text, match)
		value := applyFunction(callback, []object.Object{captures.Elements[0], captures}, env, object.CallFrame{Name: name + " callback"})
		if isRaisedError(value) {
			return value
		}
		replacement, ok := value.(*object.String)
		if !ok {
			return newError("%s: callback must return a STRING, got %s", name, value.Type())
		}
		result.WriteString(text[previous:match[0]])
		result.WriteString(replacement.Value)
		previous = match[1]
	}
	result.WriteString(text[previous:])
	return &object.String{Value: result.String()}
}
