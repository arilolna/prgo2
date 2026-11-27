// Package gateway реалізує Device & Dispatcher Gateway:
// TCP-сервер команд, реєстр клієнтів із broadcast, UDP-телеметрію та Graceful Shutdown.
package gateway

import (
	"fmt"
	"io"
	"net"
	"os"
	"sync"
)

// Server — шлюз диспетчеризації команд і прийому телеметрії.
type Server struct {
	cfg Config
	out io.Writer

	mu      sync.RWMutex // захищає clients
	clients map[net.Conn]*Client

	tcpListener net.Listener
	udpConn     net.PacketConn

	wg           sync.WaitGroup // усі службові горутини сервера
	quit         chan struct{}  // закривається на початку Shutdown
	shutdownOnce sync.Once
}

// NewServer створює сервер (сокети ще не відкриті — див. Start).
func NewServer(cfg Config) *Server {
	out := cfg.Log
	if out == nil {
		out = os.Stdout
	}
	return &Server{
		cfg:     cfg,
		out:     out,
		clients: make(map[net.Conn]*Client),
		quit:    make(chan struct{}),
	}
}

func (s *Server) logf(format string, args ...any) {
	fmt.Fprintf(s.out, format, args...)
}

// Start відкриває TCP- та UDP-сокети й запускає обслуговуючі горутини.
func (s *Server) Start() error {
	var err error

	s.tcpListener, err = net.Listen("tcp", s.cfg.TCPAddr)
	if err != nil {
		return fmt.Errorf("не вдалося відкрити TCP-сокет: %w", err)
	}
	s.logf("[СЕРВЕР] TCP-слухач успішно відкрито на %s\n", s.tcpListener.Addr())

	s.udpConn, err = net.ListenPacket("udp", s.cfg.UDPAddr)
	if err != nil {
		s.tcpListener.Close()
		return fmt.Errorf("не вдалося відкрити UDP-сокет: %w", err)
	}
	s.logf("[СЕРВЕР] UDP-слухач телеметрії відкрито на %s\n", s.udpConn.LocalAddr())

	s.wg.Add(2)
	go s.acceptTCPConnections()
	go s.listenUDPTelemetry()
	return nil
}

// TCPAddr — фактична адреса TCP-слухача (корисно, коли порт задано як :0).
func (s *Server) TCPAddr() net.Addr { return s.tcpListener.Addr() }

// UDPAddr — фактична адреса UDP-сокета.
func (s *Server) UDPAddr() net.Addr { return s.udpConn.LocalAddr() }

// acceptTCPConnections приймає підключення; кожен клієнт обслуговується в окремій горутині.
func (s *Server) acceptTCPConnections() {
	defer s.wg.Done()

	for {
		conn, err := s.tcpListener.Accept()
		if err != nil {
			select {
			case <-s.quit:
				return
			default:
				s.logf("[ПОМИЛКА] Помилка прийняття з'єднання: %v\n", err)
				continue
			}
		}

		s.wg.Add(1)
		go s.handleClient(conn)
	}
}

// Shutdown виконує Graceful Shutdown: сповіщає клієнтів, закриває сокети
// й чекає завершення всіх горутин. Повторні виклики безпечні (нічого не роблять).
func (s *Server) Shutdown() {
	s.shutdownOnce.Do(func() {
		close(s.quit)

		s.mu.Lock()
		count := len(s.clients)
		for _, client := range s.clients {
			client.Send("[СИСТЕМА]: SERVER_SHUTTING_DOWN\n")
			client.conn.Close()
		}
		s.clients = make(map[net.Conn]*Client)
		s.mu.Unlock()

		if s.tcpListener != nil {
			s.tcpListener.Close()
		}
		if s.udpConn != nil {
			s.udpConn.Close()
		}

		s.wg.Wait()

		s.logf("[СЕРВЕР] Сповіщено активних клієнтів: %d. З'єднання безпечно закриті.\n", count)
		s.logf("[СЕРВЕР] Роботу сервера успішно завершено.\n")
	})
}
