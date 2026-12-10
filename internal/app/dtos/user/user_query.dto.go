package userdtos

import (
	"justcallmesu.com/arta/internal/common/types"
)

type UserQueryDto struct {
	types.PaginationQueryParams
	RoleID string `form:"roleId" binding:"omitempty,uuid"`
}
