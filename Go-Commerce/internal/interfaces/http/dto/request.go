package dto

type UpdateInventoryRequest struct {
	Stock int64 `json:"stock" binding:"required,gte=0"`
}

type ListUsersQuery struct {
	Page int    `form:"page"`
	Size int    `form:"size"`
	Role string `form:"role"`
}
