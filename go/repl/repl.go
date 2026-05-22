package repl

import (
	"bufio"
	"fmt"
	"io"

	"github.com/nlively/monkey-interpreter/lexer"
	"github.com/nlively/monkey-interpreter/token"
)

const PROMPT = ">> "

func Start(in io.Reader, out io.Writer) {
	// allows us to read from input
	scanner := bufio.NewScanner(in)

	for {
		fmt.Fprintf(out, PROMPT)
		scanned := scanner.Scan()
		if !scanned {
			return
		}
		line := scanner.Text()
		l := lexer.New(line)

		// grab a token at a time until we hit EOF
		for tok := l.NextToken(); tok.Type != token.EOF; tok = l.NextToken() {
			// just print the token for now
			fmt.Fprintf(out, "%+v\n", tok)
		}
	}
}
