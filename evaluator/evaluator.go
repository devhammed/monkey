// Package evaluator executes Monkey programs and provides their builtin values and functions.
package evaluator

import (
	"cmp"
	"fmt"
	"math"
	"monkey/ast"
	"monkey/lexer"
	"monkey/object"
	"monkey/parser"
	"monkey/token"
	"monkey/typing"
	"path/filepath"
)

// builtins is the registry of built-in functions and initial values.
var builtins = map[string]object.Object{}

// Run parses and evaluates Monkey source in env, returning a raised error if parsing or evaluation reports one.
func Run(
	code string,
	file string,
	dir string,
	isMain bool,
	env *object.Environment,
) object.Object {
	p := parser.New(lexer.NewSource(code, file))
	program := p.ParseProgram()
	if issues := p.Diagnostics(); len(issues) > 0 {
		return &object.Error{Diagnostic: issues[0], Additional: issues[1:]}
	}

	env.InitializeSource(map[string]object.Object{
		"MAIN": nativeBoolToBooleanObject(isMain),
		"FILE": &object.String{Value: file},
		"DIR":  &object.String{Value: dir},
	})

	if isMain && filepath.IsAbs(file) {
		key := moduleCacheKey(file)
		env.CacheModule(key, nil)
		result := Eval(program, env)
		cacheModuleResult(env, key, result)
		return result
	}

	return Eval(program, env)
}

// Eval evaluates a Monkey AST node in env and adds a source position to raised errors.
func Eval(node ast.Node, env *object.Environment) object.Object {
	result := evalNode(node, env)
	if evalErr, ok := object.AsRaisedError(result); ok && node != nil {
		return evalErr.At(node.Position())
	}
	return result
}

// moduleCacheKey uses the resolved path when possible so symlink aliases share
// a module cache entry. The caller supplies an absolute path.
func moduleCacheKey(abs string) string {
	if resolved, err := filepath.EvalSymlinks(abs); err == nil {
		return resolved
	}
	return abs
}

// cacheModuleResult replaces the in-progress marker with the module's
// exports or the error raised during evaluation.
func cacheModuleResult(env *object.Environment, key string, result object.Object) object.Object {
	if !isRaisedError(result) {
		result = env.Exports()
	}
	env.CacheModule(key, result)
	return result
}

