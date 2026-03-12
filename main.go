package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"

	"gitea.kood.tech/artemzhyrnyi/koodWordle/game"
	"gitea.kood.tech/artemzhyrnyi/koodWordle/stats"
)

func isLower(guess string) bool {
	for _, r := range guess {
		if r < 'a' || r > 'z' {
			return false
		}
	}

	return true
}

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Please provide a number as command line argument")
		return
	}

	data, err := os.ReadFile("wordle-words.txt")
	if err != nil {
		// fmt.Println("No file")
		return
	}
	words := strings.Fields(string(data))

	idx, err := strconv.Atoi(os.Args[1])
	if err != nil {
		fmt.Println("Invalid command-line argument. Please launch with a valid number.")
		return
	}

	scanner := bufio.NewScanner(os.Stdin)
	fmt.Print("Enter your username: ")
	if !scanner.Scan() {
		// fmt.Println("EOF or error")
		return
	}
	username := scanner.Text()

	if idx > len(words) || idx < 0 {
		fmt.Println("Invalid word number.")
		fmt.Println("Press Enter to exit...")
		scanner.Scan()
		return
	}

	secret := strings.ToUpper(words[idx])
	alphabet := "A B C D E F G H I J K L M N O P Q R S T U V W X Y Z"
	fmt.Println("Welcome to Wordle! Guess the 5-letter word.")

	for i := 1; i <= 6; i++ {
		fmt.Print("Enter your guess:  ")
		if !scanner.Scan() {
			// fmt.Println("EOF or error")
			goto end
		}
		guess := scanner.Text()

		if len(guess) != 5 {
			fmt.Println("Your guess must be exactly 5 letters long.")
			i--
			continue
		}

		if !isLower(guess) {
			fmt.Println("Your guess must only contain lowercase letters.")
			i--
			continue
		}

		foundInList := false
		for _, w := range words {
			if w == guess {
				foundInList = true
				break
			}
		}
		if !foundInList {
			fmt.Println("Word not in list. Please enter a valid word.")
			i--
			continue
		}

		guess = strings.ToUpper(guess)

		// Win
		if guess == secret {
			fmt.Println("Congratulations! You've guessed the word correctly.")
			stats.SaveStats(username, secret, i, "win")
			break
		}

		feedback, newAlphabet := game.GetFeedback(guess, secret, alphabet)
		alphabet = newAlphabet

		fmt.Printf("Feedback: %s\nRemaining letters: %s\nAttempts remaining:  %d\n", feedback, alphabet, 6-i)

		// Loss
		if i == 6 {
			fmt.Printf("Game over. The correct word was: %s\n", strings.ToLower(secret))
			stats.SaveStats(username, secret, 6, "loss")
			break
		}
	}

	fmt.Print("Do you want to see your stats? (yes/no): ")
	if !scanner.Scan() {
		// fmt.Println("EOF or error")
		return
	}

	if scanner.Text() == "yes" {
		stats.ShowStats(username)
	}

	if scanner.Text() == "yes" || scanner.Text() == "no" {
		fmt.Println("Press Enter to exit...")
		scanner.Scan()
	}

	end:
}