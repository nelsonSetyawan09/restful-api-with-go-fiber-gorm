package req

type UserReq struct {
	Name     string `json:"name" validate:"required,notblank,min=3,max=50"`
	Email    string `json:"email" validate:"required,email,min=6,max=32"`
	Address  string `json:"address" validate:"required,notblank,min=3,max=100"`
	Phone    string `json:"phone" validate:"required,notblank,min=9,max=15"`
	Password string `json:"password" validate:"required,notblank,min=6"`
	Role     string `json:"role" validate:"required,oneof=admin user"`
}

type UserUpdateReq struct {
	Name    *string `json:"name" validate:"omitempty,notblank,min=3,max=50"`
	Address *string `json:"address" validate:"omitempty,notblank,min=3,max=100"`
	Phone   *string `json:"phone" validate:"omitempty,notblank,min=9,max=15"`
}
