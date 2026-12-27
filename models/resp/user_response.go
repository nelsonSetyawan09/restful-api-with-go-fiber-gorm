package resp

import "time"

type UserResponse struct {
	PublicID     string    `json:"id"`
	Name         string    `json:"name"`
	Email        string    `json:"email"`
	Phone        *string   `json:"phone"`
	Address      string    `json:"address"`
	Role         string    `json:"role"`
	Status       string    `json:"status"`
	ProductCount *int64    `json:"product_count,omitempty"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}
