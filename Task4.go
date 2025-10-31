package main

import (
	"bufio"
	"crypto/sha512"
	"encoding/hex"
	"fmt"
	"os"
	"strings"
)

func main() {

	target := "485f5c36c6f8474f53a3b0e361369ee3e32ee0de2f368b87b847dd23cb284b316bb0f026ada27df76c31ae8fa8696708d14b4d8fa352dbd8a31991b90ca5dd38"


	wordlist := "../nord_vpn.txt"

	if len(os.Args) > 1 {
		wordlist = os.Args[1]
	}


	f, err := os.Open(wordlist)
	if err != nil {
		fmt.Println("Error opening wordlist:", err)
		fmt.Println("Tip: run from Lab3 folder and/or pass the full path as argument:")
		fmt.Println(`  go run Task2_sha512.go "C:\...\Go\nord_vpn.txt"`)
		return
	}
	defer f.Close()

	verboseFile, err := os.Create("verbose-sha512.txt")
	defer verboseFile.Close()

	fmt.Println("Starting SHA-512 crack")
	fmt.Println("Wordlist:", wordlist)
	fmt.Println("Verbose saved to:", "verbose-sha512.txt")
	fmt.Println("Target SHA-512:", target)
	fmt.Println("Searching... (may take time)")

	scanner := bufio.NewScanner(f)
	lineNo := 0
	found := ""

	for scanner.Scan() {
		lineNo++
		word := strings.TrimSpace(scanner.Text())
		if word == "" {
			continue
		}

		sum := sha512.Sum512([]byte(word))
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
