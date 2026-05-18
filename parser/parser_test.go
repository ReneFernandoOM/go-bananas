package parser

import (
	"fmt"
	"testing"

	"github.com/ReneFernandoOM/go-bananas/ast"
	"github.com/ReneFernandoOM/go-bananas/lexer"
)

func TestLetStatements(t *testing.T) {
	tests := []struct {
		input              string
		expectedIdentifier string
		expectedValue      any
	}{
		{"let x = 5;", "x", 5},
		{"let y = true;", "y", true},
		{"let foobar = y;", "foobar", "y"},
	}

	for _, test := range tests {
		l := lexer.NewLexer(test.input)
		parser := New(l)

		program := parser.ParseProgram()
		checkParserErrors(t, parser)
		if program == nil {
			t.Fatalf("parseProgram() returned nil")
		}

		if len(program.Statements) != 1 {
			t.Fatalf("got different than 3 statements: %d", len(program.Statements))
		}

		stmt := program.Statements[0]

		if !testLetStatement(t, stmt, test.expectedIdentifier) {
			return
		}

		value := stmt.(*ast.LetStatement).Value
		if !testLiteralExpression(t, value, test.expectedValue) {
			return
		}
	}
}

func testLetStatement(t *testing.T, stmt ast.Statement, name string) bool {
	if stmt.TokenLiteral() != "let" {
		t.Errorf("token literal not l. got %s", stmt.TokenLiteral())
		return false
	}

	letStmt, ok := stmt.(*ast.LetStatement)
	if !ok {
		t.Errorf("stmt is not ast.LetStatement. got %T", letStmt)
		return false
	}

	if letStmt.Name.Value != name {
		t.Errorf("letStmt.name.value not %s. got %s", name, letStmt.Name.Value)
		return false
	}

	if letStmt.Name.TokenLiteral() != name {
		t.Errorf("letStmt.name.tokenliteral not %s. got %s", name, letStmt.Name.TokenLiteral())
		return false
	}

	return true
}

func TestReturnStatement(t *testing.T) {
	tests := []struct {
		input         string
		expectedValue any
	}{
		{"return 5;", 5},
		{"return true;", true},
		{"return x;", "x"},
	}

	for _, tt := range tests {
		l := lexer.NewLexer(tt.input)
		parser := New(l)

		program := parser.ParseProgram()
		checkParserErrors(t, parser)

		if len(program.Statements) != 1 {
			t.Fatalf("progam.statements doe not contain 1 statements: %d", len(program.Statements))
		}

		retStmt, ok := program.Statements[0].(*ast.ReturnStatement)
		if !ok {
			t.Fatalf("Statement not *ast.ReturnStatement, got %T", retStmt)
		}

		if retStmt.TokenLiteral() != "return" {
			t.Errorf("returnStatement.TokenLiteral() expected `return` got %s", retStmt.TokenLiteral())
		}

		if !testLiteralExpression(t, retStmt.ReturnValue, tt.expectedValue) {
			return
		}
	}
}

func TestIdentifierExpression(t *testing.T) {
	input := "foobar;"

	l := lexer.NewLexer(input)
	p := New(l)
	program := p.ParseProgram()

	checkParserErrors(t, p)

	if len(program.Statements) != 1 {
		t.Fatalf("program has not enough statements. got %d", len(program.Statements))
	}

	stmt, ok := program.Statements[0].(*ast.ExpressionStatement)
	if !ok {
		t.Fatalf("program.Statements[0] is not ast.ExpressionStatement, got %T", program.Statements[0])
	}
	if stmt.TokenLiteral() != "foobar" {
		t.Fatalf("stmt.tokenLiteral() not foobar. got %s", stmt.TokenLiteral())
	}

	testIdentifier(t, stmt.Expression, "foobar")
}

func TestBooleanExpression(t *testing.T) {
	input := "true;"

	l := lexer.NewLexer(input)
	p := New(l)
	program := p.ParseProgram()
	checkParserErrors(t, p)

	if len(program.Statements) != 1 {
		t.Fatalf("program has more than one statement. got %d", len(program.Statements))
	}

	stmt, ok := program.Statements[0].(*ast.ExpressionStatement)
	if !ok {
		t.Fatalf("program.Statements[0] not of type ast.ExpressionStatement, got=%T instead", program.Statements[0])
	}

	testBooleanLiteral(t, stmt.Expression, true)
}

