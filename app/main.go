package main

import (
	"bufio"
	"fmt"
	"os"
	"slices"
	"strings"
)

func main() {

	reader := bufio.NewReader(os.Stdin)
	builtins := []string{"exit", "type", "echo"}
	for {
		// Basic declarations
		fmt.Print("$ ")
		command, err := reader.ReadString('\n')

		//Basic error handling
		if err != nil {
			fmt.Fprintln(os.Stderr, "Error reading input:", err)
			os.Exit(1)
		}

		//Built in commands
		command = strings.TrimSpace(command)
		tokens := strings.Split(command, " ")

		if command == "exit" {
			break
		} else if strings.HasPrefix(command, "echo ") {
			fmt.Println(command[5:])
		} else if strings.HasPrefix(command, "type ") && slices.Contains(builtins, tokens[1]) {
			fmt.Println(tokens[1] + " is a shell builtin")
		} else if strings.HasPrefix(command, "type") {
			fmt.Println(tokens[1] + ": not found")
		} else {
			fmt.Println(command + ": command not found")
		}

	}
}
