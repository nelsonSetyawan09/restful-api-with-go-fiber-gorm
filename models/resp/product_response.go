package resp

import (
	"go-fiber-gorm/models/entity"
	"time"
)

type ProductResponse struct {
	PublicID    string    `json:"id"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	Price       int64     `json:"price"`
	Stock       int       `json:"stock"`
	Status      string    `json:"status"`
	ImageURL    []string  `json:"image_url"`
	UserID      string    `json:"user_id"` // public ID pemilik
	UserName    string    `json:"user_name"`
	UserEmail   string    `json:"user_email"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

func NewProductResponse(p *entity.Product) ProductResponse {
	images := p.ImageURL
	if images == nil {
		images = []string{}
	}

	var ownerID, ownerName, ownerEmail string
	if p.User != nil {
		ownerID = p.User.PublicID
		ownerName = p.User.Name
		ownerEmail = p.User.Email
	}

	return ProductResponse{
		PublicID:    p.PublicID,
		Name:        p.Name,
		Description: p.Description,
		Price:       p.Price,
		Stock:       p.Stock,
		Status:      p.Status,
		ImageURL:    images,
		UserID:      ownerID,
		UserName:    ownerName,
		UserEmail:   ownerEmail,
		CreatedAt:   p.CreatedAt,
		UpdatedAt:   p.UpdatedAt,
	}
}

func NewProductResponses(products []entity.Product) []ProductResponse {
	result := make([]ProductResponse, 0, len(products))
	for i := range products {
		result = append(result, NewProductResponse(&products[i]))
	}
	return result
}
