package models

type RegisterRequest struct {
	Token    string `json:"token" binding:"required"`
	Login    string `json:"login" binding:"required"`
	Password string `json:"pswd" binding:"required"`
}

type AuthRequest struct {
	Login    string `json:"login" binding:"required"`
	Password string `json:"pswd" binding:"required"`
}
