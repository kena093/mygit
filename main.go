package main

import "fmt"
import "flag"
import "os"

func initFunc() {
	fmt.Println("Hello, World!")
}

func exec() int {

	if len(os.Args) < 2 {
		fmt.Println("expecterd 'init' subcommand")
		return 1
	}

	switch os.Args[1] {
	case "init":
		icmd := flag.NewFlagSet("init", flag.ExitOnError)

		icmd.Parse(os.Args[2:])

		initFunc()
	default:
		fmt.Printf("unknown command: %s\n", os.Args[1])
		return 1
	}

	return 0
}

func main() {
	os.Exit(exec())
}
