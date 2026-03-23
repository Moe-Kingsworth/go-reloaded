package main

import (
	"fmt"
	"strconv"
	"strings"
)

func ProcessText(input string) string {
	// 1. Split sentence into words
	words := strings.Fields(input)

	// 2. Output slice
	out := []string{}

	// 3. Loop through words
	for _, word := range words {

		if word == "(hex)" {
			// make sure there's a previous word
			if len(out) > 0 {
				prev := out[len(out)-1]

				// convert hex → decimal
				n, err := strconv.ParseInt(prev, 16, 64)
				if err == nil {
					// replace previous word
					out[len(out)-1] = strconv.FormatInt(n, 10)

					// debug print
					fmt.Println("Converted:", prev, "→", out[len(out)-1])
				} else {
					fmt.Println("Invalid hex:", prev)
				}
			}
			continue
		}

		// normal word → add to output
		out = append(out, word)
	}

	// 4. Join back into string
	return strings.Join(out, " ")
}

// TESTING ENTRY POINT
func main() {
	fmt.Println("Test 1:", ProcessText("1E (hex)"))
	fmt.Println("Test 2:", ProcessText("FF (hex)"))
	fmt.Println("Test 3:", ProcessText("hello FF (hex) world"))
	fmt.Println("Test 4:", ProcessText("GG (hex)"))
	fmt.Println("Test 5:", ProcessText("(hex) FF"))
}
