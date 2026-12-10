package routes

import (
	"github.com/gin-gonic/gin"
	"justcallmesu.com/arta/internal/app"
	permissionhandler "justcallmesu.com/arta/internal/app/handlers/permission"
	"justcallmesu.com/arta/internal/app/models"
)

func PermissionRoutes(router *gin.RouterGroup, services *app.Services, middlewares *app.Middlewares) {
	permissionRouter := router.Group("/permissions")

	handler := permissionhandler.NewHandler(services.PermissionService)

	permissionRouter.GET("", middlewares.AuthMiddleware.RequirePermission(models.PERMISSION_VIEW_ROLE), handler.GetPermissions)
}
