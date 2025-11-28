package main

import (
	"errors"
	"net"
	"time"
)

type Server struct {
	Listener net.Listener
	cfg      *Config
}

func (s *Server) Start() {
	semaphore := make(chan struct{}, s.cfg.MaxConns)
	LogInfo("Serveur lancé sur : %s\n", s.Listener.Addr())
	for {
		client, err := s.Listener.Accept()
		semaphore <- struct{}{}
		if errors.Is(err, net.ErrClosed) {
			LogInfo("Serveur offline : %s\n", err)
			break
		} else if err != nil {
			LogError(err)
			continue
		}
		LogConn(client.RemoteAddr().String())
		go s.HandleConnexion(client, semaphore)
	}
}

func (s *Server) Stop() {
	s.Listener.Close()
	LogInfo("Serveur coupé\n")
}

func (s *Server) HandleConnexion(conn net.Conn, semaphore <-chan struct{}) {
	defer func() {
		// conn.Close()
		<-semaphore
	}()
	conn.SetDeadline(time.Now().Add(time.Duration(s.cfg.Timeout) * time.Second))
	buf := make([]byte, 1024)
	n, err := conn.Read(buf)
	if err != nil {
		LogError(err)
	} else {
		LogMsg(conn.RemoteAddr().String(), string(buf[:n]))
		conn.Write([]byte("Ok !\n"))
	}

}

func NewServer(cfg *Config) (*Server, error) {
	listener, err := net.Listen("tcp", net.JoinHostPort(cfg.Host, cfg.Port))
	if err != nil {
		return nil, err
	}
	return &Server{Listener: listener, cfg: cfg}, nil
}
