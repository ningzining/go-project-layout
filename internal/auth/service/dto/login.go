package dto

type LoginReq struct {
	Phone    string `json:"phone" vd:"required"`
	Password string `json:"password" vd:"required"`
}

type LoginInfo struct {
	Token string `json:"token"`
}

type RegisterReq struct {
	Username string `json:"username" vd:"required"`
	Email    string `json:"email"`
	Phone    string `json:"phone" vd:"required"`
	Password string `json:"password" vd:"required,min=6"`
}
