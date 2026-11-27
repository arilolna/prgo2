// Запуск шлюзу: go run ./cmd/server
package main

import (
	"flag"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"gateway/internal/gateway"
)

func main() {
	cfg := gateway.DefaultConfig()
	flag.StringVar(&cfg.TCPAddr, "tcp", cfg.TCPAddr, "адреса TCP-слухача (команди)")
	flag.StringVar(&cfg.UDPAddr, "udp", cfg.UDPAddr, "адреса UDP-слухача (телеметрія)")
	flag.Parse()

	fmt.Printf("=== Мережевий сервіс диспетчеризації (TCP: %s, UDP: %s) ===\n", cfg.TCPAddr, cfg.UDPAddr)

	srv := gateway.NewServer(cfg)
	if err := srv.Start(); err != nil {
		fmt.Printf("[ПОМИЛКА] %v\n", err)
		os.Exit(1)
	}

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)
	<-sigChan

	fmt.Println("\n[СЕРВЕР] Отримано сигнал завершення роботи. Запуск Graceful Shutdown...")
	srv.Shutdown()
}
