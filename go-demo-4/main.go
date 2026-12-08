package main

import (
	"fmt"
	"math/rand/v2"
)

type account struct {
	login    string
	password string
	url      string
}

func main() {
	rand.IntN(10)
	login := promptData("")
	password := promptData("")
	url := promptData("")
	myAccount := account{
		login:    login,
		url:      url,
		password: password,
	}
	output(&myAccount)
}

func promptData(prompt string) string {
	fmt.Print(prompt)
	var res string
	fmt.Scan(&res)
	return res
}

func output(acc *account) {
	fmt.Println(acc.login, acc.password, acc.url)
}
