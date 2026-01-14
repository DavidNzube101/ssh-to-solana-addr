# ssh-to-solana-addr

a command-line utility to find SSH servers whose public keys correspond to a given Solana address.

## Usage

```sh
go run main.go <SOLANA_ADDRESS>
```

## Why/Theory

i built this tool  because i figured out both Solana wallets and `ssh-ed25519` keys use the same underlying cryptographic curve: Ed25519.

so an Ed25519 key pair consists of a private key and a 32-byte public key. in/on Solana, the public key is directly used as the wallet's unique identifier, which is then Base58-encoded to create the user-facing address string.

the `ssh-ed25519` public key format, as stored in files like `~/.ssh/known_hosts` or `id_ed25519.pub`, contains this same 32-byte public key. this script extracts that raw 32-byte key from the SSH key data, Base58-encodes it, and checks if it matches the target Solana address. this allows you to cross-reference your known SSH hosts with a Solana address.
