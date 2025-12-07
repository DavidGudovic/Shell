package main

import (
	"github.com/codecrafters-io/shell-starter-go/internal/shell"
	"github.com/codecrafters-io/shell-starter-go/internal/stdio"
)

func main() {
	shell.NewShell(
		stdio.NewStdinReader(),
		stdio.NewWhitespaceParser(),
		stdio.NewStdoutWriter(),
	).
		RegisterCommand(shell.NewCommand("echo", shell.EchoBuiltin)).
		RegisterCommand(shell.NewCommand("exit", shell.ExitBuiltin)).
		RegisterPanicHandler(shell.DefaultPanicHandler).
		Run()
}