func TestIntegerLiteralExpression(t *testing.T) {
	input := "5;"

	l := lexer.NewLexer(input)
	p := New(l)
	program := p.ParseProgram()
	checkParserErrors(t, p)

	if len(program.Statements) != 1 {
		t.Fatalf("program has not enough statements. got %d", len(program.Statements))
	}

	stmt, ok := program.Statements[0].(*ast.ExpressionStatement)
	if !ok {
		t.Fatalf("program.Statements[0] is not ast.ExpressionStatement, got %T", program.Statements[0])
	}

	testIntegerLiteral(t, stmt.Expression, 5)
}

func TestStringLiteralExpression(t *testing.T) {
	input := `"hello world"`

	l := lexer.NewLexer(input)
	p := New(l)
	program := p.ParseProgram()
	checkParserErrors(t, p)

	if len(program.Statements) != 1 {
		t.Fatalf("program has not enough statements. got %d", len(program.Statements))
	}

	stmt, ok := program.Statements[0].(*ast.ExpressionStatement)
	if !ok {
		t.Fatalf("program.Statements[0] is not ast.ExpressionStatement, got %T", program.Statements[0])
	}

	testStringLiteral(t, stmt.Expression, "hello world")
}

func TestParsingPrefixExpressions(t *testing.T) {
	prefixTests := []struct {
		input    string
		operator string
		value    any
	}{
		{"!5", "!", 5},
		{"-15", "-", 15},
		{"!true", "!", true},
		{"!false", "!", false},
	}

	for _, tt := range prefixTests {
		l := lexer.NewLexer(tt.input)
		p := New(l)
		program := p.ParseProgram()
		checkParserErrors(t, p)

		if len(program.Statements) != 1 {
			t.Fatalf("program.Statements does not contain %d statements. got=%d\n",
				1, len(program.Statements))
		}

		stmt, ok := program.Statements[0].(*ast.ExpressionStatement)
		if !ok {
			t.Fatalf("program.Statements[0] is not ast.ExpressionStatement. got =%T", program.Statements[0])
		}

		testPrefixExpression(t, stmt.Expression, tt.value, tt.operator)
	}
}

func TestParsingInfixExpressions(t *testing.T) {
	infixTests := []struct {
		input      string
		leftValue  any
		operator   string
		rightValue any
	}{
		{"5 + 5", 5, "+", 5},
		{"5 - 5", 5, "-", 5},
		{"5 * 5", 5, "*", 5},
		{"5 / 5", 5, "/", 5},
		{"5 > 5", 5, ">", 5},
		{"5 < 5", 5, "<", 5},
		{"5 == 5", 5, "==", 5},
		{"5 != 5", 5, "!=", 5},
		{"true == true", true, "==", true},
		{"true != false", true, "!=", false},
		{"false == false", false, "==", false},
	}

	for _, tt := range infixTests {
		l := lexer.NewLexer(tt.input)
		p := New(l)
		program := p.ParseProgram()
		checkParserErrors(t, p)

		if len(program.Statements) != 1 {
			t.Fatalf("program.Statements doesnot contain %d statements. Got=%d", 1, len(program.Statements))
		}

		stmt, ok := program.Statements[0].(*ast.ExpressionStatement)
		if !ok {
			t.Fatalf("program.Statements[0] isn't ast.ExpressionStatement. Got=%T", program.Statements[0])
		}

		testInfixExpression(t, stmt.Expression, tt.leftValue, tt.operator, tt.rightValue)
	}
}

