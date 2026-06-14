package main

import (
	"bufio"
	"fmt"
	"os"
	"os/exec"
	"strings"
)

func log_fatal(err error) {
	fmt.Fprintln(os.Stderr, "Error reading input:", err)
	os.Exit(1)
}

func main() {

	// Function map is made in alphabetical order: REMEMBER to maintain said order
	var cmdFuncMap map[string]func(shell_args []string)
	cmdFuncMap = map[string]func(shell_args []string){
		"cd": func(shell_args []string) {
			err := os.Chdir(shell_args[0])
			if err != nil {
				fmt.Fprintln(fmt.Printf("cd: %s: No such file or directory\n", shell_args[0]))
			}
		},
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

	reader := bufio.NewReader(os.Stdin)
	for {
		// Basic declarations
		fmt.Print("$ ")
		command, err := reader.ReadString('\n')

		//Basic error handling
		if err != nil {
			log_fatal(err)
		}

		tokens := strings.Split(strings.TrimSpace(command), " ")
		cmd := tokens[0]
		shell_args := tokens[1:]

		if cmdFunc, ok := cmdFuncMap[cmd]; ok == true {
			cmdFunc(shell_args)
		} else {
			if path, _ := exec.LookPath(cmd); path != "" {
				cmd := exec.Command(cmd, shell_args...)
				cmd.Stdin = os.Stdin
				cmd.Stdout = os.Stdout
				cmd.Stderr = os.Stderr
				cmd.Run()
			} else {
				fmt.Println(cmd + ": command not found")
			}
		}

	}
}
