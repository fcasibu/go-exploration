package server

import (
	"errors"
	"net"
	"sync"
)

type Config struct {
	Addr     net.TCPAddr // IPADDR:PORT, :PORT should bind to 0.0.0.0
	LogLevel string      // debug | verbose | notice | warning | nothing
}

type Server struct {
	// TODO(fcasibu): logger
	// TODO(fcasibu): concurrent requests to differnet keys?
	Mu sync.RWMutex
	// TODO(fcasibu): is this the correct way?
	Store map[string][]byte
	Addr  *net.TCPAddr

	CloseConn func()
}

func New(config Config) (*Server, error) {
	// TODO(fcasibu): validate config
	s := &Server{
		Store:     make(map[string][]byte),
		Addr:      &config.Addr,
		CloseConn: func() {},
	}

	return s, nil
}

func (s *Server) ListenAndServe(cb func(*Server, net.Conn)) error {
	listener, err := net.ListenTCP("tcp", s.Addr)
	if err != nil {
		return err
	}

	s.CloseConn = func() { err = errors.Join(err, listener.Close()) }
	defer func() { err = errors.Join(err, listener.Close()) }()

	for {
		conn, err := listener.Accept()
		if err != nil {
			if errors.Is(err, net.ErrClosed) {
				return nil
			}

			return err
		}

		go cb(s, conn)
	}
}

func DefaultConfig() Config {
	// TODO(fcasibu): parse configuration and flags
	return Config{
		Addr:     net.TCPAddr{IP: net.IPv4(127, 0, 0, 1), Port: 6379},
		LogLevel: "notice",
	}
}
