package url

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	repos "url_shorty.com/repositories"
)

func DeleteUrl(repo repos.UrlRepository) gin.HandlerFunc {
	return func(c *gin.Context) {
		strId := c.Param("id")
		id, err := strconv.ParseInt(strId, 10, 64)
		ctx := c.Request.Context()

		if err != nil || id < 0 {
			c.JSON(http.StatusBadRequest, gin.H{"message": "invalid request. Please, try again later."})
			return
		}

		if err := repo.Delete(id, ctx); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"message": "Failed to delete the requested item. Please, try again later."})
			return
		}

		c.JSON(http.StatusOK, gin.H{"message": "Url deleted successfuly!"})
	}
}