func TestOperatorPrecedenceParsing(t *testing.T) {
	tests := []struct {
		input    string
		expected string
	}{
		{"true", "true"},
		{"false", "false"},
		{"3 > 5 == false", "((3 > 5) == false)"},
		{"3 < 5 == true", "((3 < 5) == true)"},
		{"-a * b", "((-a) * b)"},
		{"!-a", "(!(-a))"},
		{"a + b * c * d", "(a + ((b * c) * d))"},
		{"a + b + c", "((a + b) + c)"},
		{"a + b - c", "((a + b) - c)"},
		{"a * b * c", "((a * b) * c)"},
		{"a * b / c", "((a * b) / c)"},
		{"a + b / c", "(a + (b / c))"},
		{"a + b * c + d / e - f", "(((a + (b * c)) + (d / e)) - f)"},
		{"3 + 4; -5 * 5", "(3 + 4)((-5) * 5)"},
		{"5 > 4 == 3 < 4", "((5 > 4) == (3 < 4))"},
		{"5 < 4 != 3 > 4", "((5 < 4) != (3 > 4))"},
		{"3 + 4 * 5 == 3 * 1 + 4 * 5", "((3 + (4 * 5)) == ((3 * 1) + (4 * 5)))"},
		{"1 + 2 * 3 + 4 * 5 + 6", "(((1 + (2 * 3)) + (4 * 5)) + 6)"},
		{"(5 + 5) * 2", "((5 + 5) * 2)"},
		{"-(5 + 5)", "(-(5 + 5))"},
		{"!(true == true)", "(!(true == true))"},
		{"a + add(b * c) + d", "((a + add((b * c))) + d)"},
		{"add(a, b, 1, 2 * 3, 4 + 5, add(6, 7 * 8))", "add(a, b, 1, (2 * 3), (4 + 5), add(6, (7 * 8)))"},
		{"add(a + b + c * d / f + g)", "add((((a + b) + ((c * d) / f)) + g))"},
		{"a * [1, 2, 3, 4][b * c] * d", "((a * ([1, 2, 3, 4][(b * c)])) * d)"},
		{"add(a * b[2], b[1], 2 * [1, 2][1])", "add((a * (b[2])), (b[1]), (2 * ([1, 2][1])))"},
	}

	for _, test := range tests {
		l := lexer.NewLexer(test.input)
		p := New(l)
		program := p.ParseProgram()
		checkParserErrors(t, p)

		actual := program.String()
		if test.expected != actual {
			t.Errorf("expected=%q, got=%q", test.expected, actual)
		}
	}

}

func TestParsingIndexExpressions(t *testing.T) {
	input := "myArray[1 + 1]"

	l := lexer.NewLexer(input)
	p := New(l)
	program := p.ParseProgram()
	checkParserErrors(t, p)

	if len(program.Statements) != 1 {
		t.Fatalf("program.Statements should only be 1, got=%d", len(program.Statements))
	}

	stmt, ok := program.Statements[0].(*ast.ExpressionStatement)
	if !ok {
		t.Fatalf("program.Statements[0] is not ast.ExpressionStatement, got=%T", program.Statements[0])
	}

	ieExpr, ok := stmt.Expression.(*ast.IndexExpresion)
	if !ok {
		t.Fatalf("stmt is not *ast.IndexExpression, got=%T", stmt.Expression)
	}

	if !testLiteralExpression(t, ieExpr.Left, "myArray") {
		return
	}
	if !testInfixExpression(t, ieExpr.Index, 1, "+", 1) {
		return
	}
}

func testLiteralExpression(t *testing.T, exp ast.Expression, expected any) bool {
	switch v := expected.(type) {
	case int:
		return testIntegerLiteral(t, exp, int64(v))
	case int64:
		return testIntegerLiteral(t, exp, v)
	case string:
		return testIdentifier(t, exp, v)
	case bool:
		return testBooleanLiteral(t, exp, v)
	}
	t.Errorf("type of exp not handled. got=%T", exp)
	return false
}

func testPrefixExpression(t *testing.T, exp ast.Expression, right any, operator string) bool {
	preExp, ok := exp.(*ast.PrefixExpression)
	if !ok {
		t.Errorf("exp not of type ast.InfixExpression, got =%T", exp)
		return false
	}

	if !testLiteralExpression(t, preExp.Right, right) {
		return false
	}

	if preExp.Operator != operator {
		t.Fatalf("opExp.operator is not %s, got=%s", operator, preExp.Operator)
	}

	return true
}

func testInfixExpression(t *testing.T, exp ast.Expression, left any, operator string, right any) bool {
	opExp, ok := exp.(*ast.InfixExpression)
	if !ok {
		t.Errorf("exp not of type ast.InfixExpression, got =%T", exp)
		return false
	}

	if !testLiteralExpression(t, opExp.Left, left) {
		return false
	}

	if opExp.Operator != operator {
		t.Fatalf("opExp.operator is not %s, got=%s", operator, opExp.Operator)
	}

	if !testLiteralExpression(t, opExp.Right, right) {
		return false
	}

	return true
}

