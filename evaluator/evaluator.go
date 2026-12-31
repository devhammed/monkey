package evaluator

import (
	"fmt"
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

func newError(format string, a ...any) *object.Error {
	return &object.Error{Diagnostic: object.Diagnostic{Kind: object.RuntimeError, Message: fmt.Sprintf(format, a...)}}
}

func nativeBoolToBooleanObject(input bool) *object.Boolean {
	if input {
		return TRUE
	}

	return FALSE
}

func isRaisedError(obj object.Object) bool {
	_, ok := object.AsRaisedError(obj)
	return ok
}

func isAbrupt(obj object.Object) bool {
	_, returning := obj.(*object.ReturnValue)
	return returning || isRaisedError(obj)
}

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

func evalArrayIndexExpression(array, index object.Object) object.Object {
	arrayObject := array.(*object.Array)
	idx := index.(*object.Integer).Value
	if idx < 0 || idx >= int64(len(arrayObject.Elements)) {
		return NULL
	}

	return arrayObject.Elements[idx]
}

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

func evalStringIndexExpression(str, index object.Object) object.Object {
	stringObject := str.(*object.String)
	idx := index.(*object.Integer).Value
	if idx < 0 || idx >= int64(len(stringObject.Value)) {
		return &object.String{Value: ""}
	}

	return &object.String{Value: string(stringObject.Value[idx])}
}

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

func evalIdentifier(
	node *ast.Identifier,
	env *object.Environment,
) object.Object {
	if value, ok := lookupBinding(env, node.Value); ok {
		return value
	}
	return newError("identifier not found: %s", node.Value)
}

func lookupBinding(env *object.Environment, name string) (object.Object, bool) {
	if value, ok := env.Get(name); ok {
		return value, true
	}
	value, ok := builtins[name]
	return value, ok
}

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

func isCallable(value object.Object) bool {
	return value.Type() == object.FUNCTION_OBJ || value.Type() == object.BUILTIN_OBJ
}

func isNumeric(value object.Object) bool {
	return value.Type() == object.INTEGER_OBJ || value.Type() == object.FLOAT_OBJ
}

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

func evalBangOperatorExpression(right object.Object) object.Object {
	return nativeBoolToBooleanObject(!isTruthy(right))
}

func evalMinusPrefixOperatorExpression(right object.Object) object.Object {
	if right.Type() == object.FLOAT_OBJ {
		return &object.Float{Value: -right.(*object.Float).Value}
	}
	if right.Type() == object.INTEGER_OBJ {
		return &object.Integer{Value: -right.(*object.Integer).Value}
	}

	return newError("unknown operator: -%s", right.Type())
}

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
