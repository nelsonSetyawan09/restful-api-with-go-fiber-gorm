package req

type UserReq struct {
	Name     string `json:"name" validate:"required"`
	Email    string `json:"email" validate:"required,email,min=6,max=32"`
	Address  string `json:"address" validate:"required"`
	Phone    string `json:"phone" validate:"omitempty,min=9,max=15"`
	Password string `json:"password" validate:"required,min=6"`
	Role     string `json:"role" validate:"required,oneof=admin user"`
}

type UserUpdateReq struct {
	Name    *string `json:"name" validate:"omitempty,min=3,max=100"`
	Email   *string `json:"email" validate:"omitempty,email"`
	Address *string `json:"address" validate:"omitempty"`
	Phone   *string `json:"phone" validate:"omitempty,min=8,max=15"`
}
