package main

import (
	"bufio"
	"crypto/sha1"
	"encoding/hex"
	"fmt"
	"os"
	"strings"
)

func main() {

	target := "aa1c7d931cf140bb35a5a16adeb83a551649c3b9"

	wordlist := "../nord_vpn.txt"


	f, err := os.Open(wordlist)
	if err != nil {
		fmt.Println("Error opening wordlist:", err)
		fmt.Println("Tip: make sure the file is at:", wordlist)
		return
	}
	defer f.Close()


	verboseFile, err := os.Create("verbose-sha1.txt")
	defer verboseFile.Close()

	fmt.Println("Starting SHA1 crack")
	fmt.Println("Wordlist:", wordlist)
	fmt.Println("Verbose saved to:", "verbose-sha1.txt")
	fmt.Println("Target SHA1:", target)
	fmt.Println("Searching... (this may take time)")

	scanner := bufio.NewScanner(f)
	lineNo := 0
	found := ""

	for scanner.Scan() {
		lineNo++
		word := strings.TrimSpace(scanner.Text())
		if word == "" {
			continue
		}

		sum := sha1.Sum([]byte(word))
		hexh := hex.EncodeToString(sum[:])


		line := fmt.Sprintf("[%d] %s -> %s\n", lineNo, word, hexh)
		fmt.Print(line)
		verboseFile.WriteString(line)

		if hexh == target {
			found = word
			foundLine := fmt.Sprintf("FOUND at line %d: %s -> %s\n", lineNo, word, hexh)
			fmt.Print(foundLine)
			verboseFile.WriteString(foundLine)
			break
		}
	}

	if err := scanner.Err(); err != nil {
		fmt.Println("Error reading wordlist:", err)
		return
	}

	if found != "" {
		fmt.Printf("\nResult: FOUND! password = %q\n", found)
	} else {
		fmt.Println("\nResult: NOT FOUND in the provided wordlist.")
	}
}
