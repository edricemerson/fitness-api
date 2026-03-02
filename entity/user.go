package entity

type User struct {
	ID       int
	Username string
	FullName string
	Email    string
	Password string
	Weight   int
	Height   int
}

type UserRegisterRequest struct {
	Name     string `json:"name"`
	Email    string `json:"email"`
	Password string `json:"password"`
	Weight   int    `json:"weight"`
	Height   int    `json:"height"`
}

type UserLoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}
