// Імітатор пристрою, що надсилає UDP-телеметрію: go run ./cmd/udpsender -msg "temp=21.5"
package main

import (
	"flag"
	"fmt"
	"net"
	"os"
	"time"
)

func main() {
	addr := flag.String("addr", "127.0.0.1:9001", "UDP-адреса сервера")
	msg := flag.String("msg", "temp=21.5", "текст телеметрії")
	count := flag.Int("count", 1, "кількість датаграм")
	interval := flag.Duration("interval", time.Second, "пауза між датаграмами")
	flag.Parse()

	conn, err := net.Dial("udp", *addr)
	if err != nil {
		fmt.Println("[ПОМИЛКА]", err)
		os.Exit(1)
	}
	defer conn.Close()

	for i := 1; i <= *count; i++ {
		if _, err := fmt.Fprintln(conn, *msg); err != nil {
			fmt.Println("[ПОМИЛКА]", err)
			os.Exit(1)
		}
		fmt.Printf("[ПРИСТРІЙ] Надіслано (%d/%d): %s\n", i, *count, *msg)
		if i < *count {
			time.Sleep(*interval)
		}
	}
}
