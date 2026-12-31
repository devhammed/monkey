package evaluator

import (
	"cmp"
	"math"
	"monkey/object"
	"monkey/typing"
)

var (
	// E is Euler's number, the base of the natural logarithm.
	E = &object.Float{Value: math.E}
	// PI is the ratio of a circle's circumference to its diameter.
	PI = &object.Float{Value: math.Pi}
	// PHI is the golden ratio.
	PHI = &object.Float{Value: math.Phi}
	// SQRT2 is the square root of 2.
	SQRT2 = &object.Float{Value: math.Sqrt2}
	// SQRTE is the square root of E.
	SQRTE = &object.Float{Value: math.SqrtE}
	// SQRTPI is the square root of PI.
	SQRTPI = &object.Float{Value: math.SqrtPi}
	// SQRTPHI is the square root of PHI.
	SQRTPHI = &object.Float{Value: math.SqrtPhi}
	// LN2 is the natural logarithm of 2.
	LN2 = &object.Float{Value: math.Ln2}
	// LOG2E is the base-2 logarithm of E.
	LOG2E = &object.Float{Value: math.Log2E}
	// LN10 is the natural logarithm of 10.
	LN10 = &object.Float{Value: math.Ln10}
	// LOG10E is the base-10 logarithm of E.
	LOG10E = &object.Float{Value: math.Log10E}
	// TAU is one full turn in radians (2π).
	TAU = &object.Float{Value: 2 * math.Pi}
	// DEG_TO_RAD converts degrees to radians by multiplication.
	DEG_TO_RAD = &object.Float{Value: math.Pi / 180}
	// RAD_TO_DEG converts radians to degrees by multiplication.
	RAD_TO_DEG = &object.Float{Value: 180 / math.Pi}
	// INT_MIN is the smallest signed 64-bit integer.
	INT_MIN = &object.Integer{Value: math.MinInt64}
	// INT_MAX is the largest signed 64-bit integer.
	INT_MAX = &object.Integer{Value: math.MaxInt64}
	// FLOAT_MIN is the lowest finite float64 value.
	FLOAT_MIN = &object.Float{Value: -math.MaxFloat64}
	// FLOAT_MAX is the largest finite float64 value.
	FLOAT_MAX = &object.Float{Value: math.MaxFloat64}
	// FLOAT_EPSILON is the gap between 1 and the next larger float64 value.
	FLOAT_EPSILON = &object.Float{Value: math.Nextafter(1, 2) - 1}
)

