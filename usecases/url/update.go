package url

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"url_shorty.com/models"
	repos "url_shorty.com/repositories"
)

func UpdateUrl(repo repos.UrlRepository) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, err := strconv.ParseInt(c.Param("id"), 10, 64)

		if err != nil || id < 0 {
			c.JSON(http.StatusBadRequest, gin.H{"message": "invalid request. Please, try again later."})
			return
		}

		var url models.Url

		if err = c.ShouldBindJSON(&url); err != nil {
			c.JSON(http.StatusUnprocessableEntity, gin.H{"message": "Could not update URL. Please, try again later."})
			return
		}

		aftdRows, err := repo.Update(url, id, c.Request.Context())

		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"message": "We could not update your URL. Please, try again later."})
			return
		}

		c.JSON(http.StatusInternalServerError, gin.H{"message": "Updated URL(s): " + strconv.FormatInt(*aftdRows, 10)})
	}
}
