package user_service

import (
	"time"

	"cube/core"
)

type UserService interface {
	GetDefaultLastLoginTime() core.DateTime
}

var defaultUserService UserService = &UserServiceImpl{}

func GetUserService() UserService {
	return defaultUserService
}

var _ UserService = (*UserServiceImpl)(nil)

type UserServiceImpl struct{}

func (u *UserServiceImpl) GetDefaultLastLoginTime() core.DateTime {
	return core.DateTime(time.Date(2001, time.January, 1, 0, 0, 0, 0, core.TimeLocation))
}
