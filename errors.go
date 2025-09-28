package expeval

import (
	"errors"
	"fmt"
)

// ErrVariableNotFound Variable not Found
var ErrVariableNotFound = errors.New("variable not found")

type VariableNotFoundError struct {
	Name     string
	Position int
}

func (e *VariableNotFoundError) Error() string {
	return fmt.Sprintf(`variable "%s" not found at position: %d`, e.Name, e.Position)
}

func (e *VariableNotFoundError) Unwrap() error {
	return ErrVariableNotFound
}

// ErrPartialProcessing Partial Processing
var ErrPartialProcessing = errors.New("can not parse expression fully")

type ErrPartialProcessingError struct {
	Rest     string
	Position int
}

func (e *ErrPartialProcessingError) Error() string {
	return fmt.Sprintf(`can not parse expression fully. Rest: %s. Position: %d`, e.Rest, e.Position)
}

func (e *ErrPartialProcessingError) Unwrap() error {
	return ErrPartialProcessing
}

// ErrUnexpectedToken Partial Processing
var ErrUnexpectedToken = errors.New("unexpected token")

type ErrUnexpectedTokenError struct {
	Token    string
	Position int
}

func (e *ErrUnexpectedTokenError) Error() string {
	return fmt.Sprintf(`syntax error, unexpected token '%s' at position %d`, e.Token, e.Position)
}

func (e *ErrUnexpectedTokenError) Unwrap() error {
	return ErrUnexpectedToken
}

// ErrNoValidNumber no valid number
var ErrNoValidNumber = errors.New("no valid number")

type ErrNoValidNumberError struct {
	Rest         string
	ErrorMessage string
	Position     int
}

func (e *ErrNoValidNumberError) Error() string {
	return fmt.Sprintf(`no valid number in: %s at postion: %d`, e.Rest, e.Position)
}

func (e *ErrNoValidNumberError) Unwrap() error {
	return ErrNoValidNumber
}

// ErrUnknownFunction no valid number
var ErrUnknownFunction = errors.New("unknown function")

type ErrUnknownFunctionError struct {
	Name     string
	Position int
}

func (e *ErrUnknownFunctionError) Error() string {
	return fmt.Sprintf(`unknown function: %s at position %d`, e.Name, e.Position)
}

func (e *ErrUnknownFunctionError) Unwrap() error {
	return ErrUnknownFunction
}

// ErrUnexpectedEndOfLine Unexpected end of line
var ErrUnexpectedEndOfLine = errors.New("unexpected end of line")

type ErrUnexpectedEndOfLineError struct {
	Position int
}

func (e *ErrUnexpectedEndOfLineError) Error() string {
	return fmt.Sprintf(`syntax error, unexpected end of line at position %d`, e.Position)
}

func (e *ErrUnexpectedEndOfLineError) Unwrap() error {
	return ErrUnexpectedEndOfLine
}
