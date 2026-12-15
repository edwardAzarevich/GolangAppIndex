package main

import (
	"errors"
	"fmt"
	"math/rand/v2"
	"net/url"
	"time"
)

type account struct {
	login    string
	password string
	url      string
}

type accountWithTimestamp struct {
	createdAt time.Time
	updateAt  time.Time
	account
}

func (acc *account) outputPassword() {
	fmt.Println(acc.login, acc.password, acc.url)
}

func (acc *account) generatePassword(n int) {
	res := make([]rune, n)
	for i := range res {
		res[i] = letterRunes[rand.IntN(len(letterRunes))]
	}
	acc.password = string(res)
}

func newAccauntWithTimeStamp(login, password, urlString string) (*accountWithTimestamp, error) {
	if login == "" {
		return nil, errors.New("Invalid LODIN")
	}
	_, err := url.ParseRequestURI(urlString)
	if err != nil {
		return nil, errors.New("Invalid URL")
	}
	NewAcc := &accountWithTimestamp{
		createdAt: time.Now(),
		updateAt:  time.Now(),
		account: account{
			url:      urlString,
			login:    login,
			password: password,
		},
	}
	if NewAcc.password == "" {
		NewAcc.generatePassword(12)
	}
	return NewAcc, nil
}

// func newAccaunt(login, password, urlString string) (*account, error) {
// 	if login == "" {
// 		return nil, errors.New("Invalid LODIN")
// 	}
// 	_, err := url.ParseRequestURI(urlString)
// 	if err != nil {
// 		return nil, errors.New("Invalid URL")
// 	}
// 	NewAcc := &account{
// 		url:      urlString,
// 		login:    login,
// 		password: password,
// 	}
// 	if NewAcc.password == "" {
// 		NewAcc.generatePassword(12)
// 	}
// 	return NewAcc, nil
// }

var letterRunes = []rune("abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ1234567890_-!№")

func main() {
	fmt.Println((rand.IntN(10)))
	login := promptData("Input login")
	password := promptData("Input password")
	url := promptData("Input URL")
	myAccount, error := newAccauntWithTimeStamp(login, password, url)
	if error != nil {
		fmt.Println("Invalid format URL or LOGIN")
		return
	}
	fmt.Println(error)
	myAccount.generatePassword(12)
	myAccount.outputPassword()
	fmt.Println(myAccount)
}

func promptData(prompt string) string {
	fmt.Print(prompt)
	var res string
	fmt.Scanln(&res)
	return res
}
