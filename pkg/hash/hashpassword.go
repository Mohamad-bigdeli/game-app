package hash

import (
	"crypto/md5"
	"encoding/hex"
	// "protogolang.org/x/crypto"
)

func HashPassword(password string) string {
	// TODO - replace the md5 to bcrypt
	hash := md5.Sum([]byte(password))
	return hex.EncodeToString(hash[:])
}
