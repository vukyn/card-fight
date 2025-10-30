package game

import (
	"bufio"
	"fmt"
	"strconv"
	"strings"
)

// ANSI escape sequence (clear screen, move cursor to home)
func clearConsole() {
	fmt.Print("\033[H\033[2J")
}

// Wait for user to press Enter
func waitForEnter(reader *bufio.Reader) {
	fmt.Print("Press Enter to continue...")
	reader.ReadString('\n')
}

// Read a line from the console
func readLine(reader *bufio.Reader, prompt string) string {
	fmt.Print(prompt)
	text, _ := reader.ReadString('\n')
	return strings.TrimSpace(text)
}

// Read an integer from the console
func readInt(reader *bufio.Reader, prompt string) (int, error) {
	s := readLine(reader, prompt)
	n, err := strconv.Atoi(strings.TrimSpace(s))
	if err != nil {
		return 0, err
	}
	return n, nil
}
