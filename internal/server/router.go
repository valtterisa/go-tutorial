package server

import (
	"github.com/valtterisa/go-tutorial/internal/album"

	"github.com/gin-gonic/gin"
)

func NewRouter(h *album.Handler) *gin.Engine {
	router := gin.Default()

	router.GET("/albums", h.GetAll)
	router.POST("/albums", h.Create)
	router.GET("/albums/:id", h.GetByID)
	router.DELETE("/albums/:id", h.DeleteByID)

	router.StaticFile("/scripts.js", "./web/scripts.js")
	router.GET("/", func(c *gin.Context) {
		c.File("./web/index.html")
	})

	return router
}
