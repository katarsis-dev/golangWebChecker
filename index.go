package main

import (
	"bufio"
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"strings"
)

var scanner = bufio.NewScanner(os.Stdin)
var logo = `   ________  __________  ___  ____ _      ___  _____ 
  /  _/ __/ /  _/_  __/ / _ \/ __ \ | /| / / |/ /__ \
 _/ /_\ \  _/ /  / /   / // / /_/ / |/ |/ /    / /__/
/___/___/ /___/ /_/   /____/\____/|__/|__/_/|_/ (_)  
                                                     
`

func main() {
	clear()
	for i := 1; i > 0; i++ {
		fmt.Println(logo)
		fmt.Println("github : Zero / katarsis-dev")
		fmt.Println("press ctrl+c to stop program or type 'exit'")
		fmt.Print("Input Url : ")
		scanner.Scan()
		input_url := scanner.Text()
		clean_url := strings.TrimSpace(input_url)
		resp, _ := http.Get(clean_url)

		if string(input_url) == "exit" {
			os.Exit(0)
		} else {
			fmt.Println("response status :", resp.Status)
			isContinue()
		}
		clear()
	}
}

func isContinue() {
	fmt.Print("continue? (yes/no): ")
	scanner.Scan()
	try_again := scanner.Text()
	if try_again == "no" {
		os.Exit(0)
		clear()
	} else if try_again == "yes" {
		clear()
		main()
	} else {
		clear()
		fmt.Println("command not found,try again!")
		isContinue()
	}
}
func clear() {
	var cmd = exec.Command("cmd", "/c", "cls")

	cmd.Stdout = os.Stdout
	cmd.Run()
}
