package main

import (
	"time"
	"crypto/rand"
)


func currrentTimeUTC() {
	return time.Now().UTC()
}

func generateRandomUUID() (string, error) {
	uuid := make([]byte, 16)
	_, err := rand.Read(uuid)
	if err != nil {
		return "", err
	}

	// Set version to 4 (random)
	uuid[6] = (uuid[6] & 0x0f) | 0x40
	// Set variant to RFC 4122 / RFC 9562
	uuid[8] = (uuid[8] & 0x3f) | 0x80

	return fmt.Sprintf("%x-%x-%x-%x-%x", 
		uuid[0:4], uuid[4:6], uuid[6:8], uuid[8:10], uuid[10:16]), nil
}