// evalNode dispatches on the AST node type. Eval wraps it to add source
// locations to any raised errors without a location of their own.
func evalNode(node ast.Node, env *object.Environment) object.Object {
	switch node := node.(type) {
	// Statements
	case *ast.Program:

		return evalProgram(node, env)
	case *ast.ExpressionStatement:
		return Eval(node.Expression, env)
	case *ast.BlockStatement:
		return evalBlockStatement(node, env)

	case *ast.TryStatement:
		return evalTryStatement(node, env)
	case *ast.DeleteStatement:
		for _, target := range node.Targets {
			if result := evalDeleteTarget(target, env); isAbrupt(result) {
				return result
			}
		}
		return NULL
	case *ast.ThrowStatement:
		value := Eval(node.Value, env)
		if isAbrupt(value) {
			return value
		}
		if evalErr, ok := value.(*object.Error); ok {
			return evalErr.Raise()
		}
		return newError("throw: expected an ERROR, got %s; use error(message, [kind]) to create one", value.Type())

	// Expressions
	case *ast.StringLiteral:
		return &object.String{Value: node.Value}
	case *ast.IntegerLiteral:
		return &object.Integer{Value: node.Value}
	case *ast.FloatLiteral:
		return &object.Float{Value: node.Value}
	case *ast.Boolean:
		return nativeBoolToBooleanObject(node.Value)
	case *ast.Null:
		return NULL
	case *ast.PrefixExpression:
		right := Eval(node.Right, env)

		if isAbrupt(right) {
			return right
		}

		return evalPrefixExpression(node.Operator, right)
	case *ast.InfixExpression:
		left := Eval(node.Left, env)

		if isAbrupt(left) {
			return left
		}

		right := Eval(node.Right, env)

		if isAbrupt(right) {
			return right
		}

		return evalInfixExpression(node.Operator, left, right)
	case *ast.IfExpression:
		return evalIfExpression(node, env)
	case *ast.ReturnStatement:
		val := Eval(node.ReturnValue, env)

		if isAbrupt(val) {
			return val
		}

		return &object.ReturnValue{Value: val}
	case *ast.Identifier:
		return evalIdentifier(node, env)
	case *ast.FunctionLiteral:
		return &object.Function{Parameters: node.Parameters, Env: env, Body: node.Body}
	case *ast.CallExpression:
		function := Eval(node.Function, env)
		if isAbrupt(function) {
			return function
		}

		args := evalExpressions(node.Arguments, env)

		if len(args) == 1 && isAbrupt(args[0]) {
			return args[0]
		}

		return applyFunction(function, args, env, object.CallFrame{
			Position: node.Position(),
			Name:     callTargetName(node.Function),
		})
	case *ast.ArrayLiteral:
		elements := evalExpressions(node.Elements, env)

		if len(elements) == 1 && isAbrupt(elements[0]) {
			return elements[0]
		}

		return &object.Array{Elements: elements}
	case *ast.HashLiteral:
		return evalHashLiteral(node, env)
	case *ast.IndexExpression:
		left := Eval(node.Left, env)

		if isAbrupt(left) {
			return left
		}

		index := Eval(node.Index, env)

		if isAbrupt(index) {
			return index
		}

		return evalIndexExpression(left, index)
	case *ast.AssignmentExpression:
		value := Eval(node.Value, env)

		if isAbrupt(value) {
			return value
		}

		if ident, ok := node.Left.(*ast.Identifier); ok {
			if immutable, ok := value.(object.Immutable); ok {
				env.Set(ident.Value, immutable.Clone())
			} else {
				env.Set(ident.Value, value)
			}

			return NULL
		}

		if ie, ok := node.Left.(*ast.IndexExpression); ok {
			obj := Eval(ie.Left, env)

			if isAbrupt(obj) {
				return obj
			}

			if array, ok := obj.(*object.Array); ok {
				index := Eval(ie.Index, env)

				if isAbrupt(index) {
					return index
				}

				if idx, ok := index.(*object.Integer); ok {
					if idx.Value < 0 || idx.Value >= int64(len(array.Elements)) {
						return newError("index out of range: %d", idx.Value)
					}
					array.Elements[idx.Value] = value
				} else {
					return newError("array index must be an INTEGER, got %s", index.Type())
				}

				return NULL
			}

			if hash, ok := obj.(*object.Hash); ok {
				key := Eval(ie.Index, env)

				if isAbrupt(key) {
					return key
				}

				if hashKey, ok := key.(object.Hashable); ok {
					hashed, err := hashKey.HashKey()

					if err != nil {
						return newError("hash key error: %s", err.Error())
					}

					hash.Pairs[hashed] = object.HashPair{Key: key, Value: value}

					return NULL
				}

				return newError("unusable as hash key: %s", key.Type())
			}

			return newError("object type %s does not support item assignment", obj.Type())
		}

		return newError("left side of '=' must be a variable or an indexed item")
	}

	return nil
}

// evalDeleteTarget removes a local binding or mutates an indexed container.
// It returns null on success or propagates an error or return from the target.
func evalDeleteTarget(target ast.Expression, env *object.Environment) object.Object {
	switch target := target.(type) {
	case *ast.Identifier:
		env.Del(target.Value)
	case *ast.IndexExpression:
		container := Eval(target.Left, env)
		if isAbrupt(container) {
			return container
		}
		index := Eval(target.Index, env)
		if isAbrupt(index) {
			return index
		}
		switch container := container.(type) {
		case *object.Array:
			idx, ok := index.(*object.Integer)
			if !ok {
				return newError("del: array index must be an INTEGER, got %s", index.Type()).At(target.Index.Position())
			}
			n := len(container.Elements)
			if idx.Value < 0 || idx.Value >= int64(n) {
				return newError("del: array index out of range: %d", idx.Value).At(target.Index.Position())
			}
			copy(container.Elements[idx.Value:], container.Elements[idx.Value+1:])
			container.Elements[n-1] = nil
			container.Elements = container.Elements[:n-1]
		case *object.Hash:
			key, ok := index.(object.Hashable)
			if !ok {
				return newError("del: unusable as hash key: %s", index.Type()).At(target.Index.Position())
			}
			hash, err := key.HashKey()
			if err != nil {
				return newError("del: hash key error: %s", err).At(target.Index.Position())
			}
			delete(container.Pairs, hash)
		default:
			return newError("del: cannot delete an item from %s", container.Type()).At(target.Position())
		}
	default:
		return newError("del: expected a variable or an indexed item")
	}
	return NULL
}

