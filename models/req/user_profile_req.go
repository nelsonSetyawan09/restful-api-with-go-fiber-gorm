package req

type UserProfileUpdateReq struct {
	Name    *string `json:"name" validate:"omitempty,min=3,max=50"`
	Phone   *string `json:"phone" validate:"omitempty,min=9,max=15"`
	Address *string `json:"address" validate:"omitempty,min=3,max=100"`
}

type UserChangePasswordReq struct {
	CurrentPassword string `json:"current_password"`
	NewPassword     string `json:"new_password"`
}
