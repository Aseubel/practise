package main

import (
	"errors"
	"math/rand"
	"time"
)

// 定义一个自定义错误类型
type AuthenticationError struct {
	Msg string
}

func (e *AuthenticationError) Error() string {
	return e.Msg
}

type AuthorizationError struct {
	Msg string
}

func (e *AuthorizationError) Error() string {
	return e.Msg
}

func GetOneError(errs ...error) error {
	if len(errs) == 0 {
		return nil
	}
	// 设置随机数种子
	rng := rand.New(rand.NewSource(time.Now().UnixNano()))
	// 生成一个随机索引
	randomIndex := rng.Intn(len(errs))
	return errs[randomIndex]
}

func main() {
	// 产生一个自定义错误
	err1 := AuthenticationError{Msg: "Authentication failed"}
	// 产生另一个自定义错误
	err2 := AuthorizationError{Msg: "Authorization failed"}
	// 产生一个未知错误
	err3 := errors.New("Unknown error")
	// 选择性的处理错误
	err := GetOneError(&err1, &err2, err3)
	var authenticationError *AuthenticationError
	var authorizationError *AuthorizationError
	switch {
	case errors.As(err, &authenticationError):
		println("Authentication error:", err.(*AuthenticationError).Msg)
	case errors.As(err, &authorizationError):
		println("Authorization error:", err.(*AuthorizationError).Msg)
	default:
		println("Unknown error:", err.Error())
	}
}
