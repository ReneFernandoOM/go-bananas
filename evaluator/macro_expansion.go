package evaluator

import (
	"github.com/ReneFernandoOM/go-bananas/ast"
	"github.com/ReneFernandoOM/go-bananas/object"
)

func DefineMacros(program *ast.Program, env *object.Environment) {

	definitions := []int{}

	for idx, statement := range program.Statements {
		if isMacroDefinition(statement) {
			addMacro(statement, env)
			definitions = append(definitions, idx)
		}
	}

	for i := len(definitions) - 1; i >= 0; i = i - 1 {
		idx := definitions[i]
		program.Statements = append(
			program.Statements[:idx],
			program.Statements[idx+1:]...,
		)
	}
}

func ExpandMacros(program *ast.Program, env *object.Environment) ast.Node {
	return ast.Modify(program, func(node ast.Node) ast.Node {
		callExpr, ok := node.(*ast.CallExpression)
		if !ok {
			return node
		}

		macro, ok := isMacroCall(callExpr, env)
		if !ok {
			return node
		}

		args := quoteArgs(callExpr)
		evalEnv := extendMacroEnv(macro, args)

		evaluated := Eval(macro.Body, evalEnv)

		quote, ok := evaluated.(*object.Quote)
		if !ok {
			panic("we only support returning AST-nodes from macros")
		}

		return quote.Node
	})
}

func isMacroCall(callExpr *ast.CallExpression, env *object.Environment) (*object.Macro, bool) {
	ident, ok := callExpr.Function.(*ast.Identifier)
	if !ok {
		return nil, false
	}

	val, ok := env.Get(ident.Value)
	if !ok {
		return nil, false
	}

	macro, ok := val.(*object.Macro)
	if !ok {
		return nil, false
	}

	return macro, true
}

func quoteArgs(callExpr *ast.CallExpression) []*object.Quote {
	quotedArgs := []*object.Quote{}

	for _, arg := range callExpr.Arguments {
		quotedArgs = append(quotedArgs, &object.Quote{Node: arg})
	}

	return quotedArgs
}

func extendMacroEnv(macro *object.Macro, args []*object.Quote) *object.Environment {
	extended := object.NewOuterEnvironment(macro.Env)

	for idx, param := range macro.Parameters {
		extended.Set(param.Value, args[idx])
	}

	return extended
}

func isMacroDefinition(stmt ast.Statement) bool {
	letStmt, ok := stmt.(*ast.LetStatement)
	if !ok {
		return false
	}

	_, ok = letStmt.Value.(*ast.MacroLiteral)

	return ok
}

func addMacro(stmt ast.Statement, env *object.Environment) {
	letStmt := stmt.(*ast.LetStatement)
	macro := letStmt.Value.(*ast.MacroLiteral)

	macroObj := &object.Macro{
		Parameters: macro.Parameters,
		Body:       macro.Body,
		Env:        env,
	}
	env.Set(letStmt.Name.Value, macroObj)
}
