package evaluator

import (
	"testing"

	"github.com/ReneFernandoOM/go-bananas/object"
)

func TestQuote(t *testing.T) {
	tests := []struct {
		input    string
		expected string
	}{
		{"quote(5)", "5"},
		{"quote(5 + 8)", "(5 + 8)"},
		{"quote(foobar)", "foobar"},
		{"quote(foobar + barfoo)", "(foobar + barfoo)"},
	}

	for _, tt := range tests {
		evaluated := testEval(tt.input)

		quoteObj, ok := evaluated.(*object.Quote)
		if !ok {
			t.Fatalf("expected *Quote got=%T(%+v) instead", evaluated, evaluated)
		}

		if quoteObj.Node == nil {
			t.Fatalf("quote.Node is nil")
		}

		if quoteObj.Node.String() != tt.expected {
			t.Fatalf("not equal. got=%s want=%s", quoteObj.Node.String(), tt.expected)
		}
	}
}

func TestQuoteUnquote(t *testing.T) {
	tests := []struct {
		input    string
		expected string
	}{
		{`quote(unquote(4))`, `4`},
		{`quote(unquote(4 + 4))`, `8`},
		{`quote(8 + unquote(4 + 4))`, `(8 + 8)`},
		{`quote(unquote(4 + 4) + 8)`, `(8 + 8)`},
		{
			`let foobar = 8;
            quote(foobar)`,
			`foobar`,
		},
		{
			`let foobar = 8;
            quote(unquote(foobar))`,
			`8`,
		},
		{`quote(unquote(true))`, `true`},
		{`quote(unquote(true == false))`, `false`},
		{
			`quote(unquote(quote(4 + 4)))`,
			`(4 + 4)`,
		},
		{
			`let quotedInfixExpression = quote(4 + 4);
            quote(unquote(4 + 4) + unquote(quotedInfixExpression))`,
			`(8 + (4 + 4))`,
		},
	}

	for _, tt := range tests {
		evaluated := testEval(tt.input)
		quoteObj, ok := evaluated.(*object.Quote)
		if !ok {
			t.Fatalf("expected *Quote, got=%T (%+v)", evaluated, evaluated)
		}

		if quoteObj.Node == nil {
			t.Fatalf("quote.Node is nil")
		}

		if quoteObj.Node.String() != tt.expected {
			t.Errorf("expected %s, got %s", tt.expected, quoteObj.Node.String())
		}
	}
}
