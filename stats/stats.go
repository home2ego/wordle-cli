package stats

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

func SaveStats(username, secret string, attempt int, res string) {
	s := fmt.Sprintf("%s,%s,%d,%s\n", username, strings.ToLower(secret), attempt, res)
	file, err := os.OpenFile("stats.csv", os.O_WRONLY|os.O_APPEND|os.O_CREATE, 0644)
	if err != nil {
		// fmt.Println("Error.")
		return
	}
	defer file.Close()

	file.WriteString(s)
}

func ShowStats(username string) {
	data, _ := os.ReadFile("stats.csv")
	lines := strings.Split(string(data), "\n")
	played, won, totalSum := 0, 0, 0

	for _, line := range lines[:len(lines)-1] {
		cols := strings.Split(line, ",")

		if cols[0] == username {
			played++

			if cols[3] == "win" {
				won++
			}

			avg, _ := strconv.Atoi(cols[2])
			totalSum += avg
		}
	}

	average := float64(totalSum) / float64(played)

	fmt.Printf("Stats for %s:\nGames played: %d\nGames won: %d\nAverage attempts per game: %.2f\n", username, played, won, average)
}
