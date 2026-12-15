package main

import (
	"bufio"
	"net"
	"sync"

	"miniredis/internal/parser"
	"miniredis/internal/utils"
)

type Config struct {
	Addr     net.TCPAddr // IPADDR:PORT, :PORT should bind to 0.0.0.0
	LogLevel string      // debug | verbose | notice | warning | nothing
}

type server struct {
	// TODO(fcasibu): logger
	mu    sync.RWMutex
	store map[string][]byte
	addr  *net.TCPAddr
}

func new(config Config) (*server, error) {
	// TODO(fcasibu): validate config
	s := &server{
		store: make(map[string][]byte),
		addr:  &config.Addr,
	}

	return s, nil
}

func (s *server) listenAndServe() error {
	listener, err := net.ListenTCP("tcp", s.addr)
	if err != nil {
		return err
	}
	defer listener.Close()

	for {
		conn, err := listener.Accept()
		if err != nil {
			return err
		}

		go handleConnection(conn)
	}
}

func main() {
	server, err := new(config())
	if err != nil {
		panic(utils.Todo("dont know what to do yet"))
	}

	if err := server.listenAndServe(); err != nil {
		panic(err)
	}
}

func config() Config {
	// TODO(fcasibu): parse configuration and flags
	return Config{
		Addr:     net.TCPAddr{IP: net.IPv4(127, 0, 0, 1), Port: 6379},
		LogLevel: "notice",
	}
}

func handleConnection(conn net.Conn) {
	// TODO(fcasibu): handle errors
	defer conn.Close()

	reader := bufio.NewReader(conn)
	output, err := parseMessage(reader)
	if err != nil {
		panic(err)
	}

	_, err = conn.Write(output)
	if err != nil {
		panic(err)
	}
}

// "*1\r\n$4\r\nPING\r\n"
func parseMessage(r *bufio.Reader) ([]byte, error) {
	return parser.ParseArray(r)
}