// newError creates a raised runtime error with a formatted message and no
// source position. The evaluator fills in the position when it propagates.
func newError(format string, a ...any) *object.Error {
	return &object.Error{Diagnostic: object.Diagnostic{Kind: object.RuntimeError, Message: fmt.Sprintf(format, a...)}}
}

// nativeBoolToBooleanObject returns the shared Monkey value for a Go boolean.
func nativeBoolToBooleanObject(input bool) *object.Boolean {
	if input {
		return TRUE
	}

	return FALSE
}

// isRaisedError reports whether obj must propagate as an error. An unraised
// error value, such as one returned by error(...), does not propagate.
func isRaisedError(obj object.Object) bool {
	_, ok := object.AsRaisedError(obj)
	return ok
}

// isAbrupt reports whether an ordinary evaluation sequence must stop because
// a return or raised error needs to propagate.
func isAbrupt(obj object.Object) bool {
	_, returning := obj.(*object.ReturnValue)
	return returning || isRaisedError(obj)
}

// evalTryStatement runs catch on a raised error and finally on every outcome.
// An abrupt result from finally takes precedence over the earlier result.
func evalTryStatement(stmt *ast.TryStatement, env *object.Environment) object.Object {
	result := Eval(stmt.Body, env)
	if error, ok := object.AsRaisedError(result); ok && stmt.Catch != nil {
		catchEnv := env
		if stmt.CatchName != nil {
			catchEnv = object.NewCatchEnvironment(env, stmt.CatchName.Value, error)
		}
		result = Eval(stmt.Catch, catchEnv)
	}

	if stmt.Finally != nil {
		if cleanup := Eval(stmt.Finally, env); isAbrupt(cleanup) {
			return cleanup
		}
	}
	return result
}

// isTruthy treats only null and false as false in Monkey conditionals.
func isTruthy(obj object.Object) bool {
	switch value := obj.(type) {
	case *object.Null:
		return false
	case *object.Boolean:
		return value.Value
	default:
		return true
	}
}

// callTargetName extracts a diagnostic name from identifiers and dot
// selectors. It returns an empty name for calls without a named target.
func callTargetName(expr ast.Expression) string {
	switch expr := expr.(type) {
	case *ast.Identifier:
		return expr.Value
	case *ast.IndexExpression:
		if member, ok := expr.Index.(*ast.StringLiteral); ok && expr.Token.Type == token.DOT {
			if receiver := callTargetName(expr.Left); receiver != "" {
				return receiver + "." + member.Value
			}
			return member.Value
		}
	}
	return ""
}

// applyFunction gives a Monkey function a new scope enclosed by its closure.
// Builtins use the caller's scope. Raised errors get call-site information.
func applyFunction(fn object.Object, args []object.Object, env *object.Environment, frame object.CallFrame) (result object.Object) {
	if frame.Name == "" {
		frame.Name = "anonymous"
	}
	defer func() {
		if evalErr, ok := object.AsRaisedError(result); ok {
			if evalErr.Position.Line == 0 {
				result = evalErr.At(frame.Position)
			} else {
				result = evalErr.CalledFrom(frame)
			}
		}
	}()

	switch fn := fn.(type) {
	case *object.Function:
		required := 0
		for _, param := range fn.Parameters {
			if !param.Rest && param.Default == nil {
				required++
			}
		}
		if err := typing.Check(
			frame.Name,
			args,
			typing.MinimumArgs(required),
		); err != nil {
			return newError("%s", err.Error())
		}

		extendedEnv := object.NewEnclosedEnvironment(fn.Env)

		for i, param := range fn.Parameters {
			var value object.Object
			if param.Rest {
				value = &object.Array{Elements: append([]object.Object(nil), args[min(i, len(args)):]...)}
			} else if i < len(args) {
				value = args[i]
			} else {
				value = Eval(param.Default, extendedEnv)
				if returned, ok := value.(*object.ReturnValue); ok {
					return returned.Value
				}
				if isRaisedError(value) {
					return value
				}
			}
			extendedEnv.Set(param.Name.Value, value)
		}

		extendedEnv.Set("arguments", &object.Array{Elements: args})

		evaluated := Eval(fn.Body, extendedEnv)

		if returnValue, ok := evaluated.(*object.ReturnValue); ok {
			return returnValue.Value
		}

		return evaluated
	case *object.Builtin:
		return fn.Fn(env, args...)
	default:
		return newError("%s: not callable (got %s)", frame.Name, fn.Type())
	}
}

