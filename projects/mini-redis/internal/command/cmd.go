package command

import (
	"bufio"
	"errors"
	"fmt"
	"strings"

	"miniredis/internal/parser"
	"miniredis/internal/resp"
	"miniredis/internal/utils"
)

var commands = map[string]Command{
	"PING": PingCommand{},
	"ECHO": EchoCommand{},
}

type Command interface {
	Execute(args [][]byte) resp.RespValue
}

func Dispatch(r *bufio.Reader) (resp.RespValue, error) {
	values, err := parser.ParseArray(r)
	if err != nil {
		if errors.Is(err, resp.ErrSyntaxError) {
			return resp.ErrorData("syntax error"), nil
		}

		return nil, err
	}

	if len(values) == 0 {
		return resp.ErrorData("syntax error"), nil
	}

	command := values[0]
	cmd, exists := commands[strings.ToUpper(string(command))]
	if !exists {
		return resp.ErrorData(fmt.Sprintf("unknown command '%s'", string(command))), nil
	}

	return cmd.Execute(values[1:]), nil
}

type PingCommand struct{}

func (PingCommand) Execute(args [][]byte) resp.RespValue {
	if len(args) != 0 {
		return resp.ErrorData("wrong number of arguments for 'ping'")
	}

	return resp.SimpleStringData("PONG")
}

type EchoCommand struct{}

func (EchoCommand) Execute(args [][]byte) resp.RespValue {
	if len(args) != 1 {
		return resp.ErrorData("wrong number of arugments for 'echo'")
	}

	return resp.BulkStringData(args[0])
}

type SetCommand struct{}

func (SetCommand) Execute(args [][]byte) resp.RespValue {
	panic(utils.Todo("not yet implemented"))
}

type GetCommand struct{}

func (GetCommand) Execute(args [][]byte) resp.RespValue {
	panic(utils.Todo("not yet implemented"))
}

type DelCommand struct{}

func (DelCommand) Execute(args [][]byte) resp.RespValue {
	panic(utils.Todo("not yet implemented"))
}

type SelectCommand struct{}

func (SelectCommand) Execute(args [][]byte) resp.RespValue {
	panic(utils.Todo("not yet implemented"))
}

type QuitCommand struct{}

func (QuitCommand) Execute(args [][]byte) resp.RespValue {
	panic(utils.Todo("not yet implemented"))
}

type ExistsCommand struct{}

func (ExistsCommand) Execute(args [][]byte) resp.RespValue {
	panic(utils.Todo("not yet implemented"))
}