func TestIfExpression(t *testing.T) {
	input := "if (x < y) { x }"

	l := lexer.NewLexer(input)
	p := New(l)
	program := p.ParseProgram()
	checkParserErrors(t, p)

	if len(program.Statements) != 1 {
		t.Fatalf("program.statements does not contain 1 stament. got=%d", len(program.Statements))
	}

	stmt, ok := program.Statements[0].(*ast.ExpressionStatement)
	if !ok {
		t.Fatalf("program.statements[0] is not ast.ExpressionStatement. got=%T", program.Statements[0])
	}

	ifExpr, ok := stmt.Expression.(*ast.IfExpression)
	if !ok {
		t.Fatalf("stmt.Expression not ast.IfExpression, got=%T", stmt.Expression)
	}

	if testInfixExpression(t, ifExpr.Condition, "x", "<", "y") {
		return
	}

	if len(ifExpr.Consequence.Statements) != 1 {
		t.Errorf("consequence is not 1 statements, got=%d", len(ifExpr.Consequence.Statements))
	}

	consequence, ok := ifExpr.Consequence.Statements[0].(*ast.ExpressionStatement)
	if !ok {
		t.Errorf("ifExpre.Consequence.Statements[0] not ast.ExpressionStatement. got=%T", ifExpr.Consequence.Statements[0])
	}

	if !testIdentifier(t, consequence.Expression, "x") {
		return
	}

	if ifExpr.Alternative != nil {
		t.Errorf("ifExpr.Alternative is not nil, got=%+v", ifExpr.Alternative)
	}
}

func TestIfElseExpression(t *testing.T) {
	input := "if (x > y) { x } else { y }"
	l := lexer.NewLexer(input)
	p := New(l)
	program := p.ParseProgram()
	checkParserErrors(t, p)

	if len(program.Statements) != 1 {
		t.Fatalf("program.statements does not contain 1 stament. got=%d", len(program.Statements))
	}

	stmt, ok := program.Statements[0].(*ast.ExpressionStatement)
	if !ok {
		t.Fatalf("program.statements[0] is not ast.ExpressionStatement. got=%T", program.Statements[0])
	}

	ifExpr, ok := stmt.Expression.(*ast.IfExpression)
	if !ok {
		t.Fatalf("stmt.Expression not ast.IfExpression, got=%T", stmt.Expression)
	}

	if testInfixExpression(t, ifExpr.Condition, "x", ">", "y") {
		return
	}

	if len(ifExpr.Consequence.Statements) != 1 {
		t.Errorf("ifExpr.Consequence.Statements doesn't contain only 1 statement. got=%d", len(ifExpr.Consequence.Statements))
	}

	consequence, ok := ifExpr.Consequence.Statements[0].(*ast.ExpressionStatement)
	if !ok {
		t.Errorf("ifExpre.Consequence.Statements[0] not ast.ExpressionStatement. got=%T", ifExpr.Consequence.Statements[0])
	}

	if !testIdentifier(t, consequence.Expression, "x") {
		return
	}

	if len(ifExpr.Alternative.Statements) != 1 {
		t.Errorf("ifExpr.Alternative.Statements doesn't contain only 1 statement. got=%d", len(ifExpr.Alternative.Statements))
	}

	alternative, ok := ifExpr.Alternative.Statements[0].(*ast.ExpressionStatement)
	if !ok {
		t.Errorf("ifExpr.Alternative.Statements[0] is not ast.ExpressionStatement, got=%T", ifExpr.Alternative.Statements[0])
	}

	if !testIdentifier(t, alternative.Expression, "y") {
		return
	}
}

