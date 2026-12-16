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

type handler func(srv *server.Server, args [][]byte) resp.RespValue

var commands = map[string]handler{
	"PING":   ping,
	"ECHO":   echo,
	"SET":    set,
	"GET":    get,
	"DEL":    del,
	"QUIT":   quit,
	"EXISTS": exists,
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
	cmd, ok := commands[name]
	if !ok {
		return resp.ErrorData(fmt.Sprintf("unknown command '%s'", values[0])), false, nil
	}

	return cmd(srv, values[1:]), name == "QUIT", nil
}

func ping(srv *server.Server, args [][]byte) resp.RespValue {
	if len(args) > 1 {
		return resp.ErrorData("wrong number of arguments for 'ping'")
	}

	if len(args) == 0 {
		return resp.SimpleStringData("PONG")
	}

	return resp.BulkStringData(args[0])
}

func echo(srv *server.Server, args [][]byte) resp.RespValue {
	if len(args) != 1 {
		return resp.ErrorData("wrong number of arguments for 'echo'")
	}

	return resp.BulkStringData(args[0])
}

func set(srv *server.Server, args [][]byte) resp.RespValue {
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

func get(srv *server.Server, args [][]byte) resp.RespValue {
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

func del(srv *server.Server, args [][]byte) resp.RespValue {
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

func quit(*server.Server, [][]byte) resp.RespValue {
	return resp.Ok
}

func exists(srv *server.Server, args [][]byte) resp.RespValue {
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
