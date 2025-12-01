package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func main() {
	scanner := bufio.NewScanner(os.Stdin)

	for {
		fmt.Println("Введите команду: ")

		if ok := scanner.Scan(); !ok {
			fmt.Println("Ошибка ввода!")
			return
		}

		text := scanner.Text()

		fields := strings.Fields(text)

		if len(fields) == 0 {
			fmt.Println("Вы ничего не ввели")
		}

		cmd := fields[0]

		if cmd == "выйти" {
			fmt.Println("До скорого!")
			return
		}

		switch cmd {
		case "добавить":
			str := listProduct(fields)

			fmt.Println("Вы хотите добавить:", str)
		case "удалить":
			str := listProduct(fields)

			fmt.Println("Вы хотите удалить", str)
		case "help":
			fmt.Println("Команда добавить {что нужно добавить}")
			fmt.Println("")
		default:
			fmt.Println("Вы ввели неизвестную команду")
		}
	}
}

func listProduct(fields []string) string {
	str := ""
	for i := 1; i < len(fields); i++ {
		str += fields[i]

		if i != len(fields)-1 {
			str += " "
		}
	}

	return str
}
