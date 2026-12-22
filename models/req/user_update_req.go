package req

const (
	StatusActive    = "active"
	StatusInactive  = "inactive"
	StatusSuspended = "suspended"
)

type UserProfileUpdateReq struct {
	Name    *string `json:"name" validate:"omitempty,notblank,min=3,max=50"`
	Phone   *string `json:"phone" validate:"omitempty,notblank,min=9,max=15"`
	Address *string `json:"address" validate:"omitempty,notblank,min=3,max=100"`
}

// admin edit user
type AdminUpdateUserRequest struct {
	UserProfileUpdateReq
	Status *string `json:"status" validate:"omitempty,oneof=active inactive pending"`
}
