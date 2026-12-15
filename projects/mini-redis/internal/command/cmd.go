package command

import (
	"bufio"
	"bytes"

	"miniredis/internal/resp"
	"miniredis/internal/utils"
)

type Command interface {
	Parse(r *bufio.Reader, argCount int) (any, error)
	Execute(data any) ([]byte, error)
}

func New(cmd []byte) (Command, error) {
	switch string(cmd) {
	case "PING":
		return PingCommand{}, nil
	case "ECHO":
		return EchoCommand{}, nil
	case "SET":
		return SetCommand{}, nil
	case "GET":
		return GetCommand{}, nil
	case "DEL":
		return DelCommand{}, nil
	case "SELECT":
		return SelectCommand{}, nil
	case "QUIT":
		return QuitCommand{}, nil
	case "EXISTS":
		return ExistsCommand{}, nil

	default:
		return nil, resp.ErrUnknownCommand
	}
}

type PingCommand struct{}

// bool
func (PingCommand) Parse(r *bufio.Reader, argCount int) (any, error) {
	// TODO(fcasibu): better validation?
	buf := make([]byte, 4)
	consumed, err := r.Read(buf)
	if err != nil {
		return nil, err
	}

	if consumed != 4 || !bytes.Equal(buf, []byte("PING")) {
		return false, resp.ErrSyntaxError
	}

	// CRLF
	_, err = r.Discard(2)
	if err != nil {
		return false, resp.ErrSyntaxError
	}

	return true, nil
}

func (PingCommand) Execute(data any) ([]byte, error) {
	ok := data.(bool)
	if !ok {
		return resp.ErrorData("syntax error")
	}

	return resp.SimpleStringData("PONG")
}

type EchoCommand struct{}

func (EchoCommand) Parse(r *bufio.Reader, argCount int) (any, error) {
	panic(utils.Todo("not yet implemented"))
}

func (EchoCommand) Execute(data any) ([]byte, error) {
	panic(utils.Todo("not yet implemented"))
}

type (
	SetCommand struct{}
	SetData    struct {
		key   []byte
		value []byte
	}
)

// SetData
func (SetCommand) Parse(r *bufio.Reader, argCount int) (any, error) {
	panic(utils.Todo("not yet implemented"))
}

func (SetCommand) Execute(data any) ([]byte, error) {
	panic(utils.Todo("not yet implemented"))
}

type GetCommand struct{}

// []byte
func (GetCommand) Parse(r *bufio.Reader, argCount int) (any, error) {
	panic(utils.Todo("not yet implemented"))
}

func (GetCommand) Execute(data any) ([]byte, error) {
	panic(utils.Todo("not yet implemented"))
}

type DelCommand struct{}

// [][]byte
func (DelCommand) Parse(r *bufio.Reader, argCount int) (any, error) {
	panic(utils.Todo("not yet implemented"))
}

func (DelCommand) Execute(data any) ([]byte, error) {
	panic(utils.Todo("not yet implemented"))
}

type SelectCommand struct{}

// []byte
func (SelectCommand) Parse(r *bufio.Reader, argCount int) (any, error) {
	panic(utils.Todo("not yet implemented"))
}

func (SelectCommand) Execute(data any) ([]byte, error) {
	panic(utils.Todo("not yet implemented"))
}

type QuitCommand struct{}

// bool
func (QuitCommand) Parse(r *bufio.Reader, argCount int) (any, error) {
	panic(utils.Todo("not yet implemented"))
}

func (QuitCommand) Execute(data any) ([]byte, error) {
	panic(utils.Todo("not yet implemented"))
}

type ExistsCommand struct{}

// []byte
func (ExistsCommand) Parse(r *bufio.Reader, argCount int) (any, error) {
	panic(utils.Todo("not yet implemented"))
}

func (ExistsCommand) Execute(data any) ([]byte, error) {
	panic(utils.Todo("not yet implemented"))
}
