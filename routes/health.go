package routes

import (
	"github.com/gin-gonic/gin"
	healthUC "url_shorty.com/usecases/health"
)

func health(apiVersionGroup *gin.RouterGroup) {
	apiVersionGroup.GET("health", healthUC.Health())
}