func init() {
	builtins["E"] = E

	builtins["PI"] = PI

	builtins["PHI"] = PHI

	builtins["SQRT2"] = SQRT2

	builtins["SQRTE"] = SQRTE

	builtins["SQRTPI"] = SQRTPI

	builtins["SQRTPHI"] = SQRTPHI

	builtins["LN2"] = LN2

	builtins["LOG2E"] = LOG2E

	builtins["LN10"] = LN10

	builtins["LOG10E"] = LOG10E

	builtins["TAU"] = TAU

	builtins["DEG_TO_RAD"] = DEG_TO_RAD

	builtins["RAD_TO_DEG"] = RAD_TO_DEG

	builtins["INT_MIN"] = INT_MIN

	builtins["INT_MAX"] = INT_MAX

	builtins["FLOAT_MIN"] = FLOAT_MIN

	builtins["FLOAT_MAX"] = FLOAT_MAX

	builtins["FLOAT_EPSILON"] = FLOAT_EPSILON

	builtins["math_abs"] = &object.Builtin{
		Fn: func(_ *object.Environment, args ...object.Object) object.Object {
			if err := typing.Check("math_abs", args, typing.ExactArgs(1)); err != nil {
				return newError("%s", err)
			}

			number, err := numericValue(args[0])
			if err != nil {
				return newError("math_abs: expected argument #1 to be `INTEGER` or `FLOAT`, got `%s`", args[0].Type())
			}
			if !isFiniteMathFloat(number) {
				return newError("math_abs: argument #1 must be finite")
			}
			if i, ok := args[0].(*object.Integer); ok {
				if i.Value == math.MinInt64 {
					return newError("math_abs: integer overflow")
				}
				if i.Value < 0 {
					return &object.Integer{Value: -i.Value}
				}
				return i
			}

			result := math.Abs(number)
			if !isFiniteMathFloat(result) {
				return newError("math_abs: non-finite result (domain error or overflow)")
			}
			return &object.Float{Value: result}
		},
	}

	builtins["math_floor"] = &object.Builtin{
		Fn: func(_ *object.Environment, args ...object.Object) object.Object {
			if err := typing.Check("math_floor", args, typing.ExactArgs(1)); err != nil {
				return newError("%s", err)
			}

			number, err := numericValue(args[0])
			if err != nil {
				return newError("math_floor: expected argument #1 to be `INTEGER` or `FLOAT`, got `%s`", args[0].Type())
			}
			if !isFiniteMathFloat(number) {
				return newError("math_floor: argument #1 must be finite")
			}
			if _, ok := args[0].(*object.Integer); ok {
				return args[0]
			}

			result := math.Floor(number)
			if !isFiniteMathFloat(result) {
				return newError("math_floor: non-finite result (domain error or overflow)")
			}
			return &object.Float{Value: result}
		},
	}

	builtins["math_ceil"] = &object.Builtin{
		Fn: func(_ *object.Environment, args ...object.Object) object.Object {
			if err := typing.Check("math_ceil", args, typing.ExactArgs(1)); err != nil {
				return newError("%s", err)
			}

			number, err := numericValue(args[0])
			if err != nil {
				return newError("math_ceil: expected argument #1 to be `INTEGER` or `FLOAT`, got `%s`", args[0].Type())
			}
			if !isFiniteMathFloat(number) {
				return newError("math_ceil: argument #1 must be finite")
			}
			if _, ok := args[0].(*object.Integer); ok {
				return args[0]
			}

			result := math.Ceil(number)
			if !isFiniteMathFloat(result) {
				return newError("math_ceil: non-finite result (domain error or overflow)")
			}
			return &object.Float{Value: result}
		},
	}

	builtins["math_round"] = &object.Builtin{
		Fn: func(_ *object.Environment, args ...object.Object) object.Object {
			if err := typing.Check("math_round", args, typing.ExactArgs(1)); err != nil {
				return newError("%s", err)
			}

			number, err := numericValue(args[0])
			if err != nil {
				return newError("math_round: expected argument #1 to be `INTEGER` or `FLOAT`, got `%s`", args[0].Type())
			}
			if !isFiniteMathFloat(number) {
				return newError("math_round: argument #1 must be finite")
			}
			if _, ok := args[0].(*object.Integer); ok {
				return args[0]
			}

			result := math.Round(number)
			if !isFiniteMathFloat(result) {
				return newError("math_round: non-finite result (domain error or overflow)")
			}
			return &object.Float{Value: result}
		},
	}

	builtins["math_trunc"] = &object.Builtin{
		Fn: func(_ *object.Environment, args ...object.Object) object.Object {
			if err := typing.Check("math_trunc", args, typing.ExactArgs(1)); err != nil {
				return newError("%s", err)
			}

			number, err := numericValue(args[0])
			if err != nil {
				return newError("math_trunc: expected argument #1 to be `INTEGER` or `FLOAT`, got `%s`", args[0].Type())
			}
			if !isFiniteMathFloat(number) {
				return newError("math_trunc: argument #1 must be finite")
			}
			if _, ok := args[0].(*object.Integer); ok {
				return args[0]
			}

			result := math.Trunc(number)
			if !isFiniteMathFloat(result) {
				return newError("math_trunc: non-finite result (domain error or overflow)")
			}
			return &object.Float{Value: result}
		},
	}

	builtins["math_sqrt"] = &object.Builtin{
		Fn: func(_ *object.Environment, args ...object.Object) object.Object {
			if err := typing.Check("math_sqrt", args, typing.ExactArgs(1)); err != nil {
				return newError("%s", err)
			}

			number, err := numericValue(args[0])
			if err != nil {
				return newError("math_sqrt: expected argument #1 to be `INTEGER` or `FLOAT`, got `%s`", args[0].Type())
			}
			if !isFiniteMathFloat(number) {
				return newError("math_sqrt: argument #1 must be finite")
			}

			result := math.Sqrt(number)
			if !isFiniteMathFloat(result) {
				return newError("math_sqrt: non-finite result (domain error or overflow)")
			}
			return &object.Float{Value: result}
		},
	}

	builtins["math_cbrt"] = &object.Builtin{
		Fn: func(_ *object.Environment, args ...object.Object) object.Object {
			if err := typing.Check("math_cbrt", args, typing.ExactArgs(1)); err != nil {
				return newError("%s", err)
			}

			number, err := numericValue(args[0])
			if err != nil {
				return newError("math_cbrt: expected argument #1 to be `INTEGER` or `FLOAT`, got `%s`", args[0].Type())
			}
			if !isFiniteMathFloat(number) {
				return newError("math_cbrt: argument #1 must be finite")
			}

			result := math.Cbrt(number)
			if !isFiniteMathFloat(result) {
				return newError("math_cbrt: non-finite result (domain error or overflow)")
			}
			return &object.Float{Value: result}
		},
	}

	builtins["math_pow"] = &object.Builtin{
		Fn: func(_ *object.Environment, args ...object.Object) object.Object {
			if err := typing.Check("math_pow", args, typing.ExactArgs(2)); err != nil {
				return newError("%s", err)
			}

			var numbers [2]float64
			for i, arg := range args {
				number, err := numericValue(arg)
				if err != nil {
					return newError("math_pow: expected argument #%d to be `INTEGER` or `FLOAT`, got `%s`", i+1, arg.Type())
				}
				if !isFiniteMathFloat(number) {
					return newError("math_pow: argument #%d must be finite", i+1)
				}
				numbers[i] = number
			}

			result := math.Pow(numbers[0], numbers[1])
			if !isFiniteMathFloat(result) {
				return newError("math_pow: non-finite result (domain error or overflow)")
			}
			return &object.Float{Value: result}
		},
	}

	builtins["math_exp"] = &object.Builtin{
		Fn: func(_ *object.Environment, args ...object.Object) object.Object {
			if err := typing.Check("math_exp", args, typing.ExactArgs(1)); err != nil {
				return newError("%s", err)
			}

			number, err := numericValue(args[0])
			if err != nil {
				return newError("math_exp: expected argument #1 to be `INTEGER` or `FLOAT`, got `%s`", args[0].Type())
			}
			if !isFiniteMathFloat(number) {
				return newError("math_exp: argument #1 must be finite")
			}

			result := math.Exp(number)
			if !isFiniteMathFloat(result) {
				return newError("math_exp: non-finite result (domain error or overflow)")
			}
			return &object.Float{Value: result}
		},
	}

	builtins["math_log"] = &object.Builtin{
		Fn: func(_ *object.Environment, args ...object.Object) object.Object {
			if err := typing.Check("math_log", args, typing.ExactArgs(1)); err != nil {
				return newError("%s", err)
			}

			number, err := numericValue(args[0])
			if err != nil {
				return newError("math_log: expected argument #1 to be `INTEGER` or `FLOAT`, got `%s`", args[0].Type())
			}
			if !isFiniteMathFloat(number) {
				return newError("math_log: argument #1 must be finite")
			}

			result := math.Log(number)
			if !isFiniteMathFloat(result) {
				return newError("math_log: non-finite result (domain error or overflow)")
			}
			return &object.Float{Value: result}
		},
	}

	builtins["math_log2"] = &object.Builtin{
		Fn: func(_ *object.Environment, args ...object.Object) object.Object {
			if err := typing.Check("math_log2", args, typing.ExactArgs(1)); err != nil {
				return newError("%s", err)
			}

			number, err := numericValue(args[0])
			if err != nil {
				return newError("math_log2: expected argument #1 to be `INTEGER` or `FLOAT`, got `%s`", args[0].Type())
			}
			if !isFiniteMathFloat(number) {
				return newError("math_log2: argument #1 must be finite")
			}

			result := math.Log2(number)
			if !isFiniteMathFloat(result) {
				return newError("math_log2: non-finite result (domain error or overflow)")
			}
			return &object.Float{Value: result}
		},
	}

	builtins["math_log10"] = &object.Builtin{
		Fn: func(_ *object.Environment, args ...object.Object) object.Object {
			if err := typing.Check("math_log10", args, typing.ExactArgs(1)); err != nil {
				return newError("%s", err)
			}

			number, err := numericValue(args[0])
			if err != nil {
				return newError("math_log10: expected argument #1 to be `INTEGER` or `FLOAT`, got `%s`", args[0].Type())
			}
			if !isFiniteMathFloat(number) {
				return newError("math_log10: argument #1 must be finite")
			}

			result := math.Log10(number)
			if !isFiniteMathFloat(result) {
				return newError("math_log10: non-finite result (domain error or overflow)")
			}
			return &object.Float{Value: result}
		},
	}

	builtins["math_sin"] = &object.Builtin{
		Fn: func(_ *object.Environment, args ...object.Object) object.Object {
			if err := typing.Check("math_sin", args, typing.ExactArgs(1)); err != nil {
				return newError("%s", err)
			}

			number, err := numericValue(args[0])
			if err != nil {
				return newError("math_sin: expected argument #1 to be `INTEGER` or `FLOAT`, got `%s`", args[0].Type())
			}
			if !isFiniteMathFloat(number) {
				return newError("math_sin: argument #1 must be finite")
			}

			result := math.Sin(number)
			if !isFiniteMathFloat(result) {
				return newError("math_sin: non-finite result (domain error or overflow)")
			}
			return &object.Float{Value: result}
		},
	}

	builtins["math_cos"] = &object.Builtin{
		Fn: func(_ *object.Environment, args ...object.Object) object.Object {
			if err := typing.Check("math_cos", args, typing.ExactArgs(1)); err != nil {
				return newError("%s", err)
			}

			number, err := numericValue(args[0])
			if err != nil {
				return newError("math_cos: expected argument #1 to be `INTEGER` or `FLOAT`, got `%s`", args[0].Type())
			}
			if !isFiniteMathFloat(number) {
				return newError("math_cos: argument #1 must be finite")
			}

			result := math.Cos(number)
			if !isFiniteMathFloat(result) {
				return newError("math_cos: non-finite result (domain error or overflow)")
			}
			return &object.Float{Value: result}
		},
	}

	builtins["math_tan"] = &object.Builtin{
		Fn: func(_ *object.Environment, args ...object.Object) object.Object {
			if err := typing.Check("math_tan", args, typing.ExactArgs(1)); err != nil {
				return newError("%s", err)
			}

			number, err := numericValue(args[0])
			if err != nil {
				return newError("math_tan: expected argument #1 to be `INTEGER` or `FLOAT`, got `%s`", args[0].Type())
			}
			if !isFiniteMathFloat(number) {
				return newError("math_tan: argument #1 must be finite")
			}

			result := math.Tan(number)
			if !isFiniteMathFloat(result) {
				return newError("math_tan: non-finite result (domain error or overflow)")
			}
			return &object.Float{Value: result}
		},
	}

	builtins["math_asin"] = &object.Builtin{
		Fn: func(_ *object.Environment, args ...object.Object) object.Object {
			if err := typing.Check("math_asin", args, typing.ExactArgs(1)); err != nil {
				return newError("%s", err)
			}

			number, err := numericValue(args[0])
			if err != nil {
				return newError("math_asin: expected argument #1 to be `INTEGER` or `FLOAT`, got `%s`", args[0].Type())
			}
			if !isFiniteMathFloat(number) {
				return newError("math_asin: argument #1 must be finite")
			}

			result := math.Asin(number)
			if !isFiniteMathFloat(result) {
				return newError("math_asin: non-finite result (domain error or overflow)")
			}
			return &object.Float{Value: result}
		},
	}

	builtins["math_acos"] = &object.Builtin{
		Fn: func(_ *object.Environment, args ...object.Object) object.Object {
			if err := typing.Check("math_acos", args, typing.ExactArgs(1)); err != nil {
				return newError("%s", err)
			}

			number, err := numericValue(args[0])
			if err != nil {
				return newError("math_acos: expected argument #1 to be `INTEGER` or `FLOAT`, got `%s`", args[0].Type())
			}
			if !isFiniteMathFloat(number) {
				return newError("math_acos: argument #1 must be finite")
			}

			result := math.Acos(number)
			if !isFiniteMathFloat(result) {
				return newError("math_acos: non-finite result (domain error or overflow)")
			}
			return &object.Float{Value: result}
		},
	}

	builtins["math_atan"] = &object.Builtin{
		Fn: func(_ *object.Environment, args ...object.Object) object.Object {
			if err := typing.Check("math_atan", args, typing.ExactArgs(1)); err != nil {
				return newError("%s", err)
			}

			number, err := numericValue(args[0])
			if err != nil {
				return newError("math_atan: expected argument #1 to be `INTEGER` or `FLOAT`, got `%s`", args[0].Type())
			}
			if !isFiniteMathFloat(number) {
				return newError("math_atan: argument #1 must be finite")
			}

			result := math.Atan(number)
			if !isFiniteMathFloat(result) {
				return newError("math_atan: non-finite result (domain error or overflow)")
			}
			return &object.Float{Value: result}
		},
	}

	builtins["math_atan2"] = &object.Builtin{
		Fn: func(_ *object.Environment, args ...object.Object) object.Object {
			if err := typing.Check("math_atan2", args, typing.ExactArgs(2)); err != nil {
				return newError("%s", err)
			}

			var numbers [2]float64
			for i, arg := range args {
				number, err := numericValue(arg)
				if err != nil {
					return newError("math_atan2: expected argument #%d to be `INTEGER` or `FLOAT`, got `%s`", i+1, arg.Type())
				}
				if !isFiniteMathFloat(number) {
					return newError("math_atan2: argument #%d must be finite", i+1)
				}
				numbers[i] = number
			}

			result := math.Atan2(numbers[0], numbers[1])
			if !isFiniteMathFloat(result) {
				return newError("math_atan2: non-finite result (domain error or overflow)")
			}
			return &object.Float{Value: result}
		},
	}

	builtins["math_hypot"] = &object.Builtin{
		Fn: func(_ *object.Environment, args ...object.Object) object.Object {
			if err := typing.Check("math_hypot", args, typing.ExactArgs(2)); err != nil {
				return newError("%s", err)
			}

			var numbers [2]float64
			for i, arg := range args {
				number, err := numericValue(arg)
				if err != nil {
					return newError("math_hypot: expected argument #%d to be `INTEGER` or `FLOAT`, got `%s`", i+1, arg.Type())
				}
				if !isFiniteMathFloat(number) {
					return newError("math_hypot: argument #%d must be finite", i+1)
				}
				numbers[i] = number
			}

			result := math.Hypot(numbers[0], numbers[1])
			if !isFiniteMathFloat(result) {
				return newError("math_hypot: non-finite result (domain error or overflow)")
			}
			return &object.Float{Value: result}
		},
	}

	builtins["math_mod"] = &object.Builtin{
		Fn: func(_ *object.Environment, args ...object.Object) object.Object {
			if err := typing.Check("math_mod", args, typing.ExactArgs(2)); err != nil {
				return newError("%s", err)
			}

			var numbers [2]float64
			for i, arg := range args {
				number, err := numericValue(arg)
				if err != nil {
					return newError("math_mod: expected argument #%d to be `INTEGER` or `FLOAT`, got `%s`", i+1, arg.Type())
				}
				if !isFiniteMathFloat(number) {
					return newError("math_mod: argument #%d must be finite", i+1)
				}
				numbers[i] = number
			}

			result := math.Mod(numbers[0], numbers[1])
			if !isFiniteMathFloat(result) {
				return newError("math_mod: non-finite result (domain error or overflow)")
			}
			return &object.Float{Value: result}
		},
	}

	builtins["math_min"] = &object.Builtin{
		Fn: func(_ *object.Environment, args ...object.Object) object.Object {
			if err := typing.Check("math_min", args, typing.MinimumArgs(1)); err != nil {
				return newError("%s", err)
			}

			for i, arg := range args {
				number, err := numericValue(arg)
				if err != nil {
					return newError("math_min: expected argument #%d to be `INTEGER` or `FLOAT`, got `%s`", i+1, arg.Type())
				}
				if !isFiniteMathFloat(number) {
					return newError("math_min: argument #%d must be finite", i+1)
				}
			}

			best := args[0]
			for _, arg := range args[1:] {
				if compareMathNumbers(arg, best) < 0 {
					best = arg
				}
			}
			return best
		},
	}

	builtins["math_max"] = &object.Builtin{
		Fn: func(_ *object.Environment, args ...object.Object) object.Object {
			if err := typing.Check("math_max", args, typing.MinimumArgs(1)); err != nil {
				return newError("%s", err)
			}

			for i, arg := range args {
				number, err := numericValue(arg)
				if err != nil {
					return newError("math_max: expected argument #%d to be `INTEGER` or `FLOAT`, got `%s`", i+1, arg.Type())
				}
				if !isFiniteMathFloat(number) {
					return newError("math_max: argument #%d must be finite", i+1)
				}
			}

			best := args[0]
			for _, arg := range args[1:] {
				if compareMathNumbers(arg, best) > 0 {
					best = arg
				}
			}
			return best
		},
	}

	builtins["math_clamp"] = &object.Builtin{
		Fn: func(_ *object.Environment, args ...object.Object) object.Object {
			if err := typing.Check("math_clamp", args, typing.ExactArgs(3)); err != nil {
				return newError("%s", err)
			}

			for i, arg := range args {
				number, err := numericValue(arg)
				if err != nil {
					return newError("math_clamp: expected argument #%d to be `INTEGER` or `FLOAT`, got `%s`", i+1, arg.Type())
				}
				if !isFiniteMathFloat(number) {
					return newError("math_clamp: argument #%d must be finite", i+1)
				}
			}

			value, low, high := args[0], args[1], args[2]
			if compareMathNumbers(low, high) > 0 {
				return newError("math_clamp: lower bound must not exceed upper bound")
			}
			if compareMathNumbers(value, low) < 0 {
				return low
			}
			if compareMathNumbers(value, high) > 0 {
				return high
			}
			return value
		},
	}
}

func isFiniteMathFloat(v float64) bool {
	return !math.IsNaN(v) && !math.IsInf(v, 0)
}

func compareMathNumbers(a, b object.Object) int {
	if ai, ok := a.(*object.Integer); ok {
		if bi, ok := b.(*object.Integer); ok {
			return cmp.Compare(ai.Value, bi.Value)
		}
		return compareMathIntFloat(ai.Value, b.(*object.Float).Value)
	}
	if bi, ok := b.(*object.Integer); ok {
		return -compareMathIntFloat(bi.Value, a.(*object.Float).Value)
	}
	return cmp.Compare(a.(*object.Float).Value, b.(*object.Float).Value)
}

func compareMathIntFloat(i int64, f float64) int {
	// Compare with the truncated float first, without rounding the integer.
	if f < -0x1p63 {
		return 1
	}
	if f >= 0x1p63 {
		return -1
	}
	truncated := int64(f)
	if order := cmp.Compare(i, truncated); order != 0 {
		return order
	}
	return cmp.Compare(float64(truncated), f)
}
