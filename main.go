package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/common-nighthawk/go-figure"
)


// parse input into time.
func parseTime(input string) (int, error) {
	parts := strings.Split(strings.TrimSpace(input), ":")
	if len(parts) == 0 || len(parts) > 3 {
		return 0, fmt.Errorf("time must be in HH:MM:SS, MM:SS or SS format")
	}

	var h, m, s int
	var err error

	switch len(parts) {
	case 1: // SS
		s, err = strconv.Atoi(parts[0])
	case 2: // MM:SS
		m, err = strconv.Atoi(parts[0])
		if err == nil {
			s, err = strconv.Atoi(parts[1])
		}
	case 3: // HH:MM:SS
		h, err = strconv.Atoi(parts[0])
		if err == nil {
			m, err = strconv.Atoi(parts[1])
		}
		if err == nil {
			s, err = strconv.Atoi(parts[2])
		}
	}
	if err != nil {
		return 0, fmt.Errorf("invalid number in time format: %w", err)
	}

	if h < 0 || m < 0 || s < 0 {
		return 0, fmt.Errorf("time components cannot be negative")
	}
	if m >= 60 || s >= 60 {
		return 0, fmt.Errorf("minutes and seconds must be < 60")
	}

	total := h*3600 + m*60 + s
	if total <= 0 {
		return 0, fmt.Errorf("time must be greater than zero")
	}
	return total, nil
}
func main() {
	if len(os.Args) < 2 {
		fmt.Println("Usage: countdown <HH:MM:SS>")
		return
	}

	input := os.Args[1]
	totalSeconds, err := parseTime(input)
	if err != nil {
		fmt.Println("Error:", err)
		return
	}
 
	//loop
	for totalSeconds >= 0 {
		h := totalSeconds / 3600
		m := (totalSeconds % 3600) / 60
		s := totalSeconds % 60

		timeStr := fmt.Sprintf("%02d:%02d:%02d", h, m, s)

	
		fmt.Print("\033[H\033[2J")

		// Render ASCII art using go-figure
		myFigure := figure.NewFigure(timeStr, "", true)
		myFigure.Print()

		time.Sleep(1 * time.Second)
		totalSeconds--
	}

	fmt.Println("\n✅ Time’s up!")
}
