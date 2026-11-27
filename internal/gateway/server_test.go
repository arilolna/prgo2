package gateway

import (
	"bufio"
	"errors"
	"io"
	"net"
	"strings"
	"testing"
	"time"
)

func startServer(t *testing.T) *Server {
	t.Helper()
	srv := NewServer(Config{TCPAddr: "127.0.0.1:0", UDPAddr: "127.0.0.1:0", Log: io.Discard})
	if err := srv.Start(); err != nil {
		t.Fatalf("Start: %v", err)
	}
	t.Cleanup(srv.Shutdown)
	return srv
}

type testClient struct {
	conn net.Conn
	r    *bufio.Reader
}

func (c *testClient) readLine(t *testing.T) string {
	t.Helper()
	c.conn.SetReadDeadline(time.Now().Add(2 * time.Second))
	line, err := c.r.ReadString('\n')
	if err != nil {
		t.Fatalf("читання рядка: %v", err)
	}
	return strings.TrimSpace(line)
}

func (c *testClient) send(t *testing.T, s string) {
	t.Helper()
	if _, err := c.conn.Write([]byte(s + "\n")); err != nil {
		t.Fatalf("запис: %v", err)
	}
}

// connect підключає клієнта й вичитує привітання (після нього клієнт точно зареєстрований).
func connect(t *testing.T, srv *Server) *testClient {
	t.Helper()
	conn, err := net.Dial("tcp", srv.TCPAddr().String())
	if err != nil {
		t.Fatalf("Dial: %v", err)
	}
	t.Cleanup(func() { conn.Close() })
	c := &testClient{conn: conn, r: bufio.NewReader(conn)}
	if got := c.readLine(t); !strings.Contains(got, "Ласкаво просимо") {
		t.Fatalf("очікувалось привітання, отримано %q", got)
	}
	return c
}

func TestEchoAndTime(t *testing.T) {
	c := connect(t, startServer(t))

	c.send(t, "echo привіт світ")
	if got := c.readLine(t); got != "[ECHO]: привіт світ" {
		t.Fatalf("ECHO: %q", got)
	}

	c.send(t, "TIME")
	got := c.readLine(t)
	if !strings.HasPrefix(got, "[TIME]: ") {
		t.Fatalf("TIME: %q", got)
	}
	if _, err := time.Parse(time.RFC3339, strings.TrimPrefix(got, "[TIME]: ")); err != nil {
		t.Fatalf("час не у форматі RFC3339: %v", err)
	}
}

func TestUnknownAndEmptyBroadcast(t *testing.T) {
	c := connect(t, startServer(t))

	c.send(t, "FLY")
	if got := c.readLine(t); !strings.Contains(got, "Невідома команда") {
		t.Fatalf("очікувалась помилка невідомої команди, отримано %q", got)
	}

	c.send(t, "BROADCAST")
	if got := c.readLine(t); !strings.Contains(got, "не може бути порожнім") {
		t.Fatalf("очікувалась помилка порожнього повідомлення, отримано %q", got)
	}
}

func TestQuitClosesConnection(t *testing.T) {
	c := connect(t, startServer(t))

	c.send(t, "QUIT")
	if got := c.readLine(t); !strings.Contains(got, "До побачення") {
		t.Fatalf("QUIT: %q", got)
	}
	c.conn.SetReadDeadline(time.Now().Add(2 * time.Second))
	if _, err := c.r.ReadString('\n'); !errors.Is(err, io.EOF) {
		t.Fatalf("очікувалось закриття з'єднання (EOF), отримано %v", err)
	}
}

func TestBroadcastReachesOthersNotSender(t *testing.T) {
	srv := startServer(t)
	a := connect(t, srv)
	b := connect(t, srv)

	// A отримує системне повідомлення про підключення B
	if got := a.readLine(t); !strings.Contains(got, "Підключився новий клієнт") {
		t.Fatalf("A: %q", got)
	}

	b.send(t, "BROADCAST всім привіт")
	if got := a.readLine(t); !strings.HasSuffix(got, "]: всім привіт") || !strings.HasPrefix(got, "[СПОВІЩЕННЯ від ") {
		t.Fatalf("A мав отримати розсилку, отримано %q", got)
	}

	// відправник свого повідомлення не отримує
	b.conn.SetReadDeadline(time.Now().Add(300 * time.Millisecond))
	_, err := b.r.ReadString('\n')
	var ne net.Error
	if !errors.As(err, &ne) || !ne.Timeout() {
		t.Fatalf("B не мав нічого отримати, err=%v", err)
	}
}

func TestUDPTelemetryIsRelayedToTCPClients(t *testing.T) {
	srv := startServer(t)
	c := connect(t, srv)

	udp, err := net.Dial("udp", srv.UDPAddr().String())
	if err != nil {
		t.Fatal(err)
	}
	defer udp.Close()
	if _, err := udp.Write([]byte("temp=21.5\n")); err != nil {
		t.Fatal(err)
	}

	got := c.readLine(t)
	if !strings.HasPrefix(got, "[TELEMETRY from ") || !strings.HasSuffix(got, "]: temp=21.5") {
		t.Fatalf("телеметрія: %q", got)
	}
}

func TestGracefulShutdownNotifiesClients(t *testing.T) {
	srv := startServer(t)
	c := connect(t, srv)

	done := make(chan struct{})
	go func() { srv.Shutdown(); close(done) }()

	if got := c.readLine(t); !strings.Contains(got, "SERVER_SHUTTING_DOWN") {
		t.Fatalf("очікувалось сповіщення про завершення, отримано %q", got)
	}
	select {
	case <-done:
	case <-time.After(3 * time.Second):
		t.Fatal("Shutdown не завершився вчасно")
	}

	// порт звільнено
	if _, err := net.DialTimeout("tcp", srv.TCPAddr().String(), 300*time.Millisecond); err == nil {
		t.Fatal("після Shutdown сервер не має приймати підключення")
	}
	srv.Shutdown() // повторний виклик безпечний
}

