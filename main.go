package main

import (
	"bufio"
	"encoding/base64"
	"fmt"
	"os"
	"strings"

	"github.com/mr-tron/base58/base58"
)

func bytesToSolana(rawBytes []byte) string {
	if len(rawBytes) < 32 {
		return ""
	}
	pubKeyBytes := rawBytes[len(rawBytes)-32:]
	return base58.Encode(pubKeyBytes)
}

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Usage: go run main.go <SOLANA_ADDRESS_TO_FIND>")
		return
	}
	targetAddr := os.Args[1]
	home, _ := os.UserHomeDir()

	found := false
	myKeyData, _ := os.ReadFile(home + "/.ssh/id_ed25519.pub")
	if len(myKeyData) > 0 {
		parts := strings.Fields(string(myKeyData))
		if len(parts) >= 2 && parts[0] == "ssh-ed25519" {
			raw, _ := base64.StdEncoding.DecodeString(parts[1])
			addr := bytesToSolana(raw)
			fmt.Printf("Your Local Wallet Address: %s\n", addr)
			if addr == targetAddr {
				fmt.Printf("[match found] Your local key matches solana address %s\n", addr)
				found = true
			}
		}
	}

	fmt.Println("\n--- scanning known_hosts for matches ---")
	file, err := os.Open(home + "/.ssh/known_hosts")
	if err != nil {
		fmt.Println("Could not open known_hosts")
		return
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	lineNum := 0
	for scanner.Scan() {
		lineNum++
		line := scanner.Text()
		parts := strings.Fields(line)
		for i, part := range parts {
			if part == "ssh-ed25519" && i+1 < len(parts) {
				raw, err := base64.StdEncoding.DecodeString(parts[i+1])
				if err != nil {
					continue
				}
				addr := bytesToSolana(raw)
				if addr == targetAddr {
					fmt.Printf("[match found] line %d: host/ip [%s] matches solana address %s\n", lineNum, parts[0], addr)
					found = true
				}
			}
		}
	}

	if !found {
		fmt.Println("hehe, no matching host found for that solana address.")
	}
}
