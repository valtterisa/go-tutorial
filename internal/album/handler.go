package album

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

type Handler struct {
	store *Store
}

func NewHandler(store *Store) *Handler {
	return &Handler{store: store}
}

func (h *Handler) GetAll(c *gin.Context) {
	c.IndentedJSON(http.StatusOK, h.store.All())
}

func (h *Handler) Create(c *gin.Context) {
	var newAlbum Album

	if err := c.BindJSON(&newAlbum); err != nil {
		c.IndentedJSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	created := h.store.Create(newAlbum)
	c.IndentedJSON(http.StatusCreated, created)
}

func (h *Handler) GetByID(c *gin.Context) {
	id := c.Param("id")

	if album, ok := h.store.Get(id); ok {
		c.IndentedJSON(http.StatusOK, album)
		return
	}

	c.IndentedJSON(http.StatusNotFound, gin.H{"message": "album not found"})
}

func (h *Handler) DeleteByID(c *gin.Context) {
	id := c.Param("id")

	if album, ok := h.store.Delete(id); ok {
		c.IndentedJSON(http.StatusOK, album)
		return
	}

	c.IndentedJSON(http.StatusNotFound, gin.H{"message": "album not found"})
}
