package main

import (
	"bufio"
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"strings"

	"github.com/google/shlex"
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
			dir := shell_args[0]
			if strings.HasPrefix(dir, "~") {
				var env string
				if runtime.GOOS == "windows" {
					env = "USERPROFILE"
				} else {
					env = "HOME"
				}
				dir = os.Getenv(env) + dir[1:]
			}
			err := os.Chdir(dir)
			if err != nil {
				fmt.Println("cd:", shell_args[0]+":", "No such file or directory")
			}
		},
		"echo": func(shell_args []string) { fmt.Println(strings.Join(shell_args, " ")) },
		"exit": func(shell_args []string) { os.Exit(0) },
		"pwd":  func(shell_args []string) { pwd, _ := os.Getwd(); fmt.Println(pwd) },
		"type": func(shell_args []string) {
			if len(shell_args) == 1 {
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

	requiresArgs := map[string]bool{
		"cd":   true,
		"echo": false,
		"pwd":  false,
		"exit": false,
		"type": true,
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

		//tokens := strings.Split(strings.TrimSpace(command), " ")
		command = strings.TrimSpace(command)
		tokens, err := shlex.Split(command)

		if len(tokens[0]) == 0 {
			os.Exit(0)
		}

		cmd := tokens[0]
		shell_args := tokens[1:]

		if requiresArgs[cmd] && len(shell_args) == 0 {
			fmt.Println(cmd + ": missing argument")
			continue
		}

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
