package main

import "errors"

type MyError string

func (e MyError) Error() string {
	return string(e)
}

func foo() error {
	return errors.New("Some error occurred")
}

func main() {
	if err := foo(); err != nil {
		panic("Aaaha!")
	}
}