func TestFunctionParametersParsing(t *testing.T) {
	tests := []struct {
		input          string
		expectedParams []string
	}{
		{input: "fn() {}", expectedParams: []string{}},
		{input: "fn(x) {}", expectedParams: []string{"x"}},
		{input: "fn(x, y, z) {}", expectedParams: []string{"x", "y", "z"}},
	}

	for _, tt := range tests {
		l := lexer.NewLexer(tt.input)
		p := New(l)
		program := p.ParseProgram()
		checkParserErrors(t, p)

		stmt := program.Statements[0].(*ast.ExpressionStatement)
		fn := stmt.Expression.(*ast.FunctionLiteral)

		if len(fn.Parameters) != len(tt.expectedParams) {
			t.Fatalf("fn.parameters %d should be equal to %d", len(fn.Parameters), len(tt.expectedParams))
		}

		for idx, param := range fn.Parameters {
			testLiteralExpression(t, param, tt.expectedParams[idx])
		}

	}
}

func TestFunctionLiteralParsing(t *testing.T) {
	input := `fn(x, y) { x + y; }`

	l := lexer.NewLexer(input)
	p := New(l)
	program := p.ParseProgram()
	checkParserErrors(t, p)

	if len(program.Statements) != 1 {
		t.Fatalf("len(program.Statements) != 1, got=%d", len(program.Statements))
	}

	stmt, ok := program.Statements[0].(*ast.ExpressionStatement)
	if !ok {
		t.Fatalf("program.Statements[0] not ast.ExpressionStatement, got=%T", program.Statements[0])
	}

	fn, ok := stmt.Expression.(*ast.FunctionLiteral)
	if !ok {
		t.Fatalf("stmt.Expression not ast.FunctionLiteral, got=%T", stmt.Expression)
	}

	if len(fn.Parameters) != 2 {
		t.Fatalf("function literal parameters wrong, want 2 got=%d", len(fn.Parameters))
	}

	testLiteralExpression(t, fn.Parameters[0], "x")
	testLiteralExpression(t, fn.Parameters[1], "y")

	if len(fn.Body.Statements) != 1 {
		t.Fatalf("function.body.statemets has not 1 statement, got=%d", len(fn.Body.Statements))
	}

	bodyStmt, ok := fn.Body.Statements[0].(*ast.ExpressionStatement)
	if !ok {
		t.Fatalf("function body statement not ast.ExpressionStatement, got=%T", fn.Body.Statements[0])
	}

	testInfixExpression(t, bodyStmt.Expression, "x", "+", "y")
}

func TestCallExpressionParsing(t *testing.T) {
	input := `add(1, 2 * 3, 4 + 5);`

	l := lexer.NewLexer(input)
	p := New(l)
	program := p.ParseProgram()
	checkParserErrors(t, p)

	if len(program.Statements) != 1 {
		t.Fatalf("program.statements doesn't contain 1 statement, got=%d", len(program.Statements))
	}

	stmt, ok := program.Statements[0].(*ast.ExpressionStatement)
	if !ok {
		t.Fatalf("program.statements[0] not ast.ExpressionStatement, got=%T", program.Statements[0])
	}

	ce, ok := stmt.Expression.(*ast.CallExpression)
	if !ok {
		t.Fatalf("stmt.Expressiont not ast.CallExpression, got=%T", stmt.Expression)
	}

	testLiteralExpression(t, ce.Function, "add")

	if len(ce.Arguments) != 3 {
		t.Fatalf("expected len(ce.Paremeters) to be 3, got=%d", len(ce.Arguments))
	}

	testLiteralExpression(t, ce.Arguments[0], 1)
	testInfixExpression(t, ce.Arguments[1], 2, "*", 3)
	testInfixExpression(t, ce.Arguments[2], 4, "+", 5)
}

func TestCallExpressionParemetersParsing(t *testing.T) {
	tests := []struct {
		input        string
		ident        string
		expectedArgs []string
	}{
		{input: "add()", ident: "add", expectedArgs: []string{}},
		{input: "add(1)", ident: "add", expectedArgs: []string{"1"}},
		{input: "add(1, 2 + 3, 4 * 5)", ident: "add", expectedArgs: []string{"1", "(2 + 3)", "(4 * 5)"}},
	}

	for _, tt := range tests {
		l := lexer.NewLexer(tt.input)
		p := New(l)
		program := p.ParseProgram()
		checkParserErrors(t, p)

		stmt := program.Statements[0].(*ast.ExpressionStatement)
		ce := stmt.Expression.(*ast.CallExpression)

		testLiteralExpression(t, ce.Function, tt.ident)

		if len(ce.Arguments) != len(tt.expectedArgs) {
			t.Fatalf("fn.parameters %d should be equal to %d", len(ce.Arguments), len(tt.expectedArgs))
		}

		for idx, param := range ce.Arguments {
			if paramString := param.String(); paramString != tt.expectedArgs[idx] {
				t.Errorf("param.String() is wrong. got=%s want=%s", paramString, tt.expectedArgs[idx])
			}
		}

	}
}

