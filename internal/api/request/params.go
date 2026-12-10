package request

import (
	"fmt"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"justcallmesu.com/arta/internal/common/apperror"
	"justcallmesu.com/arta/internal/common/types"
)

func ParamUUID(c *gin.Context, name string) (types.UUID, error) {
	id, err := types.ParseUUID(c.Param(name))
	if err != nil || id.UUID == uuid.Nil {
		return types.UUID{}, apperror.BadRequest(fmt.Sprintf("%s must be a valid UUID", name))
	}
	return id, nil
}
