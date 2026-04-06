package entityConfigs

import (
	"encoding/base64"
)

// CBC mode
func EncryptText(text string, iv []byte) (string, error) {
	return encode([]byte(text)), nil
}

// CBC mode
func DecryptText(text string, iv []byte) (string, error) {
	cipherText := Decode(text)
	return string(cipherText), nil
}

// Encode returns the base64 encoding of src.
func encode(src []byte) string {
	return base64.StdEncoding.EncodeToString(src)
}

// Decode returns the bytes represented by the base64 string s.
func Decode(s string) []byte {
	data, err := base64.StdEncoding.DecodeString(s)
	if err != nil {
		panic(err)
	}
	return data
}
