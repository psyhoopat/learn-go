package main

import "fmt"

type User struct {
	Name   string
	Rating float64
}

func (u User) Greeting() {
	u.Rating = 4
	fmt.Println(u.Rating)
}

func main() {
	user := User{
		Name:   "Misha",
		Rating: 5.5,
	}

	fmt.Println(user)
	user.Rating = 3.5
	fmt.Println(user)

	user.Greeting()
	fmt.Println(user)
}
