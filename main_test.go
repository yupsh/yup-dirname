package main

import (
	"testing"

	"github.com/gloo-foo/cli/clitest"
)

func TestProgram(t *testing.T) {
	const stdin = "b\na\n"
	clitest.Check(t, program(), nil, []clitest.Case{
		{Args: []string{"a/b", "c"}, Stdin: stdin, Stdout: "a\n.\n"},
		{Stdin: "x/y\n", Stdout: "x\n"},
	})
}

func TestMain_Version(t *testing.T) { clitest.CheckMain(t, main) }
