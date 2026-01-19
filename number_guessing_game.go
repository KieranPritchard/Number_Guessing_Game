package main

import(
	"fmt"
	"math/rand"
)

// Main function
func main() {
	// Variable to create and store random number
	randomNum := rand.Intn(25-1) + 1
	// Variable to store the user number
	var userNum int

	// Infinite game loop
	for {
		// Allows the user to take input
		fmt.Print("Enter your number: ")
		fmt.Scanln(&userNum)

		// Checks if the random number is the same as the users chocie
		if randomNum == userNum{
			// Breaks the loop
			break
		}
	}
}