// Command yup-dirname removes the last part of a name.
package main

import (
	"github.com/gloo-foo/cli"
	command "github.com/gloo-foo/cmd-dirname"
)

// version is the version of the program. The release sets it with the linker flag
// -X main.version.
var version = "dev"

const synopsis = `dirname [NAME]...

Output each NAME with its last non-slash component and trailing slashes
removed; if NAME contains no /'s, output '.' (meaning the current
directory). With no NAME, read paths from standard input.`

func program() cli.Program[cli.None] {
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
		return cli.Lines(inv.Stdin), command.Dirname(), nil
	}
	return cli.Words(inv.Operands), command.Dirname(), nil
}

func main() { cli.Main(program(), version, cli.ThisProcess()) }
