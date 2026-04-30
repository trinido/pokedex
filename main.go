package main

import (
	"os"
	"fmt"
	"bufio"
)

func main() {

	scanner := bufio.NewScanner(os.Stdin)

	for {
		fmt.Print("Pokedex > ")
		scanner.Scan()
		
		if err := scanner.Err(); err != nil {
			fmt.Fprintln(os.Stderr, "reading standard input:", err)
		}

		response := cleanInput(scanner.Text())
		fmt.Println("Your command was:", response[0])
	}

}