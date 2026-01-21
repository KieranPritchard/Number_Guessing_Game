# Number_Guessing_Game

<div align="center">

<img alt="GitHub Created At" src="https://img.shields.io/github/created-at/KieranPritchard/Number_Guessing_Game">

<img alt="GitHub License" src="https://img.shields.io/github/license/KieranPritchard/Number_Guessing_Game">

<img alt="GitHub commit activity" src="https://img.shields.io/github/commit-activity/t/KieranPritchard/Number_Guessing_Game">

<img alt="GitHub last commit" src="https://img.shields.io/github/last-commit/KieranPritchard/Number_Guessing_Game">

<img alt="GitHub language count" src="https://img.shields.io/github/languages/count/KieranPritchard/Number_Guessing_Game">

<img alt="GitHub Repo stars" src="https://img.shields.io/github/stars/KieranPritchard/Number_Guessing_Game">

</div>

## Project Description

### Objective

To build a Go project that implements fundamental programming concepts: Loops, Random number generation (math/rand), User input handling, and Conditionals. This project served as a practical introduction to Go's syntax and type system.ese.

### Features

* Dynamic Randomization: Uses time.Now().UnixNano() to seed the random generator, ensuring a different target number every time the game is played.

* Duplicate Guess Detection: Utilizes the slices module to track previous guesses. If a user enters the same number twice, the game ignores the attempt and prompts again without penalizing the user's score.

* Infinite Game Loop: Employs a for loop that runs continuously until the correct number is identified, providing a seamless user experience.

* Performance Tracking: Records and displays the total number of "tries" taken to reach the correct answer at the end of the session.

### Technology and Tools Used

* **Language:** Go
* **Tools:** Git, VS Code.

### Challenges Faced

I had problems transitioning from Python to Go, mainly because of the lack of the in keyword for checking if an item exists in a list. This was rectified by using the slices module with the Contains method, which taught me how Go handles utility functions compared to Python's built-in operators.

### Outcome

Through this project, I gained a strong grasp of Go's unique approach to arrays and slices. I successfully implemented a memory-efficient way to track user history and learned how to handle terminal input using fmt.Scanln. The final product is a lightweight, functional CLI game that demonstrates core logic flow and package imports in Go.

## How to Use the Project

1. **Clone The Repository:**

* Use Git to clone the project:

```Bash
git clone https://github.com/KieranPritchard/Number_Guessing_Game.git
```

2. **Build the Program:**

* Navigate to the project directory and build the binary:

```Bash
go build -o guessing_game
```

3. **Run the Game:**

* Execute the compiled binary:

```Bash
./guessing_game
```
* Alternatively, run it directly without building:

```Bash
go run main.go
```
4. **Gameplay Rules:**

* The program will prompt: Enter your number:.

* Input a number between 1 and 25.

* If you guess a number you've already tried, the script will simply ask for a new one.

* Once you guess correctly, the game will reveal the total number of attempts it took.