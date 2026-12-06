// Package auth содержит криптографию аутентификации: хеширование паролей и JWT.
// Пакет не знает про HTTP и базу данных.
package auth

import "golang.org/x/crypto/bcrypt"

// MaxPasswordLen — предел bcrypt: всё, что длиннее 72 байт, он молча обрезает.
const MaxPasswordLen = 72

func HashPassword(p string) (string, error) {
	b, err := bcrypt.GenerateFromPassword([]byte(p), bcrypt.DefaultCost)
	return string(b), err
}

// DummyHash нужен для выравнивания времени ответа, когда пользователь не найден.
var DummyHash, _ = HashPassword("dummy-password")

func CheckPassword(hash, p string) bool {
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(p)) == nil
}
