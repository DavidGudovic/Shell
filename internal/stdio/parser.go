package stdio

import "strings"

type Parser struct{}

func NewWhitespaceParser() *Parser {
	return &Parser{}
}

func (p *Parser) ParseInput(input string) (string, []string) {
	inputParts := strings.Split(input, " ")

	return inputParts[0], inputParts[1:]
}
