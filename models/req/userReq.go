package req

type UserReq struct {
	Name    string `json:"name" validate:"required"`
	Email   string `json:"email" validate:"required,email,min=6,max=32"`
	Address string `json:"address" validate:"required"`
	Phone   string `json:"phone" validate:"required,min=9,max=15"`
}
