package main

import (
	"github.com/valtterisa/go-tutorial/internal/album"

	"github.com/valtterisa/go-tutorial/internal/server"
)

func main() {
	store := album.NewStore([]album.Album{
		{ID: "1", Title: "Blue Train", Artist: "John Coltrane", Price: 56.99},
		{ID: "2", Title: "Jeru", Artist: "Gerry Mulligan", Price: 17.99},
		{ID: "3", Title: "Sarah Vaughan and Clifford Brown", Artist: "Sarah Vaughan", Price: 39.99},
	})

	handler := album.NewHandler(store)
	router := server.NewRouter(handler)
	router.Run(":8080")
}
