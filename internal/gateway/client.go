package gateway

import (
	"bufio"
	"fmt"
	"io"
	"net"
	"strings"
)

// Client — підключений TCP-клієнт.
type Client struct {
	conn net.Conn
	addr string
}

// Send записує повідомлення клієнту (net.Conn безпечний для одночасних Write).
func (c *Client) Send(msg string) {
	_, _ = c.conn.Write([]byte(msg))
}

// handleClient обслуговує одне підключення: реєстрація → цикл команд → зняття з реєстру.
func (s *Server) handleClient(conn net.Conn) {
	defer s.wg.Done()

	client := &Client{conn: conn, addr: conn.RemoteAddr().String()}

	if !s.registerClient(client) {
		conn.Close() // сервер уже завершує роботу
		return
	}
	defer func() {
		s.unregisterClient(client)
		conn.Close()
	}()

	client.Send("[СЕРВЕР] Ласкаво просимо до мережевого сервісу диспетчеризації!\n")

	reader := bufio.NewReader(conn)
	for {
		line, err := reader.ReadString('\n')
		if err != nil {
			if err != io.EOF {
				select {
				case <-s.quit: // очікувана помилка під час Shutdown
				default:
					s.logf("[ПОМИЛКА] Читання від %s: %v\n", client.addr, err)
				}
			}
			return
		}

		raw := strings.TrimSpace(line)
		if raw == "" {
			continue
		}

		parts := strings.SplitN(raw, " ", 2)
		cmd := strings.ToUpper(parts[0])
		arg := ""
		if len(parts) > 1 {
			arg = parts[1]
		}

		if closeConn := s.execute(client, cmd, arg); closeConn {
			return
		}
	}
}

// helper для форматованої відправки
func (c *Client) Sendf(format string, args ...any) {
	c.Send(fmt.Sprintf(format, args...))
}
