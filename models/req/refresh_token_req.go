package req

type RefreshTokenReq struct {
	RefreshToken string `json:"refresh_token" validate:"required,notblank"`
}
