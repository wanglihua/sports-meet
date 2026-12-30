package password_encrypt

import (
	"cube/core/hash"

	"github.com/google/uuid"
)

func Encrypt(clearPassword string, salt string) string {
	return hash.SHA256(clearPassword + salt)
}

// GenerateSalt 生成 salt，修改用户密码时应该重新生成 salt
func GenerateSalt() string {
	return hash.SHA256(uuid.New().String())
}
