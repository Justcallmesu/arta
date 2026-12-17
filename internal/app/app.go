package app

import (
	"gorm.io/gorm"
	cookiesservice "justcallmesu.com/arta/internal/api/cookies"
	"justcallmesu.com/arta/internal/api/middleware"
	accountrepository "justcallmesu.com/arta/internal/app/repositories/account"
	permissionrepository "justcallmesu.com/arta/internal/app/repositories/permission"
	rolerepository "justcallmesu.com/arta/internal/app/repositories/role"
	userrepository "justcallmesu.com/arta/internal/app/repositories/user"
	authservice "justcallmesu.com/arta/internal/app/services/auth"
	navigationmenuservice "justcallmesu.com/arta/internal/app/services/navigation_menu"
	permissionservice "justcallmesu.com/arta/internal/app/services/permission"
	roleservice "justcallmesu.com/arta/internal/app/services/role"
	tokens "justcallmesu.com/arta/internal/app/services/token"
	userservice "justcallmesu.com/arta/internal/app/services/user"
	"justcallmesu.com/arta/internal/config"
	"justcallmesu.com/arta/internal/database"
)

type Services struct {
	CookieService         *cookiesservice.Service
	AuthService           *authservice.Service
	JWTService            *tokens.Service
	NavigationMenuService *navigationmenuservice.Service
	PermissionService     *permissionservice.Service

	UserService *userservice.Service

	RoleService *roleservice.Service
}

type Repositories struct {
	UserRepository       *userrepository.Repository
	RoleRepository       *rolerepository.Repository
	PermissionRepository *permissionrepository.Repository

	AccountRepository *accountrepository.Repository

	TransactionManager *database.TransactionManager
}

type Middlewares struct {
	AuthMiddleware *middleware.AuthMiddleware
}

func NewRepositories(databaseConnection *gorm.DB) *Repositories {

	return &Repositories{
		UserRepository:       userrepository.NewRepository(databaseConnection),
		RoleRepository:       rolerepository.NewRepository(databaseConnection),
		PermissionRepository: permissionrepository.NewRepository(databaseConnection),
		AccountRepository:    accountrepository.NewRepository(databaseConnection),

		TransactionManager: database.NewTransactionManager(databaseConnection),
	}
}

func NewServices(Repositories *Repositories, configData *config.Config) (*Services, error) {
	cookieService := cookiesservice.NewService(configData.CookieConfig)

	jwtService := tokens.NewService(configData.JWTConfig)

	navigationMenuService := navigationmenuservice.NewService()
	authService := authservice.NewService(Repositories.UserRepository, jwtService, navigationMenuService)

	// User Service
	userService := userservice.NewService(Repositories.UserRepository, Repositories.RoleRepository)

	// Role Service
	roleService := roleservice.NewService(Repositories.RoleRepository, Repositories.UserRepository, Repositories.PermissionRepository)

	// Permission Service

	permissionService := permissionservice.NewService(Repositories.PermissionRepository)

	return &Services{
		CookieService:         cookieService,
		AuthService:           authService,
		JWTService:            jwtService,
		NavigationMenuService: navigationMenuService,
		UserService:           userService,
		RoleService:           roleService,
		PermissionService:     permissionService,
	}, nil
}

func NewMiddlewares(Services *Services) *Middlewares {

	return &Middlewares{
		AuthMiddleware: middleware.NewAuthMiddleware(Services.AuthService, Services.JWTService, Services.CookieService),
	}
}
