package main

import (
	"bufio"
	"fmt"
	"os"
	"os/exec"
	"slices"
	"strings"
)

func log_fatal(err error){
	fmt.Fprintln(os.Stderr, "Error reading input:", err)
	os.Exit(1)
}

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
		cmd := tokens[0]
		args := tokens[1:]

		switch cmd {
		case "exit":
			os.Exit(0)
		case "echo":
			fmt.Println(strings.Join(args, " "))
		case "type":
			if slices.Contains(builtins, args[0]) {
				fmt.Println(args[0] + " is a shell builtin")
			} else if path, _ := exec.LookPath(args[0]); path != "" {
				fmt.Println(args[0] + " is " + path)
			} else {
				fmt.Println(args[0] + ": not found")
			}
		case:"pwd":
		default:
			if _, err := exec.LookPath(cmd); err == nil {
				path_cmd := exec.Command(tokens[0], tokens[1:]...)
				path_cmd.Stdout = os.Stdout
				path_cmd.Stderr = os.Stderr
				path_cmd.Run()
			} else {
				fmt.Println(cmd + ": command not found")
			}

		}
	}
}
