package req

type UserProfileUpdateReq struct {
	Name    *string `json:"name" validate:"omitempty,notblank,min=3,max=50"`
	Phone   *string `json:"phone" validate:"omitempty,notblank,min=9,max=15"`
	Address *string `json:"address" validate:"omitempty,notblank,min=3,max=100"`
}

type UserChangePasswordReq struct {
	CurrentPassword string `json:"current_password" validate:"required,notblank"`
	NewPassword     string `json:"new_password" validate:"required,notblank,min=6"`
}
