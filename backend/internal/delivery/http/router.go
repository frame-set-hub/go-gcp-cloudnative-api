package httpdelivery

import (
	"github.com/gin-gonic/gin"

	"github.com/framest/go-gcp-cloudnative-api/backend/internal/delivery/http/handler"
	"github.com/framest/go-gcp-cloudnative-api/backend/internal/delivery/http/middleware"
	"github.com/framest/go-gcp-cloudnative-api/backend/internal/usecase"
)

func NewRouter(
	authUC *usecase.AuthUseCase,
	taskUC *usecase.TaskUseCase,
	jwt usecase.JWTService,
	corsOrigins []string,
) *gin.Engine {
	gin.SetMode(gin.ReleaseMode)
	r := gin.New()
	r.Use(gin.Recovery())
	r.Use(middleware.CORS(corsOrigins))

	ah := handler.NewAuthHandler(authUC)
	th := handler.NewTaskHandler(taskUC)

	r.GET("/health", func(c *gin.Context) { c.JSON(200, gin.H{"status": "ok"}) })

	v1 := r.Group("/api/v1")
	{
		v1.POST("/auth/register", ah.Register)
		v1.POST("/auth/login", ah.Login)

		authz := v1.Group("")
		authz.Use(middleware.JWTAuth(jwt))
		authz.GET("/tasks", th.List)
		authz.POST("/tasks", th.Create)
		authz.GET("/tasks/:id", th.Get)
		authz.PATCH("/tasks/:id/status", th.PatchStatus)
		authz.DELETE("/tasks/:id", th.Delete)
		authz.POST("/events/publish", th.PublishDemo)
	}

	return r
}
