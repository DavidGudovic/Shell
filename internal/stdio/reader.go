package stdio

import "fmt"

type Reader struct{}

func NewStdinReader() *Reader {
	return &Reader{}
}

func (r *Reader) ReadInput() (string, error) {
	var input string
	_, err := fmt.Scanln(&input)

	if err != nil {
		return "", err
	}

	return input, nil
}
