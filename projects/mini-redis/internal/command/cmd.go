package command

import (
	"bufio"
	"errors"
	"fmt"
	"strings"

	"miniredis/internal/parser"
	"miniredis/internal/resp"
	"miniredis/internal/server"
)

var commands = map[string]Command{
	"PING":   PingCommand{},
	"ECHO":   EchoCommand{},
	"SET":    SetCommand{},
	"GET":    GetCommand{},
	"DEL":    DelCommand{},
	"QUIT":   QuitCommand{},
	"EXISTS": ExistsCommand{},
}

type Command interface {
	Execute(server *server.Server, args [][]byte) resp.RespValue
}

func Dispatch(server *server.Server, r *bufio.Reader) (resp.RespValue, error) {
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

	return cmd.Execute(server, values[1:]), nil
}

type PingCommand struct{}

func (PingCommand) Execute(server *server.Server, args [][]byte) resp.RespValue {
	if len(args) != 0 {
		return resp.ErrorData("wrong number of arguments for 'ping'")
	}

	return resp.SimpleStringData("PONG")
}

type EchoCommand struct{}

func (EchoCommand) Execute(server *server.Server, args [][]byte) resp.RespValue {
	if len(args) != 1 {
		return resp.ErrorData("wrong number of arguments for 'echo'")
	}

	return resp.BulkStringData(args[0])
}

type SetCommand struct{}

func (SetCommand) Execute(server *server.Server, args [][]byte) resp.RespValue {
	// TODO(fcasibu): options
	if len(args) < 2 {
		return resp.ErrorData("wrong number of arguments for 'set'")
	}

	// TODO(fcasibu): validate?
	key, value := args[0], args[1]

	server.Mu.Lock()
	defer server.Mu.Unlock()

	server.Store[string(key)] = value
	return resp.Ok
}

type GetCommand struct{}

func (GetCommand) Execute(server *server.Server, args [][]byte) resp.RespValue {
	if len(args) < 1 {
		return resp.ErrorData("wrong number of arguments for 'get'")
	}

	server.Mu.RLock()
	defer server.Mu.RUnlock()

	// TODO(fcasibu): wrong value type
	value, exists := server.Store[string(args[0])]
	if !exists {
		return resp.NullBulkString
	}

	return resp.BulkStringData(value)
}

type DelCommand struct{}

func (DelCommand) Execute(server *server.Server, args [][]byte) resp.RespValue {
	if len(args) < 1 {
		return resp.ErrorData("wrong number of arguments for 'del'")
	}

	server.Mu.Lock()
	defer server.Mu.Unlock()
	count := 0

	for _, key := range args {
		key := string(key)
		if _, exists := server.Store[key]; !exists {
			continue
		}

		delete(server.Store, key)
		count += 1
	}

	return resp.IntegerData(count)
}

type QuitCommand struct{}

func (QuitCommand) Execute(server *server.Server, args [][]byte) resp.RespValue {
	server.CloseConn()
	return resp.Ok
}

type ExistsCommand struct{}

func (ExistsCommand) Execute(server *server.Server, args [][]byte) resp.RespValue {
	if len(args) < 1 {
		return resp.ErrorData("wrong number of arguments for 'exists'")
	}

	server.Mu.RLock()
	defer server.Mu.RUnlock()
	count := 0

	for _, key := range args {
		key := string(key)
		if _, exists := server.Store[key]; !exists {
			continue
		}

		count += 1
	}

	return resp.IntegerData(count)
}