func TestParsingArrayLiterals(t *testing.T) {
	input := "[1, 2 * 2, 3 + 3]"
	l := lexer.NewLexer(input)
	p := New(l)
	program := p.ParseProgram()
	checkParserErrors(t, p)

	if len(program.Statements) != 1 {
		t.Fatalf("len(program.statements) isnt 1. got=%d instead", len(program.Statements))
	}

	stmt, ok := program.Statements[0].(*ast.ExpressionStatement)
	if !ok {
		t.Fatalf("program.statements[0] not ast.ExpressionStatement, got=%T", program.Statements[0])
	}

	arr, ok := stmt.Expression.(*ast.ArrayLiteral)
	if !ok {
		t.Fatalf("stmt.Expression not ast.ArrayLiteral, got=%T", stmt.Expression)
	}

	if len(arr.Elements) != 3 {
		t.Fatalf("len(arr.Elemts) is not 3, got=%d isntead", len(arr.Elements))
	}

	testIntegerLiteral(t, arr.Elements[0], 1)
	testInfixExpression(t, arr.Elements[1], 2, "*", 2)
	testInfixExpression(t, arr.Elements[2], 3, "+", 3)

}

func TestParsingHashLiteralsStringKeys(t *testing.T) {
	input := `{"one": 1, "two": 2, "three": 3}`
	l := lexer.NewLexer(input)
	p := New(l)
	program := p.ParseProgram()
	checkParserErrors(t, p)

	if len(program.Statements) != 1 {
		t.Fatalf("len(program.statements) isnt 1. got=%d instead", len(program.Statements))
	}

	expr, ok := program.Statements[0].(*ast.ExpressionStatement)
	if !ok {
		t.Fatalf("program.statements[0] is not an ast.ExpressionStatement, got=%T", program.Statements[0])
	}

	hashLit, ok := expr.Expression.(*ast.HashLiteral)
	if !ok {
		t.Fatalf("expression is not ast.HashLiteral, got=%T instead", expr.Expression)
	}

	if len(hashLit.Pairs) != 3 {
		t.Fatalf("hashLit.Pairs has wrong length, got=%d", len(hashLit.Pairs))
	}

	expected := map[string]int64{
		"one":   1,
		"two":   2,
		"three": 3,
	}

	for key, value := range hashLit.Pairs {
		literal, ok := key.(*ast.StringLiteral)
		if !ok {
			t.Errorf("key is not ast.StringLiteral. got=%T", key)
		}
		expectedValue := expected[literal.String()]
		testIntegerLiteral(t, value, expectedValue)
	}
}

func TestParsingHashLiteralsIntegerKeys(t *testing.T) {
	input := `{1: "one", 2: "two", 3: "three"}`
	l := lexer.NewLexer(input)
	p := New(l)
	program := p.ParseProgram()
	checkParserErrors(t, p)

	if len(program.Statements) != 1 {
		t.Fatalf("len(program.statements) isnt 1. got=%d instead", len(program.Statements))
	}

	expr, ok := program.Statements[0].(*ast.ExpressionStatement)
	if !ok {
		t.Fatalf("program.statements[0] is not an ast.ExpressionStatement, got=%T", program.Statements[0])
	}

	hashLit, ok := expr.Expression.(*ast.HashLiteral)
	if !ok {
		t.Fatalf("expression is not ast.HashLiteral, got=%T instead", expr.Expression)
	}

	if len(hashLit.Pairs) != 3 {
		t.Fatalf("hashLit.Pairs has wrong length, got=%d", len(hashLit.Pairs))
	}

	expected := map[int64]string{
		1: "one",
		2: "two",
		3: "three",
	}

	for key, value := range hashLit.Pairs {
		literal, ok := key.(*ast.IntegerLiteral)
		if !ok {
			t.Errorf("key is not ast.StringLiteral. got=%T", key)
		}
		expectedValue := expected[literal.Value]
		testStringLiteral(t, value, expectedValue)
	}
}

