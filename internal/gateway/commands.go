package gateway

import "time"

const usage = "[ПОМИЛКА] Невідома команда. Доступні команди: ECHO <msg>, TIME, BROADCAST <msg>, CLOSE, QUIT"

// execute виконує команду клієнта. Повертає true, якщо з'єднання треба закрити.
func (s *Server) execute(c *Client, cmd, arg string) (closeConn bool) {
	switch cmd {
	case "ECHO":
		c.Sendf("[ECHO]: %s\n", arg)

	case "TIME":
		c.Sendf("[TIME]: %s\n", time.Now().Format(time.RFC3339))

	case "BROADCAST", "MSG":
		if arg == "" {
			c.Send("[ПОМИЛКА]: Повідомлення не може бути порожнім. Використання: BROADCAST <текст>\n")
			return false
		}
		s.broadcastMessage(c, "[СПОВІЩЕННЯ від "+c.addr+"]: "+arg+"\n")
		s.logf("[РОЗСИЛКА] Від %s -> %q\n", c.addr, arg)

	case "CLOSE", "QUIT":
		c.Send("[СЕРВЕР] До побачення!\n")
		return true

	default:
		c.Send(usage + "\n")
	}
	return false
}
