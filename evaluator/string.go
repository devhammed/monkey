package evaluator

import (
	"fmt"
	"math"
	"monkey/object"
	"monkey/typing"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

func init() {
	builtins["str_upper"] = &object.Builtin{Fn: func(_ *object.Environment, args ...object.Object) object.Object {
		if err := typing.Check("str_upper", args, typing.ExactArgs(1), typing.AllOfType(object.STRING_OBJ)); err != nil {
			return newError("%s", err)
		}
		return &object.String{Value: strings.ToUpper(args[0].(*object.String).Value)}
	}}

	builtins["str_lower"] = &object.Builtin{Fn: func(_ *object.Environment, args ...object.Object) object.Object {
		if err := typing.Check("str_lower", args, typing.ExactArgs(1), typing.AllOfType(object.STRING_OBJ)); err != nil {
			return newError("%s", err)
		}
		return &object.String{Value: strings.ToLower(args[0].(*object.String).Value)}
	}}

	builtins["str_trim"] = &object.Builtin{Fn: func(_ *object.Environment, args ...object.Object) object.Object {
		if err := typing.Check("str_trim", args, typing.ExactArgs(1), typing.AllOfType(object.STRING_OBJ)); err != nil {
			return newError("%s", err)
		}
		return &object.String{Value: strings.TrimSpace(args[0].(*object.String).Value)}
	}}

	builtins["str_reverse"] = &object.Builtin{Fn: func(_ *object.Environment, args ...object.Object) object.Object {
		if err := typing.Check("str_reverse", args, typing.ExactArgs(1), typing.AllOfType(object.STRING_OBJ)); err != nil {
			return newError("%s", err)
		}
		runes := []rune(args[0].(*object.String).Value)
		slices.Reverse(runes)
		return &object.String{Value: string(runes)}
	}}

	builtins["str_ucfirst"] = &object.Builtin{Fn: func(_ *object.Environment, args ...object.Object) object.Object {
		if err := typing.Check("str_ucfirst", args, typing.ExactArgs(1), typing.AllOfType(object.STRING_OBJ)); err != nil {
			return newError("%s", err)
		}
		text := args[0].(*object.String).Value
		first, size := utf8.DecodeRuneInString(text)
		upper := unicode.ToUpper(first)
		if upper == first {
			return args[0]
		}
		return &object.String{Value: string(upper) + text[size:]}
	}}

	builtins["str_ucwords"] = &object.Builtin{Fn: func(_ *object.Environment, args ...object.Object) object.Object {
		if err := typing.Check("str_ucwords", args, typing.ExactArgs(1), typing.AllOfType(object.STRING_OBJ)); err != nil {
			return newError("%s", err)
		}
		text := args[0].(*object.String).Value
		wordStart := true
		return &object.String{Value: strings.Map(func(r rune) rune {
			if unicode.IsSpace(r) {
				wordStart = true
			} else if wordStart {
				wordStart = false
				return unicode.ToUpper(r)
			}
			return r
		}, text)}
	}}

	builtins["str_chars"] = &object.Builtin{Fn: func(_ *object.Environment, args ...object.Object) object.Object {
		if err := typing.Check("str_chars", args, typing.ExactArgs(1), typing.AllOfType(object.STRING_OBJ)); err != nil {
			return newError("%s", err)
		}
		return &object.Integer{Value: int64(utf8.RuneCountInString(args[0].(*object.String).Value))}
	}}

	builtins["str_slice"] = &object.Builtin{Fn: func(_ *object.Environment, args ...object.Object) object.Object {
		if err := typing.Check("str_slice", args, typing.RangeOfArgs(2, 3), typing.WithTypes(object.STRING_OBJ, object.INTEGER_OBJ, object.INTEGER_OBJ)); err != nil {
			return newError("%s", err)
		}
		text := []rune(args[0].(*object.String).Value)
		start, end := sliceBounds(len(text), args)
		return &object.String{Value: string(text[start:end])}
	}}

	builtins["str_contains"] = &object.Builtin{Fn: func(_ *object.Environment, args ...object.Object) object.Object {
		if err := typing.Check("str_contains", args, typing.ExactArgs(2), typing.AllOfType(object.STRING_OBJ)); err != nil {
			return newError("%s", err)
		}
		return nativeBoolToBooleanObject(strings.Contains(args[0].(*object.String).Value, args[1].(*object.String).Value))
	}}

	builtins["str_has_prefix"] = &object.Builtin{Fn: func(_ *object.Environment, args ...object.Object) object.Object {
		if err := typing.Check("str_has_prefix", args, typing.ExactArgs(2), typing.AllOfType(object.STRING_OBJ)); err != nil {
			return newError("%s", err)
		}
		return nativeBoolToBooleanObject(strings.HasPrefix(args[0].(*object.String).Value, args[1].(*object.String).Value))
	}}

	builtins["str_has_suffix"] = &object.Builtin{Fn: func(_ *object.Environment, args ...object.Object) object.Object {
		if err := typing.Check("str_has_suffix", args, typing.ExactArgs(2), typing.AllOfType(object.STRING_OBJ)); err != nil {
			return newError("%s", err)
		}
		return nativeBoolToBooleanObject(strings.HasSuffix(args[0].(*object.String).Value, args[1].(*object.String).Value))
	}}

	builtins["str_index"] = &object.Builtin{Fn: func(_ *object.Environment, args ...object.Object) object.Object {
		if err := typing.Check("str_index", args, typing.ExactArgs(2), typing.AllOfType(object.STRING_OBJ)); err != nil {
			return newError("%s", err)
		}
		text := args[0].(*object.String).Value
		index := strings.Index(text, args[1].(*object.String).Value)
		if index >= 0 {
			index = utf8.RuneCountInString(text[:index])
		}
		return &object.Integer{Value: int64(index)}
	}}

	builtins["str_split"] = &object.Builtin{Fn: func(_ *object.Environment, args ...object.Object) object.Object {
		if err := typing.Check("str_split", args, typing.ExactArgs(2), typing.AllOfType(object.STRING_OBJ)); err != nil {
			return newError("%s", err)
		}
		parts := strings.Split(args[0].(*object.String).Value, args[1].(*object.String).Value)
		elements := make([]object.Object, len(parts))
		for i, part := range parts {
			elements[i] = &object.String{Value: part}
		}
		return &object.Array{Elements: elements}
	}}

	builtins["str_replace"] = &object.Builtin{Fn: func(_ *object.Environment, args ...object.Object) object.Object {
		if err := typing.Check("str_replace", args, typing.ExactArgs(3), typing.AllOfType(object.STRING_OBJ)); err != nil {
			return newError("%s", err)
		}
		return &object.String{Value: strings.ReplaceAll(args[0].(*object.String).Value, args[1].(*object.String).Value, args[2].(*object.String).Value)}
	}}

	builtins["str_repeat"] = &object.Builtin{Fn: func(_ *object.Environment, args ...object.Object) object.Object {
		if err := typing.Check("str_repeat", args, typing.ExactArgs(2), typing.WithTypes(object.STRING_OBJ, object.INTEGER_OBJ)); err != nil {
			return newError("%s", err)
		}
		text := args[0].(*object.String).Value
		count := args[1].(*object.Integer).Value
		if count < 0 {
			return newError("str_repeat: count must not be negative, got %d", count)
		}
		if len(text) == 0 {
			return args[0]
		}
		if count > int64(math.MaxInt/len(text)) {
			return newError("str_repeat: result is too large")
		}
		return &object.String{Value: strings.Repeat(text, int(count))}
	}}

	builtins["str_format"] = &object.Builtin{Fn: func(_ *object.Environment, args ...object.Object) object.Object {
		if err := typing.Check("str_format", args, typing.MinimumArgs(1), typing.WithTypes(object.STRING_OBJ)); err != nil {
			return newError("%s", err)
		}
		format := args[0].(*object.String).Value
		var result strings.Builder
		arg := 1
		for {
			literal, rest, found := strings.Cut(format, "%")
			result.WriteString(literal)
			if !found {
				break
			}
			if strings.HasPrefix(rest, "%") {
				result.WriteByte('%')
				format = rest[1:]
				continue
			}
			format = format[len(literal):]
			directive := stringFormatDirective.FindStringSubmatch(format)
			if directive == nil {
				return newError("str_format: invalid or unsupported format directive for value #%d", arg)
			}
			for _, size := range directive[1:3] {
				if size != "" {
					// fmt only supports bounded literal widths and precisions.
					if n, err := strconv.Atoi(size); err != nil || n > 1_000_000 {
						return newError("str_format: width or precision is too large for value #%d", arg)
					}
				}
			}
			if arg >= len(args) {
				return newError("str_format: missing value #%d for %s", arg, directive[0])
			}
			value := args[arg]
			var native any
			switch directive[3] {
			case "s", "q":
				if text, ok := value.(*object.String); ok {
					native = text.Value
				}
			case "d", "o", "x", "X", "b":
				if integer, ok := value.(*object.Integer); ok {
					native = integer.Value
				}
			case "f", "e", "E", "g", "G":
				if number, err := numericValue(value); err == nil {
					native = number
				}
			case "t":
				if boolean, ok := value.(*object.Boolean); ok {
					native = boolean.Value
				}
			case "v":
				if err := checkContainerCycles(value); err != nil {
					return newError("str_format: value #%d: %s", arg, err)
				}
				native = value.Inspect()
			}
			if native == nil {
				return newError("str_format: %s does not accept %s for value #%d", directive[0], value.Type(), arg)
			}
			fmt.Fprintf(&result, directive[0], native)
			format = format[len(directive[0]):]
			arg++
		}
		if arg < len(args) {
			return newError("str_format: expected %d values, got %d", arg-1, len(args)-1)
		}
		return &object.String{Value: result.String()}
	}}
}

// sliceBounds normalizes half-open bounds after the caller has checked argument types.
func sliceBounds(length int, args []object.Object) (start, end int) {
	bound := func(index int64) int {
		if index < 0 {
			index += int64(length)
		}
		return int(min(max(index, 0), int64(length)))
	}
	start, end = bound(args[1].(*object.Integer).Value), length
	if len(args) == 3 {
		end = max(start, bound(args[2].(*object.Integer).Value))
	}
	return start, end
}

// Each directive consumes one value; argument indexes and dynamic widths are not supported.
var stringFormatDirective = regexp.MustCompile(`^%[-+ #0]*([0-9]*)(?:\.([0-9]+))?([sqdoxXbfeEgGtv])`)
