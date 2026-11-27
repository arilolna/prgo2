// Консольний TCP-клієнт: go run ./cmd/client
package main

import (
	"bufio"
	"flag"
	"fmt"
	"net"
	"os"
)

func main() {
	addr := flag.String("addr", "127.0.0.1:9000", "адреса сервера")
	flag.Parse()

	conn, err := net.Dial("tcp", *addr)
	if err != nil {
		fmt.Println("[ПОМИЛКА] Не вдалося підключитися до сервера:", err)
		os.Exit(1)
	}
	defer conn.Close()

	fmt.Println("[КЛІЄНТ] Успішно підключено до сервера. Вводьте команди:")

	// Вивід усього, що надсилає сервер; завершується, коли сервер закриє з'єднання.
	done := make(chan struct{})
	go func() {
		defer close(done)
		scanner := bufio.NewScanner(conn)
		for scanner.Scan() {
			fmt.Println(scanner.Text())
		}
	}()

	// Введення користувача; при завершенні вводу (Ctrl+D / Ctrl+Z) закриваємо з'єднання.
	go func() {
		scanner := bufio.NewScanner(os.Stdin)
		for scanner.Scan() {
			fmt.Fprintln(conn, scanner.Text())
		}
		conn.Close()
	}()

	<-done
}
