package game

import "strings"

const (
	Green = "\033[32m"
	Yellow = "\033[33m"
	White = "\033[37m"
	Reset = "\033[0m"
)

func GetFeedback(guess, secret, alphabet string) (string, string) {
	res := make([]string, 5)
	tempSecret := []rune(secret)

	// Greens
	for i, r := range guess {
		if r == tempSecret[i] {
			res[i] = Green + string(r) + Reset
			tempSecret[i] = ' '
		}
	}

	// Yellows + Whites
	for i, r := range guess {
		// Skip if there is a green letter
		if res[i] != "" {
			continue
		}

		found := false

		for j, s := range tempSecret {
			if r == s {
				res[i] = Yellow + string(r) + Reset
				tempSecret[j] = ' '
				found = true
				break
			}
		}

		if !found {
			res[i] = White + string(r) + Reset
			alphabet = strings.Replace(alphabet, string(r), "", 1)
		}
	}
	
	alphabet = strings.Join(strings.Fields(alphabet), " ")
	if alphabet != "" {
		alphabet += " "
	}

	return strings.Join(res, ""), alphabet
}