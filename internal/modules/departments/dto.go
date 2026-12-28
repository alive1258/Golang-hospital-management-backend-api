package departments

type CreateRequest struct {
	Name        string `json:"name" validate:"required"`
	Description string `json:"description"`
	Capacity    int    `json:"capacity" validate:"gte=0"`
}

type UpdateRequest struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	Capacity    *int   `json:"capacity" validate:"omitempty,gte=0"`
	IsActive    *bool  `json:"is_active"`
}