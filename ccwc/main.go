package main

import (
	"bufio"
	"fmt"
	"flag"
	"os"
	"strings"
	"unicode"
)

type Counts struct {
	bytes      int
	lines      int
	words      int
	characters int
}

func countContent(content string) Counts {
	counts := Counts{}

	// Count bytes
	counts.bytes = len(content)

	// Count characters (runes)
	counts.characters = len([]rune(content))

	// Count lines
	counts.lines = strings.Count(content, "\n")
	if len(content) > 0 && !strings.HasSuffix(content, "\n") {
		counts.lines++
	}

	inWord := false
	for _, r := range content {
		if unicode.IsSpace(r) {
			inWord = false
		} else if !inWord {
			counts.words++
			inWord = true
		}
	}

	return counts
}

func readFileContent(filename string) (string, error) {
	file, err := os.Open(filename)
	if err != nil {
		return "", err
	}
	defer file.Close()

	var content string
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		content += scanner.Text() + "\n"
	}
	if err := scanner.Err(); err != nil {
		return "", err
	}
	return content, nil
}

func isStdinAvailable() bool {
	stat, err := os.Stdin.Stat()
	if err != nil {
		return false
	}
	// Check if stdin is a pipe or has data
	return (stat.Mode() & os.ModeCharDevice) == 0
}

func readStdinContent() (string, error) {
	var content string
	scanner := bufio.NewScanner(os.Stdin)
	for scanner.Scan() {
		content += scanner.Text() + "\n"
	}
	if err := scanner.Err(); err != nil {
		return "", err
	}
	return content, nil
}

func main() {

	showBytes := flag.Bool("c", false, "Count bytes")
	showLines := flag.Bool("l", false, "Count lines")
	showWords := flag.Bool("w", false, "Count words")
	showChars := flag.Bool("m", false, "Count characters")

	flag.Parse()

	// If no flags specified, show lines, words, and bytes (like wc)
	if !*showBytes && !*showLines && !*showWords && !*showChars {
		*showLines = true
		*showWords = true
		*showLines = true
		*showBytes = true
	}


	var filename string
	var content string
	var err error
	
	args := flag.Args()
	if len(args) > 0 {
		// Read from file
		filename = args[0]
		content, err = readFileContent(filename)
		if err != nil {
			fmt.Println("Error reading file:", err)
			return
		}
	} else if isStdinAvailable() {
		// Read from stdin (piped input)
		content, err = readStdinContent()
		if err != nil {
			fmt.Println("Error reading stdin:", err)
			return
		}
	} else {
		// No file and no stdin input
		fmt.Println("Usage: go run main.go [options] [file]")
		fmt.Println("   or: command | go run main.go [options]")
		fmt.Println("")
		fmt.Println("Options:")
		flag.PrintDefaults()
		return
	}
	
	counts := countContent(content)

	// Output results
	var output []string

	if *showBytes {
		output = append(output, fmt.Sprintf("%8d", counts.bytes))
	}

	if *showLines {
		output = append(output, fmt.Sprintf("%8d", counts.lines))
	}
	if *showWords {
		output = append(output, fmt.Sprintf("%8d", counts.words))
	}
	if *showChars {
		output = append(output, fmt.Sprintf("%8d", counts.characters))
	}

	result := strings.Join(output, "")
	if filename != "" {
		result += " " + filename
	}

	fmt.Println(result)
}

