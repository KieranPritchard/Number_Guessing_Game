package main

import(
	"fmt"
	"math/rand"
	"slices"
	"time"
)

// Main function
func main() {
	// Seeds the randomness
	rand.Seed(time.Now().UnixNano())

	// Variable to create and store random number
	randomNum := rand.Intn(25) + 1
	// Variable to store the user number
	var userNum int
	// Variable to track trys
	var trys int = 0
	// Empty arrary to store user numbers
	var userNums = []int{}

	// Infinite game loop
	for {
		// Allows the user to take input
		fmt.Print("Enter your number: ")
		fmt.Scanln(&userNum)

		// Checks for it the input appears in the userNums arrary
		if slices.Contains(userNums, userNum){
			// continues to the next iteration
			continue
		}

		// Checks if the random number is the same as the users chocie
		if randomNum == userNum{
			// Breaks the loop
			break
		} else{
			// Adds one to the trys variable
			trys++
			// adds numbers to user nums variable
			userNums = append(userNums, userNum)
		}
	}

	// Outputs the number and the number of trys guessing
	fmt.Println("Random number is:", randomNum)
	fmt.Println("Trys:", trys)
}