// evalIndexExpression looks up a container item or error property, checking
// which index types the receiver supports.
func evalIndexExpression(left, index object.Object) object.Object {
	switch {
	case left.Type() == object.ERROR_OBJ:
		name, ok := index.(*object.String)
		if !ok {
			return newError("error property name must be a STRING, got %s", index.Type())
		}
		if property := left.(*object.Error).Property(name.Value); property != nil {
			return property
		}
		return NULL
	case left.Type() == object.STRING_OBJ && index.Type() == object.INTEGER_OBJ:
		return evalStringIndexExpression(left, index)
	case left.Type() == object.ARRAY_OBJ && index.Type() == object.INTEGER_OBJ:
		return evalArrayIndexExpression(left, index)
	case left.Type() == object.HASH_OBJ:
		return evalHashIndexExpression(left, index)
	case left.Type() == object.STRING_OBJ || left.Type() == object.ARRAY_OBJ:
		return newError("%s index must be an INTEGER, got %s", left.Type(), index.Type())
	default:
		return newError("index operator not supported: %s", left.Type())
	}
}

// evalHashLiteral evaluates entries and spreads in source order. Later
// entries replace earlier ones with the same hash key.
func evalHashLiteral(
	node *ast.HashLiteral,
	env *object.Environment,
) object.Object {
	pairs := make(map[object.HashKey]object.HashPair)

	for _, entry := range node.Pairs {
		if entry.Key == nil {
			spread := entry.Value.(*ast.SpreadExpression)
			value := Eval(spread.Value, env)
			if isAbrupt(value) {
				return value
			}
			hash, ok := value.(*object.Hash)
			if !ok {
				return newError("hash spread: expected a HASH, got %s", value.Type()).At(spread.Position())
			}
			for key, pair := range hash.Pairs {
				pairs[key] = pair
			}
			continue
		}
		key := Eval(entry.Key, env)
		if isAbrupt(key) {
			return key
		}

		hashKey, ok := key.(object.Hashable)
		if !ok {
			return newError("unusable as hash key: %s", key.Type()).At(entry.Key.Position())
		}

		value := Eval(entry.Value, env)
		if isAbrupt(value) {
			return value
		}

		hashed, err := hashKey.HashKey()
		if err != nil {
			return newError("hash key error: %s", err.Error())
		}

		pairs[hashed] = object.HashPair{Key: key, Value: value}
	}

	return &object.Hash{Pairs: pairs}
}

// evalArrayIndexExpression returns the zero-based array element, or null
// when the integer index is out of bounds.
func evalArrayIndexExpression(array, index object.Object) object.Object {
	arrayObject := array.(*object.Array)
	idx := index.(*object.Integer).Value
	if idx < 0 || idx >= int64(len(arrayObject.Elements)) {
		return NULL
	}

	return arrayObject.Elements[idx]
}

// evalHashIndexExpression returns null for a missing key and raises an
// error when the index cannot be hashed.
func evalHashIndexExpression(hash, index object.Object) object.Object {
	hashObject := hash.(*object.Hash)
	key, ok := index.(object.Hashable)
	if !ok {
		return newError("unusable as hash key: %s", index.Type())
	}

	hashKey, err := key.HashKey()
	if err != nil {
		return newError("hash key error: %s", err.Error())
	}

	pair, ok := hashObject.Pairs[hashKey]
	if !ok {
		return NULL
	}

	return pair.Value
}

// evalStringIndexExpression converts the selected byte to a one-rune
// string. It returns an empty string for out-of-bounds indices.
func evalStringIndexExpression(str, index object.Object) object.Object {
	stringObject := str.(*object.String)
	idx := index.(*object.Integer).Value
	if idx < 0 || idx >= int64(len(stringObject.Value)) {
		return &object.String{Value: ""}
	}

	return &object.String{Value: string(stringObject.Value[idx])}
}

// sliceBounds reads the start and optional exclusive end from args[1:] after type
// validation. Negative indices count from length; bounds are clamped to
// [0, length], and a reversed range becomes empty at its start.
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

// checkContainerCycles rejects recursive arrays and hash values before
// inspection. Reusing a container along separate paths is not a cycle.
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

