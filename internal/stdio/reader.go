package stdio

import (
	"bufio"
	"os"
)

type Reader struct{}

func NewStdinReader() *Reader {
	return &Reader{}
}

func (r *Reader) ReadInput() (string, error) {
	readString, err := bufio.NewReader(os.Stdin).ReadString('\n')

	if err != nil {
		return "", err
	}

	return readString[:len(readString)-1], nil
}
