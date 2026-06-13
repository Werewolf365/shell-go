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
		shell_args := tokens[1:]
	// Function map is made in alphabetical order: REMEMBER to maintain said order	
	var cmdFuncMap map[string]func(shell_args []string)
	cmdFuncMap = map[string]func(shell_args []string){
		"echo": func(shell_args []string) { fmt.Println(strings.Join(shell_args, " ")) },
		"exit": func(shell_args []string) { os.Exit(0) },
		"pwd":  func(shell_args []string) { pwd, _ := os.Getwd(); fmt.Println(pwd) },
		"type": func(shell_args []string) {
			if len(shell_args) == 0 {
				fmt.Println("type command needs argument")
			} else if len(shell_args) == 1 {
				if _, ok := cmdFuncMap[shell_args[0]]; ok {
					fmt.Println(shell_args[0] + " is a shell builtin")
				} else {
					if path, _ := exec.LookPath(shell_args[0]); path != "" {
						fmt.Println(shell_args[0] + " is " + path)
					} else {
						fmt.Println(shell_args[0] + ": not found")
					}
				}
			}
		},
	}

		}
	}
}
