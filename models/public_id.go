package models

import "crypto/rand"

func NewPublicID() string {
	return rand.Text()[:10]
}
