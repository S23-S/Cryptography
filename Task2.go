package main

import (
	"bufio"
	"crypto/md5"
	"encoding/hex"
	"fmt"
	"os"
	"strings"
)

func main() {

	target := "6a85dfd77d9cb35770c9dc6728d73d3f"

	wordlist := "nord_vpn.txt"


	f, err := os.Open(wordlist)
	if err != nil {
		fmt.Println("Error opening wordlist:", err)
		return
	}
	defer f.Close()

	verboseFile, _ := os.Create("verbose-md5.txt")
	defer verboseFile.Close()

	fmt.Println("Starting MD5 crack")
	fmt.Println("Wordlist:", wordlist)
	fmt.Println("Verbose saved to verbose-md5.txt")
	fmt.Println("Target MD5:", target)
	fmt.Println("Searching...")

	scanner := bufio.NewScanner(f)
	lineNo := 0
	found := ""

	for scanner.Scan() {
		lineNo++
		word := strings.TrimSpace(scanner.Text())
		if word == "" {
			continue
		}

		sum := md5.Sum([]byte(word))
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
