package main

import (
	"flag"
	"fmt"
	"os"
	"time"

	"github.com/beevik/ntp"
)

func main() {
	// Флаг -server позволяет указать кастомный NTP-сервер.
	// По умолчанию используется общий пул.
	server := flag.String("server", "pool.ntp.org", "NTP server hostname")

	// Флаг -timeout определяет время ожидания ответа от сервера.
	timeout := flag.Duration("timeout", 3*time.Second, "query timeout")
	flag.Parse()

	// Настройки запроса
	opts := ntp.QueryOptions{
		Timeout: *timeout,
	}

	// Делаем запрос
	resp, err := ntp.QueryWithOptions(*server, opts)
	if err != nil {
		// Ошибку печатаем строго в STDERR
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	// Получаем скорректированное время из ответа
	ntpTime := resp.Time

	// Печатаем время в формате RFC3339Nano
	fmt.Println(ntpTime.Format(time.RFC3339Nano))
}
