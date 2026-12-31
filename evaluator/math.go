package evaluator

import (
	"math"
	"monkey/object"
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
)

func init() {
	superGlobals["E"] = E

	superGlobals["PI"] = PI

	superGlobals["PHI"] = PHI

	superGlobals["SQRT2"] = SQRT2

	superGlobals["SQRT2"] = SQRT2

	superGlobals["SQRTE"] = SQRTE

	superGlobals["SQRTPI"] = SQRTPI

	superGlobals["SQRTPHI"] = SQRTPHI

	superGlobals["LN2"] = LN2

	superGlobals["LOG2E"] = LOG2E

	superGlobals["LN10"] = LN10

	superGlobals["LOG10E"] = LOG10E
}
