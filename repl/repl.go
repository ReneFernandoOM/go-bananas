package repl

import (
	"bufio"
	"fmt"
	"io"

	"github.com/ReneFernandoOM/go-bananas/evaluator"
	"github.com/ReneFernandoOM/go-bananas/lexer"
	"github.com/ReneFernandoOM/go-bananas/object"
	"github.com/ReneFernandoOM/go-bananas/parser"
)

const PROMPT = ">> "

func Start(in io.Reader, out io.Writer) {
	scanner := bufio.NewScanner(in)
	env := object.NewEnvironment()
	macroEnv := object.NewEnvironment()

	for {
		fmt.Fprintf(out, PROMPT)
		scanned := scanner.Scan()
		if !scanned {
			return
		}

		line := scanner.Text()
		l := lexer.NewLexer(line)

		p := parser.New(l)
		program := p.ParseProgram()

		evaluator.DefineMacros(program, macroEnv)
		expanded := evaluator.ExpandMacros(program, macroEnv)

		if len(p.Errors()) != 0 {
			printParserErrors(out, p.Errors())
			continue
		}
		evaluated := evaluator.Eval(expanded, env)
		if evaluated != nil {
			io.WriteString(out, evaluated.Inspect())
			io.WriteString(out, "\n")
		}
	}
}

func printParserErrors(wr io.Writer, errors []string) {
	for _, msg := range errors {
		io.WriteString(wr, "\t"+msg+"\n")
	}
}
