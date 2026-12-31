package req

type ProductReq struct {
	Name        string   `json:"name" validate:"required,notblank,max=100"`
	Description string   `json:"description" validate:"required,notblank,min=5,max=500"`
	Price       int64    `json:"price" validate:"required,gt=0"`
	Stock       *int     `json:"stock" validate:"required,gte=0"`
	ImageURL    []string `json:"image_url" validate:"required,dive,url"`
	Status      string   `json:"status" validate:"omitempty,oneof=active inactive draft suspend"`
}

type ProductUpdateReq struct {
	Name        *string   `json:"name" validate:"omitempty,notblank,max=100"`
	Description *string   `json:"description" validate:"omitempty,notblank,min=5,max=500"`
	Price       *int64    `json:"price" validate:"omitempty,gt=0"`
	Stock       *int      `json:"stock" validate:"omitempty,gte=0"`
	ImageURL    *[]string `json:"image_url" validate:"omitempty,dive,url"`
	Status      *string   `json:"status" validate:"omitempty,oneof=active inactive draft suspend"`
}

type ProductStatusUpdateReq struct {
	Status string `json:"status" validate:"required,oneof=suspend draft"`
}
