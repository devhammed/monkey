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

	registerMath("math_abs", typing.ExactArgs(1), mathAbs)

	registerMathUnary("math_floor", math.Floor, true)

	registerMathUnary("math_ceil", math.Ceil, true)

	registerMathUnary("math_round", math.Round, true)

	registerMathUnary("math_trunc", math.Trunc, true)

	registerMathUnary("math_sqrt", math.Sqrt, false)

	registerMathUnary("math_cbrt", math.Cbrt, false)

	registerMathBinary("math_pow", math.Pow)

	registerMathUnary("math_exp", math.Exp, false)

	registerMathUnary("math_log", math.Log, false)

	registerMathUnary("math_log2", math.Log2, false)

	registerMathUnary("math_log10", math.Log10, false)

	registerMathUnary("math_sin", math.Sin, false)

	registerMathUnary("math_cos", math.Cos, false)

	registerMathUnary("math_tan", math.Tan, false)

	registerMathUnary("math_asin", math.Asin, false)

	registerMathUnary("math_acos", math.Acos, false)

	registerMathUnary("math_atan", math.Atan, false)

	registerMathBinary("math_atan2", math.Atan2)

	registerMathBinary("math_hypot", math.Hypot)

	registerMathBinary("math_mod", math.Mod)

	registerMathExtremum("math_min", -1)

	registerMathExtremum("math_max", 1)

	registerMath("math_clamp", typing.ExactArgs(3), mathClamp)
}

func registerMath(name string, count typing.CheckFunc, fn func([]object.Object) object.Object) {
	builtins[name] = &object.Builtin{
		Fn: func(_ *object.Environment, args ...object.Object) object.Object {
			if err := count(name, args); err != nil {
				return newError("%s", err)
			}
			for i, arg := range args {
				switch v := arg.(type) {
				case *object.Integer:
				case *object.Float:
					if !isFiniteMathFloat(v.Value) {
						return newError("%s: argument #%d must be finite", name, i+1)
					}
				default:
					return newError("%s: expected argument #%d to be `INTEGER` or `FLOAT`, got `%s`", name, i+1, arg.Type())
				}
			}

			result := fn(args)
			if v, ok := result.(*object.Float); ok && !isFiniteMathFloat(v.Value) {
				return newError("%s: non-finite result (domain error or overflow)", name)
			}
			return result
		},
	}
}

func isFiniteMathFloat(v float64) bool {
	return !math.IsNaN(v) && !math.IsInf(v, 0)
}

func mathFloat(arg object.Object) float64 {
	if i, ok := arg.(*object.Integer); ok {
		return float64(i.Value)
	}
	return arg.(*object.Float).Value
}

func registerMathUnary(name string, fn func(float64) float64, preserveInt bool) {
	registerMath(name, typing.ExactArgs(1), func(args []object.Object) object.Object {
		if _, ok := args[0].(*object.Integer); ok && preserveInt {
			return args[0]
		}
		return &object.Float{Value: fn(mathFloat(args[0]))}
	})
}

func registerMathBinary(name string, fn func(float64, float64) float64) {
	registerMath(name, typing.ExactArgs(2), func(args []object.Object) object.Object {
		return &object.Float{Value: fn(mathFloat(args[0]), mathFloat(args[1]))}
	})
}

func mathAbs(args []object.Object) object.Object {
	if i, ok := args[0].(*object.Integer); ok {
		if i.Value == math.MinInt64 {
			return newError("math_abs: integer overflow")
		}
		if i.Value < 0 {
			return &object.Integer{Value: -i.Value}
		}
		return i
	}
	return &object.Float{Value: math.Abs(mathFloat(args[0]))}
}

func registerMathExtremum(name string, order int) {
	registerMath(name, typing.MinimumArgs(1), func(args []object.Object) object.Object {
		best := args[0]
		for _, arg := range args[1:] {
			if compareMathNumbers(arg, best) == order {
				best = arg
			}
		}
		return best
	})
}

func mathClamp(args []object.Object) object.Object {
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
}

func compareMathNumbers(a, b object.Object) int {
	if ai, ok := a.(*object.Integer); ok {
		if bi, ok := b.(*object.Integer); ok {
			return cmp.Compare(ai.Value, bi.Value)
		}
		return compareMathIntFloat(ai.Value, mathFloat(b))
	}
	if bi, ok := b.(*object.Integer); ok {
		return -compareMathIntFloat(bi.Value, mathFloat(a))
	}
	return cmp.Compare(mathFloat(a), mathFloat(b))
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
