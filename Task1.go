package main

import (
	"bufio"
	"crypto/md5"
	"crypto/sha1"
	"crypto/sha256"
	"crypto/sha3"
	"crypto/sha512"
	"encoding/hex"
	"fmt"
	"os"
	"strings"
)

func main() {
	reader := bufio.NewReader(os.Stdin)

	fmt.Print("Input value 1: ")
	input1, _ := reader.ReadString('\n')
	input1 = strings.TrimSpace(input1)

	fmt.Print("Input value 2: ")
	input2, _ := reader.ReadString('\n')
	input2 = strings.TrimSpace(input2)

	fmt.Println("\n======== Hashing Program ========")


	md5A := md5.Sum([]byte(input1))
	md5B := md5.Sum([]byte(input2))
	fmt.Println("Hash (MD5):")
	fmt.Println("  Output A:", hex.EncodeToString(md5A[:]))
	fmt.Println("  Output B:", hex.EncodeToString(md5B[:]))
	if md5A == md5B {
		fmt.Println("  => Match!\n")
	} else {
		fmt.Println("  => No Match!\n")
	}


	sha1A := sha1.Sum([]byte(input1))
	sha1B := sha1.Sum([]byte(input2))
	fmt.Println("Hash (SHA1):")
	fmt.Println("  Output A:", hex.EncodeToString(sha1A[:]))
	fmt.Println("  Output B:", hex.EncodeToString(sha1B[:]))
	if sha1A == sha1B {
		fmt.Println("  => Match!\n")
	} else {
		fmt.Println("  => No Match!\n")
	}


	sha256A := sha256.Sum256([]byte(input1))
	sha256B := sha256.Sum256([]byte(input2))
	fmt.Println("Hash (SHA256):")
	fmt.Println("  Output A:", hex.EncodeToString(sha256A[:]))
	fmt.Println("  Output B:", hex.EncodeToString(sha256B[:]))
	if sha256A == sha256B {
		fmt.Println("  => Match!\n")
	} else {
		fmt.Println("  => No Match!\n")
	}


	sha512A := sha512.Sum512([]byte(input1))
	sha512B := sha512.Sum512([]byte(input2))
	fmt.Println("Hash (SHA512):")
	fmt.Println("  Output A:", hex.EncodeToString(sha512A[:]))
	fmt.Println("  Output B:", hex.EncodeToString(sha512B[:]))
	if sha512A == sha512B {
		fmt.Println("  => Match!\n")
	} else {
		fmt.Println("  => No Match!\n")
	}


	sha3A := sha3.Sum256([]byte(input1))
	sha3B := sha3.Sum256([]byte(input2))
	fmt.Println("Hash (SHA3-256):")
	fmt.Println("  Output A:", hex.EncodeToString(sha3A[:]))
	fmt.Println("  Output B:", hex.EncodeToString(sha3B[:]))
	if sha3A == sha3B {
		fmt.Println("  => Match!\n")
	} else {
		fmt.Println("  => No Match!\n")
	}
}
