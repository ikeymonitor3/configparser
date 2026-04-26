// example/main.go
package main

import (
	"configparser"
	"errors"
	"fmt"
)

func main() {
	src := "# database\nport=5432\nhost=localhost\nport=3306"

	cfg, err := configparser.ParseConfig(src)
	if err != nil {
		if errors.Is(err, configparser.ErrDuplicateKey) {
			fmt.Println("Дублирующийся ключ!")
		}

		var pe *configparser.ParseError
		if errors.As(err, &pe) {
			fmt.Printf("Строка %d, ключ %q: %s\n", pe.Line, pe.Key, pe.Msg)
		}
		return
	}

	port, err := configparser.GetInt(cfg, "port")
	if err != nil {
		fmt.Println("Ошибка при чтении порта:", err)
		return
	}

	fmt.Printf("Конфиг: %+v\n", cfg)
	fmt.Printf("Порт: %d\n", port)
}
