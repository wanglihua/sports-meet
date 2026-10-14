package servicePassword

import (
	"sport/core/hash"

	"github.com/google/uuid"
)

type PasswordService interface {
	Encrypt(clearPassword string, salt string) string
	GenerateSalt() string // 修改用户密码时应该重新生成 salt
}

var defaultPasswordService PasswordService = &PasswordServiceImpl{}

func GetPasswordService() PasswordService {
	return defaultPasswordService
}

var _ PasswordService = (*PasswordServiceImpl)(nil)

type PasswordServiceImpl struct {
}

func (s *PasswordServiceImpl) Encrypt(clearPassword string, salt string) string {
	return hash.SHA256(clearPassword + salt)
}

func (s *PasswordServiceImpl) GenerateSalt() string {
	return hash.SHA256(uuid.New().String())
}
