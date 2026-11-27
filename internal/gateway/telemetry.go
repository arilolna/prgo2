package gateway

import "strings"

// listenUDPTelemetry приймає датаграми від пристроїв і ретранслює їх усім TCP-клієнтам.
func (s *Server) listenUDPTelemetry() {
	defer s.wg.Done()

	buf := make([]byte, 2048)
	for {
		n, addr, err := s.udpConn.ReadFrom(buf)
		if err != nil {
			select {
			case <-s.quit:
				return
			default:
				s.logf("[ПОМИЛКА] Читання UDP: %v\n", err)
				continue
			}
		}

		data := strings.TrimSpace(string(buf[:n]))
		s.logf("[UDP ТЕЛЕМЕТРІЯ] Отримано %d байт від %s -> %q\n", n, addr, data)

		s.broadcastMessage(nil, "[TELEMETRY from "+addr.String()+"]: "+data+"\n")
	}
}