func TestParsingHashLiteralsBoolKeys(t *testing.T) {
	input := `{false: "zero", true: "one"}`
	l := lexer.NewLexer(input)
	p := New(l)
	program := p.ParseProgram()
	checkParserErrors(t, p)

	if len(program.Statements) != 1 {
		t.Fatalf("len(program.statements) isnt 1. got=%d instead", len(program.Statements))
	}

	expr, ok := program.Statements[0].(*ast.ExpressionStatement)
	if !ok {
		t.Fatalf("program.statements[0] is not an ast.ExpressionStatement, got=%T", program.Statements[0])
	}

	hashLit, ok := expr.Expression.(*ast.HashLiteral)
	if !ok {
		t.Fatalf("expression is not ast.HashLiteral, got=%T instead", expr.Expression)
	}

	if len(hashLit.Pairs) != 2 {
		t.Fatalf("hashLit.Pairs has wrong length, got=%d", len(hashLit.Pairs))
	}

	expected := map[bool]string{
		false: "zero",
		true:  "one",
	}

	for key, value := range hashLit.Pairs {
		bol, ok := key.(*ast.Boolean)
		if !ok {
			t.Errorf("key is not ast.StringLiteral. got=%T", key)
		}
		expectedValue := expected[bol.Value]
		testStringLiteral(t, value, expectedValue)
	}
}

func TestParsingHashLiteralsWithExpressions(t *testing.T) {
	input := `{"one": 0 + 1, "two": 10 - 8, "three": 15 / 5}`
	l := lexer.NewLexer(input)
	p := New(l)
	program := p.ParseProgram()
	checkParserErrors(t, p)

	if len(program.Statements) != 1 {
		t.Fatalf("len(program.statements) isnt 1. got=%d instead", len(program.Statements))
	}

	expr, ok := program.Statements[0].(*ast.ExpressionStatement)
	if !ok {
		t.Fatalf("program.statements[0] is not an ast.ExpressionStatement, got=%T", program.Statements[0])
	}

	hashLit, ok := expr.Expression.(*ast.HashLiteral)
	if !ok {
		t.Fatalf("expression is not ast.HashLiteral, got=%T instead", expr.Expression)
	}

	if len(hashLit.Pairs) != 3 {
		t.Fatalf("hashLit.Pairs has wrong length, got=%d", len(hashLit.Pairs))
	}

	expected := map[string]func(ast.Expression){
		"one": func(expr ast.Expression) {
			testInfixExpression(t, expr, 0, "+", 1)
		},
		"two": func(expr ast.Expression) {
			testInfixExpression(t, expr, 10, "-", 8)
		},
		"three": func(expr ast.Expression) {
			testInfixExpression(t, expr, 15, "/", 5)
		},
	}

	for key, value := range hashLit.Pairs {
		literal, ok := key.(*ast.StringLiteral)
		if !ok {
			t.Errorf("key is not ast.StringLiteral. got=%T", key)
		}
		expectedFn, ok := expected[literal.String()]
		if !ok {
			t.Errorf("no test function for key=%q found", key.String())
			continue
		}

		expectedFn(value)
	}
}

func TestParsingEmptyHashLiteral(t *testing.T) {
	input := "{}"
	l := lexer.NewLexer(input)
	p := New(l)
	program := p.ParseProgram()
	checkParserErrors(t, p)

	if len(program.Statements) != 1 {
		t.Fatalf("len(program.statements) isnt 1. got=%d instead", len(program.Statements))
	}

	expr, ok := program.Statements[0].(*ast.ExpressionStatement)
	if !ok {
		t.Fatalf("program.statements[0] is not an ast.ExpressionStatement, got=%T", program.Statements[0])
	}

	hashLit, ok := expr.Expression.(*ast.HashLiteral)
	if !ok {
		t.Fatalf("expression is not ast.HashLiteral, got=%T instead", expr.Expression)
	}

	if len(hashLit.Pairs) != 0 {
		t.Fatalf("hashLit.Pairs has wrong length, got=%d", len(hashLit.Pairs))
	}
}

