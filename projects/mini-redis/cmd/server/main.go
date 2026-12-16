package main

import (
	"bufio"
	"errors"
	"io"
	"net"

	"miniredis/internal/command"
	"miniredis/internal/server"
	"miniredis/internal/utils"
)

func main() {
	server, err := server.New(server.DefaultConfig())
	if err != nil {
		panic(utils.Todo("dont know what to do yet"))
	}

	if err := server.ListenAndServe(handleConnection); err != nil {
		panic(err)
	}
}

func handleConnection(server *server.Server, conn net.Conn) {
	defer conn.Close()

	reader := bufio.NewReader(conn)
	for {
		output, closeConn, err := command.Dispatch(server, reader)
		if err != nil {
			if errors.Is(err, io.EOF) {
				return
			}

			return
		}

		if _, err := conn.Write(output); err != nil {
			return
		}

		if closeConn {
			return
		}
	}
}
