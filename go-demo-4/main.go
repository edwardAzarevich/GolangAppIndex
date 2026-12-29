package main

import (
	"demo/password/account"
	"demo/password/files"
	"fmt"
	"math/rand/v2"
)

func main() {
	files.ReadFile()
	files.WriteFile("Hello! New massage", "file.txt")
	fmt.Println((rand.IntN(10)))
	login := promptData("Input login")
	password := promptData("Input password")
	url := promptData("Input URL")
	myAccount, error := account.NewAccauntWithTimeStamp(login, password, url)
	if error != nil {
		fmt.Println("Invalid format URL or LOGIN")
		return
	}
	fmt.Println(error)
	myAccount.OutputPassword()
	fmt.Println(myAccount)
}

func promptData(prompt string) string {
	fmt.Print(prompt)
	var res string
	fmt.Scanln(&res)
	return res
}