func TestParsingMacroLiteral(t *testing.T) {
	input := `macro(x, y) {x + y};`
	l := lexer.NewLexer(input)
	p := New(l)
	program := p.ParseProgram()
	checkParserErrors(t, p)

	if len(program.Statements) != 1 {
		t.Fatalf("len(program.statements) isnt 1. got=%d instead", len(program.Statements))
	}

	expr, ok := program.Statements[0].(*ast.ExpressionStatement)
	if !ok {
		t.Fatalf("program.statements[0] is not an ast.ExpressionStatement, got=%T", program.Statements[0])
	}

	macro, ok := expr.Expression.(*ast.MacroLiteral)
	if !ok {
		t.Fatalf("expression is not ast.MacroLiteral, got=%T instead", expr.Expression)
	}

	if len(macro.Parameters) != 2 {
		t.Fatalf("there should only be two paramteres, got %d instead", len(macro.Parameters))
	}

	testIdentifier(t, macro.Parameters[0], "x")
	testIdentifier(t, macro.Parameters[1], "y")

	if len(macro.Body.Statements) != 1 {
		t.Fatalf("len(macro.Body.Statements) isnt 1, got=%d instead", len(macro.Body.Statements))
	}

	bodyExpr, ok := macro.Body.Statements[0].(*ast.ExpressionStatement)
	if !ok {
		t.Fatalf("macro.Body.Statements[0] isn't ast.ExpressionStatement, got=%T", macro.Body.Statements[0])
	}

	testInfixExpression(t, bodyExpr.Expression, "x", "+", "y")

}

func testIntegerLiteral(t *testing.T, il ast.Expression, value int64) bool {
	integ, ok := il.(*ast.IntegerLiteral)
	if !ok {
		t.Errorf("il not an ast.IntegerLiteral. got=%T", il)
		return false
	}

	if integ.Value != value {
		t.Errorf("integ.Value not %d. got=%d", value, integ.Value)
		return false
	}

	if integ.TokenLiteral() != fmt.Sprintf("%d", value) {
		t.Fatalf("integ.TokenLiteral not %d. got=%s", value, integ.TokenLiteral())
		return false
	}

	return true
}

func testStringLiteral(t *testing.T, sl ast.Expression, value string) bool {
	stringLit, ok := sl.(*ast.StringLiteral)
	if !ok {
		t.Errorf("sl not an ast.StringLiteral. got=%T", sl)
		return false
	}

	if stringLit.Value != value {
		t.Errorf("stringLit.Value not %s. got=%s", value, stringLit.Value)
		return false
	}

	if stringLit.TokenLiteral() != fmt.Sprintf("%s", value) {
		t.Fatalf("stringLit.TokenLiteral not %s. got=%s", value, stringLit.TokenLiteral())
		return false
	}

	return true
}

func testIdentifier(t *testing.T, exp ast.Expression, value string) bool {
	ident, ok := exp.(*ast.Identifier)
	if !ok {
		t.Errorf("exp not ast.Identifier, got=%T", exp)
		return false
	}
	if ident.Value != value {
		t.Errorf("ident.Value not %s, got=%s", value, ident.Value)
		return false
	}

	if ident.TokenLiteral() != value {
		t.Errorf("ident.tokenLiteral not %s, got=%s", value, ident.TokenLiteral())
	}

	return true
}

func testBooleanLiteral(t *testing.T, exp ast.Expression, value bool) bool {
	bol, ok := exp.(*ast.Boolean)
	if !ok {
		t.Errorf("Exp not ast.Boolean, got=%T", exp)
		return false
	}

	if bol.Value != value {
		t.Errorf("ident.Value not %v, got=%v", value, bol.Value)
		return false
	}

	if bol.TokenLiteral() != fmt.Sprintf("%v", value) {
		t.Errorf("ident.TokenLiteral() not %v, got=%v", value, bol.TokenLiteral())
		return false
	}

	return true
}

func checkParserErrors(t *testing.T, p *Parser) {
	errors := p.Errors()
	if len(errors) == 0 {
		return
	}

	t.Errorf("Parser has errors %d", len(errors))

	for _, msg := range errors {
		t.Errorf("parser error: %q", msg)
	}

	t.FailNow()
}
