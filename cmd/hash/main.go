package main

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
)

func main() {
	h := sha256.New()
	h.Write([]byte("admin123"))
	h.Write([]byte("ecommerce-platform-salt-2024"))
	fmt.Println(hex.EncodeToString(h.Sum(nil)))
}