// evalExpressions evaluates arguments or array elements left to right and
// expands array spreads. An abrupt result is returned as the only item.
func evalExpressions(
	exps []ast.Expression,
	env *object.Environment,
) []object.Object {
	var result []object.Object

	for _, e := range exps {
		if spread, ok := e.(*ast.SpreadExpression); ok {
			value := Eval(spread.Value, env)
			if isAbrupt(value) {
				return []object.Object{value}
			}
			array, ok := value.(*object.Array)
			if !ok {
				return []object.Object{newError("spread: expected an ARRAY, got %s", value.Type()).At(spread.Position())}
			}
			result = append(result, array.Elements...)
			continue
		}
		evaluated := Eval(e, env)

		if isAbrupt(evaluated) {
			return []object.Object{evaluated}
		}

		result = append(result, evaluated)
	}

	return result
}

// evalIdentifier resolves a name or raises an undefined-identifier error.
func evalIdentifier(
	node *ast.Identifier,
	env *object.Environment,
) object.Object {
	if value, ok := lookupBinding(env, node.Value); ok {
		return value
	}
	return newError("identifier not found: %s", node.Value)
}

// lookupBinding resolves user bindings and source defaults before falling
// back to the builtin registry.
func lookupBinding(env *object.Environment, name string) (object.Object, bool) {
	if value, ok := env.Get(name); ok {
		return value, true
	}
	value, ok := builtins[name]
	return value, ok
}

// evalIfExpression evaluates only the selected branch and returns null
// when the condition is false and there is no else branch.
func evalIfExpression(ie *ast.IfExpression, env *object.Environment) object.Object {
	condition := Eval(ie.Condition, env)

	if isAbrupt(condition) {
		return condition
	}

	if isTruthy(condition) {
		return Eval(ie.Consequence, env)
	} else if ie.Alternative != nil {
		return Eval(ie.Alternative, env)
	}

	return NULL
}

// evalPrefixExpression dispatches a prefix operator on an evaluated operand.
func evalPrefixExpression(operator string, right object.Object) object.Object {
	switch operator {
	case "!":
		return evalBangOperatorExpression(right)
	case "-":
		return evalMinusPrefixOperatorExpression(right)
	default:
		return newError("unknown operator: %s%s", operator, right.Type())
	}
}

// evalInfixExpression dispatches on the operand types. For nonnumeric,
// nonstring pairs, equality uses identity, including the identity of errors.
func evalInfixExpression(
	operator string,
	left, right object.Object,
) object.Object {
	switch {
	case isNumeric(left) && isNumeric(right):
		return evalNumericInfixExpression(operator, left, right)
	case left.Type() == object.STRING_OBJ && right.Type() == object.STRING_OBJ:
		return evalStringInfixExpression(operator, left, right)
	case operator == "==" || operator == "!=":
		equal := left == right
		if leftError, ok := left.(*object.Error); ok {
			if rightError, ok := right.(*object.Error); ok {
				equal = leftError.Same(rightError)
			}
		}
		if operator == "!=" {
			equal = !equal
		}
		return nativeBoolToBooleanObject(equal)
	case left.Type() != right.Type():
		return newError("type mismatch: %s %s %s",
			left.Type(), operator, right.Type())
	default:
		return newError("unknown operator: %s %s %s",
			left.Type(), operator, right.Type())
	}
}

// isCallable reports whether the value is a Monkey function or builtin.
func isCallable(value object.Object) bool {
	return value.Type() == object.FUNCTION_OBJ || value.Type() == object.BUILTIN_OBJ
}

// isNumeric reports whether the value is a Monkey integer or float.
func isNumeric(value object.Object) bool {
	return value.Type() == object.INTEGER_OBJ || value.Type() == object.FLOAT_OBJ
}

// numericValue converts a Monkey integer or float to float64. Large
// integers can lose precision; other object types produce an error.
func numericValue(value object.Object) (float64, error) {
	switch value := value.(type) {
	case *object.Integer:
		return float64(value.Value), nil
	case *object.Float:
		return value.Value, nil
	default:
		return 0, fmt.Errorf("%s is not a number", value.Type())
	}
}

// isFiniteMathFloat reports whether v is neither NaN nor an infinity.
func isFiniteMathFloat(v float64) bool {
	return !math.IsNaN(v) && !math.IsInf(v, 0)
}

