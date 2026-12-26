// Package program describes the program yup-dirname, which removes the last part of a name.
package program

import (
	"github.com/gloo-foo/cli"
	command "github.com/gloo-foo/cmd-dirname"
)

const synopsis = `dirname [NAME]...

Output each NAME with its last non-slash component and trailing slashes
removed; if NAME contains no /'s, output '.' (meaning the current
directory). With no NAME, read paths from standard input.`

// New returns the description of the program.
func New() cli.Program[cli.None] {
	return cli.Program[cli.None]{
		Name:     "dirname",
		Summary:  "strip last component from file name",
		Synopsis: synopsis,
		Build:    build,
	}
}

// build reads the names from the operands or from the standard input.
func build(inv cli.Invocation[cli.None]) (cli.Source, cli.Command, error) {
	if len(inv.Operands) == 0 {
		return inv.Stdin, command.Dirname(), nil
	}
	return cli.Words(inv.Operands), command.Dirname(), nil
}
