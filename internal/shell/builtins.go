package shell

type BuiltinFunc func(s *Shell, args []string) error

func EchoBuiltin(s *Shell, args []string) error {
	output := ""

	for _, arg := range args {
		output += arg + ""
	}

	s.writer.Writeln(output)

	return nil
}

func ExitBuiltin(_ *Shell, _ []string) error {
	return ErrTerminate
}
