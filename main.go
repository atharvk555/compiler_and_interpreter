package main

import (
	"fmt"
	"os"
	"os/user"

	"github.com/atharvk555/compiler_and_interpreter/interpreter/repl"
)

func main() {
	user, err := user.Current()
	if err != nil {
		panic(err)
	}
	fmt.Printf("Hello %s! This is Monkey programming language!\n", user.Username)
	fmt.Printf("Feel Free to start writing Commands\n")
	repl.Start(os.Stdin, os.Stdout)
}
