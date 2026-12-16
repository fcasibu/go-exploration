package main

import (
	"bufio"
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
	// TODO(fcasibu): handle errors
	defer conn.Close()

	reader := bufio.NewReader(conn)
	output, err := command.Dispatch(server, reader)
	if err != nil {
		panic(err)
	}

	_, err = conn.Write(output)
	if err != nil {
		panic(err)
	}
}
