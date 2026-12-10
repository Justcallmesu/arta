package userdtos

import (
	"justcallmesu.com/arta/internal/app/models"
	"justcallmesu.com/arta/internal/common/types"
	"justcallmesu.com/arta/internal/common/utils"
)

type UpdateUserDto struct {
	Username *string `json:"username" binding:"omitempty,min=3"`
	Email    *string `json:"email" binding:"omitempty,email"`
	FullName *string `json:"fullName" binding:"omitempty,min=1"`

	RoleID   *types.UUID `json:"roleId"`
	Password *string     `json:"password" binding:"omitempty,min=8,max=72"`
}

func (dto *UpdateUserDto) ApplyTo(userData *models.User) {

	utils.SetIfPresent(&userData.Username, dto.Username)
	utils.SetIfPresent(&userData.Email, dto.Email)
	utils.SetIfPresent(&userData.FullName, dto.FullName)

	if dto.RoleID != nil {
		userData.RoleID = dto.RoleID
	}

}
