package gateway

// registerClient додає клієнта до реєстру та сповіщає інших.
// Повертає false, якщо сервер уже завершує роботу.
func (s *Server) registerClient(c *Client) bool {
	s.mu.Lock()
	select {
	case <-s.quit:
		s.mu.Unlock()
		return false
	default:
	}
	s.clients[c.conn] = c
	s.mu.Unlock()

	s.logf("[ПІДКЛЮЧЕННЯ] Новий клієнт підключився: %s\n", c.addr)
	s.broadcastMessage(c, "[СИСТЕМА] Підключився новий клієнт: "+c.addr+"\n")
	return true
}

// unregisterClient видаляє клієнта з реєстру та сповіщає інших.
func (s *Server) unregisterClient(c *Client) {
	s.mu.Lock()
	delete(s.clients, c.conn)
	s.mu.Unlock()

	s.logf("[ВІД'ЄДНАННЯ] Клієнт відключився: %s\n", c.addr)
	s.broadcastMessage(nil, "[СИСТЕМА] Клієнт "+c.addr+" залишив мережу\n")
}

// broadcastMessage розсилає повідомлення всім клієнтам, крім sender (nil — усім).
// Читання реєстру під RLock дозволяє кільком розсилкам іти одночасно.
func (s *Server) broadcastMessage(sender *Client, message string) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	for _, client := range s.clients {
		if sender != nil && client.conn == sender.conn {
			continue
		}
		client.Send(message)
	}
}
