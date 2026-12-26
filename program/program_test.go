package program_test

import (
	"testing"

	"github.com/gloo-foo/cli/clitest"

	"github.com/yupsh/yup-dirname/program"
)

func TestProgram(t *testing.T) {
	const stdin = "b\na\n"
	clitest.Check(t, program.New(), nil, []clitest.Case{
		{Args: []string{"a/b", "c"}, Stdin: stdin, Stdout: "a\n.\n"},
		{Stdin: "x/y\n", Stdout: "x\n"},
	})
}
