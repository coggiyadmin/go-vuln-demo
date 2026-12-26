package main

import (
	"crypto/rand"
	"encoding/binary"
)

func session() uint64 {
	var b [8]byte
	rand.Read(b[:])
	return binary.BigEndian.Uint64(b[:])
}
