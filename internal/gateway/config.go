package gateway

import "io"

// Адреси за замовчуванням.
const (
	DefaultTCPAddr = ":9000" // команди від клієнтів
	DefaultUDPAddr = ":9001" // телеметрія від пристроїв
)

// Config — параметри запуску сервера.
type Config struct {
	TCPAddr string
	UDPAddr string
	// Log — куди писати службові повідомлення (nil → os.Stdout).
	Log io.Writer
}

// DefaultConfig повертає конфігурацію з портами 9000 (TCP) та 9001 (UDP).
func DefaultConfig() Config {
	return Config{TCPAddr: DefaultTCPAddr, UDPAddr: DefaultUDPAddr}
}
