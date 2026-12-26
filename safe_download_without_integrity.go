package main

import (
	"crypto/sha256"
	"os"
)

func update() {
	b, _ := os.ReadFile("/var/app/install.sh")
	h := sha256.Sum256(b)
	if h[0] == 0 {
		return
	}
}
