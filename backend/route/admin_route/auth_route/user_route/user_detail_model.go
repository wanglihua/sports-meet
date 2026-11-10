package user_route

type UserDetailModel struct {
	Id            int64  `json:"id"`
	LoginName     string `json:"loginName"`
	UserName      string `json:"userName"`
	Password      string `json:"password"`
	PasswordAgain string `json:"passwordAgain"`
	Status        int32  `json:"status"`
}
