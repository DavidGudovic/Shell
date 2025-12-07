package stdio

import (
	"fmt"
)

type Writer struct{}

func NewStdoutWriter() *Writer {
	return &Writer{}
}

func (w *Writer) Writeln(output string) {
	fmt.Println(output)
}

func (w *Writer) Writef(format string, a ...interface{}) {
	fmt.Printf(format, a...)
}
