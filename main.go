package main

import (
	"fmt"
	"os"
	"strings"
)

const (
	blueStart = "\033[34m"
	blueReset = "\033[0m"
)

func filterLines(lines []string, query string, caseSensitive bool) []string {
	var filtered []string
	for _, line := range lines {
		if caseSensitive {
			if containsCaseSensitive(line, query) {
				filtered = append(filtered, line)
			}
		} else {
			if containsCaseInsensitive(line, query) {
				filtered = append(filtered, line)
			}
		}
	}
	return filtered
}

func containsCaseInsensitive(line, query string) bool {
	return strings.Contains(strings.ToLower(line), strings.ToLower(query))
}

func containsCaseSensitive(line, query string) bool {
	return strings.Contains(line, query)
}

func readFileLines(fileContent string) []string {
	if fileContent == "" {
		return []string{}
	}
	lines := strings.Split(fileContent, "\n")
	if strings.HasSuffix(fileContent, "\n") {
		lines = lines[:len(lines)-1]
	}
	return lines
}

func joinLines(lines []string) string {
	return strings.Join(lines, "\n")
}

func Minigrep(fileContent, query string, caseSensitive bool) string {
	lines := readFileLines(fileContent)
	filteredLines := filterLines(lines, query, caseSensitive)
	highlightedLines := make([]string, 0, len(filteredLines))
	for _, line := range filteredLines {
		highlightedLines = append(highlightedLines, highlightLine(line, query, caseSensitive))
	}
	return joinLines(highlightedLines)
}

func highlightLine(line, query string, caseSensitive bool) string {
	if query == "" {
		return line
	}
	if caseSensitive {
		return highlightLineSensitive(line, query)
	}
	return highlightLineInsensitive(line, query)
}

func highlightLineSensitive(line, query string) string {
	var result strings.Builder
	start := 0
	for {
		idx := strings.Index(line[start:], query)
		if idx == -1 {
			result.WriteString(line[start:])
			break
		}
		idx += start
		result.WriteString(line[start:idx])
		result.WriteString(blueStart)
		result.WriteString(line[idx : idx+len(query)])
		result.WriteString(blueReset)
		start = idx + len(query)
	}
	return result.String()
}

func highlightLineInsensitive(line, query string) string {
	lowerLine := strings.ToLower(line)
	lowerQuery := strings.ToLower(query)
	var result strings.Builder
	start := 0
	for {
		idx := strings.Index(lowerLine[start:], lowerQuery)
		if idx == -1 {
			result.WriteString(line[start:])
			break
		}
		idx += start
		result.WriteString(line[start:idx])
		result.WriteString(blueStart)
		result.WriteString(line[idx : idx+len(query)])
		result.WriteString(blueReset)
		start = idx + len(query)
	}
	return result.String()
}


func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "Usage: go run . <query> [file]")
		os.Exit(1)
	}

	query := os.Args[1]
	filePath := "lyrics.txt"
	if len(os.Args) > 2 {
		filePath = os.Args[2]
	}

	file, err := os.ReadFile(filePath)
	if err != nil {
		fmt.Fprintln(os.Stderr, "Error reading file:", err)
		os.Exit(1)
	}
	result := Minigrep(string(file), query, false)
	fmt.Print(result)
}
