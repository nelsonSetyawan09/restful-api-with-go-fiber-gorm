package req

type ProductReq struct {
	Name        string   `json:"name" validate:"required,max=100"`
	Description string   `json:"description"`
	Price       int64    `json:"price" validate:"required,gt=0"`
	Stock       int      `json:"stock" validate:"gte=0"`
	ImageURL    []string `json:"image_url"`
}

type ProductUpdateReq struct {
	Name        *string   `json:"name" validate:"omitempty,max=100"`
	Description *string   `json:"description"`
	Price       *int64    `json:"price" validate:"omitempty,gt=0"`
	Stock       *int      `json:"stock" validate:"omitempty,gte=0"`
	ImageURL    *[]string `json:"image_url"`
}
