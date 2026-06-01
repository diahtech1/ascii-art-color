package main

import (
	"fmt"
	"log"
	"os"
	"strings"
)

func main() {
	arg := os.Args[1:]
	if len(arg) < 1 {
		fmt.Fprintln(os.Stderr, `
Error: invalid arguments

Usage:
go run . "hello" || ascii-art 
go run . --color=red "hello" || ascii-art-color

Examples:
go run . "Hello World"
go run . --color=blue "ASCII ART"`)
		os.Exit(2)
	}
	if len(arg) == 1 {
		result, err := asciiArt(strings.Join(arg, ""))
		if err != nil {
			log.Fatal(err)
		}
		fmt.Println(result)
	} else {
		if len(arg) == 2 {
			parts := strings.SplitN(strings.Join(arg, ""), "=", 2)
			if len(parts) != 2 || parts[0] != "--color" || parts[1] == "" {
				fmt.Fprintln(os.Stderr, `
Error: invalid arguments

Usage: go run . [OPTION] [STRING]
EX: go run . --color=<color> <substring to be colored> "something"`)
			} else {
				code := strings.TrimPrefix(arg[0], "--color=")
				result, err := asciiArt(arg[1])
				if err != nil {
					fmt.Fprintln(os.Stderr, err)
					os.Exit(1)
				}
				fmt.Println(colorize(code, result))
			}
		} else {
			if len(arg) == 3 {
				code := strings.TrimPrefix(arg[0], "--color=")
				result, err := asciiColor(code, arg[1], arg[2])
				if err != nil {
					log.Fatal(err)
				}
				fmt.Println(result)

			}
		}
	}
}
