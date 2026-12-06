package req

type UserChangePasswordReq struct {
	CurrentPassword string `json:"current_password" validate:"required,notblank"`
	NewPassword     string `json:"new_password" validate:"required,notblank,min=6"`
}
