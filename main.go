package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func main() {
	scanner := bufio.NewScanner(os.Stdin)
	userInput := ""
	for {
		fmt.Print("Pokedex > ")
		userInput = ""
		scanner.Scan()
		userInput = strings.ToLower(scanner.Text())
		fmt.Printf(fmt.Sprintf("Your command was: %s\n", strings.Fields(userInput)[0]))
	}
}
