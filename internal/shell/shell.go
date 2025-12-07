package shell

import "errors"

type Shell struct {
	Commands map[string]Command
	env      map[string]string
	reader   InputReader
	parser   InputParser
	writer   OutputWriter
}

type Command struct {
	Name    string
	Handler CommandHandlerFunc
}

type InputReader interface {
	ReadInput() (string, error)
}

type InputParser interface {
	ParseInput(input string) (string, []string)
}

type OutputWriter interface {
	Writeln(output string)
	Writef(format string, a ...interface{})
}

type CommandHandlerFunc func(s *Shell, args []string) error

func NewShell(r InputReader, p InputParser, w OutputWriter) *Shell {
	return &Shell{
		Commands: make(map[string]Command),
		env:      make(map[string]string),
		reader:   r,
		parser:   p,
		writer:   w,
	}
}

func NewCommand(name string, handler CommandHandlerFunc) Command {
	return Command{
		Name:    name,
		Handler: handler,
	}
}

func (s *Shell) Run() {
	for {
		s.prompt()
		input, err := s.reader.ReadInput()

		if err != nil {
			s.writer.Writeln("Oops, failed reading your input, try again please.")
			continue
		}

		cmd, args := s.parser.ParseInput(input)

		if command, exists := s.Commands[cmd]; exists {
			err = command.Execute(s, args)

			if errors.Is(err, ErrTerminate) {
				break
			}

			if err != nil {
				s.writer.Writef("Error executing command %s: %v\n", cmd, err)
			}
		} else {
			s.writer.Writef("%s: command not found\n", cmd)
		}
	}
}

func (s *Shell) RegisterCommand(cmd Command) *Shell {
	s.Commands[cmd.Name] = cmd
	return s
}

func (s *Shell) RegisterPanicHandler(handler func(s *Shell, r any)) *Shell {
	defer func() {
		if r := recover(); r != nil {
			handler(s, r)
		}
	}()
	return s
}

func (s *Shell) prompt() {
	s.writer.Writef("$ ")
}

func (c Command) Execute(s *Shell, args []string) error {
	return c.Handler(s, args)
}

func DefaultPanicHandler(s *Shell, r any) {
	s.writer.Writef("A fatal error occurred: %v\n", r)
}