// compareMathNumbers orders finite Monkey numbers without rounding integers
// to float64. It returns -1, 0, or 1 and requires numeric operands.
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

// compareMathIntFloat compares i with a finite float f without rounding i,
// returning -1, 0, or 1 according to their order.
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

// evalNumericInfixExpression applies arithmetic or comparison to numbers.
// Integer arithmetic stays integral except when division has a remainder.
func evalNumericInfixExpression(operator string, left, right object.Object) object.Object {
	leftVal, err := numericValue(left)
	if err != nil {
		return newError("%s", err)
	}
	rightVal, err := numericValue(right)
	if err != nil {
		return newError("%s", err)
	}

	leftInteger, leftIsInteger := left.(*object.Integer)
	rightInteger, rightIsInteger := right.(*object.Integer)
	bothIntegers := leftIsInteger && rightIsInteger

	switch operator {
	case "+":
		if bothIntegers {
			return &object.Integer{Value: leftInteger.Value + rightInteger.Value}
		}
		return &object.Float{Value: leftVal + rightVal}
	case "-":
		if bothIntegers {
			return &object.Integer{Value: leftInteger.Value - rightInteger.Value}
		}
		return &object.Float{Value: leftVal - rightVal}
	case "*":
		if bothIntegers {
			return &object.Integer{Value: leftInteger.Value * rightInteger.Value}
		}
		return &object.Float{Value: leftVal * rightVal}
	case "/":
		if rightVal == 0 {
			return newError("division by zero")
		}
		if bothIntegers && leftInteger.Value%rightInteger.Value == 0 {
			return &object.Integer{Value: leftInteger.Value / rightInteger.Value}
		}
		return &object.Float{Value: leftVal / rightVal}
	case "<":
		return nativeBoolToBooleanObject(leftVal < rightVal)
	case ">":
		return nativeBoolToBooleanObject(leftVal > rightVal)
	case "==":
		return nativeBoolToBooleanObject(leftVal == rightVal)
	case "!=":
		return nativeBoolToBooleanObject(leftVal != rightVal)
	default:
		return newError("unknown operator: %s %s %s", left.Type(), operator, right.Type())
	}
}

// evalStringInfixExpression implements concatenation and the supported
// comparisons between two strings.
func evalStringInfixExpression(
	operator string,
	left, right object.Object,
) object.Object {
	leftVal := left.(*object.String).Value
	rightVal := right.(*object.String).Value

	switch operator {
	case "+":
		return &object.String{Value: leftVal + rightVal}
	case ">":
		return nativeBoolToBooleanObject(leftVal > rightVal)
	case "==":
		return nativeBoolToBooleanObject(leftVal == rightVal)
	default:
		return newError("unknown operator: %s %s %s",
			left.Type(), operator, right.Type())
	}
}

// evalBangOperatorExpression returns the logical negation of Monkey truthiness.
func evalBangOperatorExpression(right object.Object) object.Object {
	return nativeBoolToBooleanObject(!isTruthy(right))
}

// evalMinusPrefixOperatorExpression negates an integer or float while
// preserving its Monkey type, or raises an error for another type.
func evalMinusPrefixOperatorExpression(right object.Object) object.Object {
	if right.Type() == object.FLOAT_OBJ {
		return &object.Float{Value: -right.(*object.Float).Value}
	}
	if right.Type() == object.INTEGER_OBJ {
		return &object.Integer{Value: -right.(*object.Integer).Value}
	}

	return newError("unknown operator: -%s", right.Type())
}

// evalProgram runs top-level statements in order, unwrapping explicit
// returns and stopping at the first raised error.
func evalProgram(program *ast.Program, env *object.Environment) object.Object {
	var result object.Object

	for _, statement := range program.Statements {
		result = Eval(statement, env)

		if returned, ok := result.(*object.ReturnValue); ok {
			return returned.Value
		}
		if isRaisedError(result) {
			return result
		}
	}

	return result
}

// evalBlockStatement returns the last non-nil statement result, or null
// for an empty block. It propagates returns and raised errors as-is.
func evalBlockStatement(block *ast.BlockStatement, env *object.Environment) object.Object {
	var result object.Object = NULL
	for _, statement := range block.Statements {
		value := Eval(statement, env)
		if isAbrupt(value) {
			return value
		}
		if value != nil {
			result = value
		}
	}
	return result
}
