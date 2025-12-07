package main

import (
	"bufio"
	"fmt"
	"os"
)

func main() {
	for {
		fmt.Print("$ ")
		command, err := bufio.NewReader(os.Stdin).ReadString('\n')

		if err != nil {
			panic(err)
		}

		if (command[:len(command)-1]) == "exit" {
			break
		}

		fmt.Println(command[:len(command)-1] + ": command not found")
	}
}
