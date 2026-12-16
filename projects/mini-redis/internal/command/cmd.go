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
	Execute(srv *server.Server, args [][]byte) resp.RespValue
}

func Dispatch(srv *server.Server, r *bufio.Reader) (resp.RespValue, bool, error) {
	values, err := parser.ParseArray(r)
	if err != nil {
		if errors.Is(err, resp.ErrSyntaxError) {
			return resp.ErrorData("syntax error"), true, nil
		}

		return nil, false, err
	}

	if len(values) == 0 {
		return resp.ErrorData("syntax error"), false, nil
	}

	name := strings.ToUpper(string(values[0]))
	cmd, exists := commands[name]
	if !exists {
		return resp.ErrorData(fmt.Sprintf("unknown command '%s'", values[0])), false, nil
	}

	return cmd.Execute(srv, values[1:]), name == "QUIT", nil
}

type PingCommand struct{}

func (PingCommand) Execute(srv *server.Server, args [][]byte) resp.RespValue {
	if len(args) > 1 {
		return resp.ErrorData("wrong number of arguments for 'ping'")
	}

	if len(args) == 0 {
		return resp.SimpleStringData("PONG")
	}

	return resp.BulkStringData(args[0])
}

type EchoCommand struct{}

func (EchoCommand) Execute(srv *server.Server, args [][]byte) resp.RespValue {
	if len(args) != 1 {
		return resp.ErrorData("wrong number of arguments for 'echo'")
	}

	return resp.BulkStringData(args[0])
}

type SetCommand struct{}

func (SetCommand) Execute(srv *server.Server, args [][]byte) resp.RespValue {
	// TODO(fcasibu): options
	if len(args) < 2 {
		return resp.ErrorData("wrong number of arguments for 'set'")
	}

	// TODO(fcasibu): validate?
	key, value := args[0], args[1]

	srv.Mu.Lock()
	defer srv.Mu.Unlock()

	srv.Store[string(key)] = value
	return resp.Ok
}

type GetCommand struct{}

func (GetCommand) Execute(srv *server.Server, args [][]byte) resp.RespValue {
	if len(args) != 1 {
		return resp.ErrorData("wrong number of arguments for 'get'")
	}

	srv.Mu.RLock()
	defer srv.Mu.RUnlock()

	// TODO(fcasibu): wrong value type
	value, exists := srv.Store[string(args[0])]
	if !exists {
		return resp.NullBulkString
	}

	return resp.BulkStringData(value)
}

type DelCommand struct{}

func (DelCommand) Execute(srv *server.Server, args [][]byte) resp.RespValue {
	if len(args) < 1 {
		return resp.ErrorData("wrong number of arguments for 'del'")
	}

	srv.Mu.Lock()
	defer srv.Mu.Unlock()
	count := 0

	for _, k := range args {
		key := string(k)
		if _, exists := srv.Store[key]; !exists {
			continue
		}

		delete(srv.Store, key)
		count += 1
	}

	return resp.IntegerData(count)
}

type QuitCommand struct{}

func (QuitCommand) Execute(srv *server.Server, args [][]byte) resp.RespValue {
	return resp.Ok
}

type ExistsCommand struct{}

func (ExistsCommand) Execute(srv *server.Server, args [][]byte) resp.RespValue {
	if len(args) < 1 {
		return resp.ErrorData("wrong number of arguments for 'exists'")
	}

	srv.Mu.RLock()
	defer srv.Mu.RUnlock()
	count := 0

	for _, k := range args {
		key := string(k)
		if _, exists := srv.Store[key]; !exists {
			continue
		}

		count += 1
	}

	return resp.IntegerData(count)
}
