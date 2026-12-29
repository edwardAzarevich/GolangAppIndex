package account

import (
	"errors"
	"fmt"
	"math/rand/v2"
	"net/url"
	"time"
)

var letterRunes = []rune("abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ1234567890_-!№")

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

func (acc *account) OutputPassword() {
	fmt.Println(acc.login, acc.password, acc.url)
}

func (acc *account) generatePassword(n int) {
	res := make([]rune, n)
	for i := range res {
		res[i] = letterRunes[rand.IntN(len(letterRunes))]
	}
	acc.password = string(res)
}

func NewAccauntWithTimeStamp(login, password, urlString string) (*accountWithTimestamp, error) {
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
