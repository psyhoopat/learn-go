package main

import "fmt"

func main() {
	score := 1
	fmt.Println("Вывод", score)

	score += 1
	score++
	fmt.Println("Вывод", score)

	var a int = 2
	var b string = "Hello world"
	var c float64 = 3.3

	fmt.Println(a, b, c)

	if a > 1 {
		fmt.Println("a > 1")
	} else if c == 3.3 {
		fmt.Println("c == 3.3")
	} else {
		fmt.Println("Break")
	}

	for i := 0; i > 3; i++ {
		fmt.Println(i)
	}

	for i := range a {
		fmt.Println(i)
	}

	fmt.Println("Start loop")
	for {
		if a == 4 {
			break
		}

		fmt.Println(a)
		a++
	}

	number := 10

	pointer := &number // pointer - указатель

	fmt.Println(pointer) // address RAM
	foo(pointer)
	fmt.Println(number + 1)
}

func foo(n *int) {
	fmt.Println(*n) // разименовать указатель
	*n = 10
}
