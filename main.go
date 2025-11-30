package main

import (
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
)

// Use curl http://0.0.0.0:8080/albums

// CSRF: see
// https://www.baeldung.com/postman-send-csrf-token
// https://github.com/utrack/gin-csrf
// https://pkg.go.dev/github.com/toolkits/gin-csrf
// https://medium.com/@sarahwang9/csrf-protection-with-go-gin-gorilla-csrf-and-keycloak-integration-f8a91800f67f
// https://github.com/gorilla/csrf

// album represents data about a record album.
type album struct {
	ID     string  `json:"id"`
	Title  string  `json:"title"`
	Artist string  `json:"artist"`
	Price  float64 `json:"price"`
}

// albums slice to seed record album data.
var albums = []album{
	{ID: "1", Title: "Blue Train", Artist: "John Coltrane", Price: 56.99},
	{ID: "2", Title: "Jeru", Artist: "Gerry Mulligan", Price: 17.99},
	{ID: "3", Title: "Sarah Vaughan and Clifford Brown", Artist: "Sarah Vaughan", Price: 39.99},
}

func main() {

	// Load from config or generate securely
	//key := []byte("a-32-byte-long-secret-key-1234567890!") // must be exactly 32 bytes
	//if len(key) != 32 {
	//	log.Fatal("CSRF key must be 32 bytes long")
	//}

	router := gin.Default()
	//store := cookie.NewStore([]byte("secret"))
	//router.Use(sessions.Sessions("mysession", store))
	//router.Use(CsrfProtection(key))
	//router.Use(csrf.Middleware(csrf.Options{
	//	Secret: "secret123",
	//	ErrorFunc: func(c *gin.Context) {
	//		c.String(400, "CSRF token mismatch")
	//		c.Abort()
	//	},
	//}))

	// Add CSRF middleware
	//router.Use(csrf.Protect([]byte("32-byte-long-auth-key")))

	router.GET("/albums", getAlbums)
	router.GET("/albums/:id", getAlbumByID)
	router.POST("/albums", postAlbums)

	//router.Run("localhost:8080")

	// Start server on port 8080 (default)
	// Server will listen on 0.0.0.0:8080
	if err := router.Run(); err != nil {
		log.Fatalf("failed to run server: %v", err)
	}

}

// getAlbums responds with the list of all albums as JSON.
func getAlbums(c *gin.Context) {
	c.IndentedJSON(http.StatusOK, albums)
}

// postAlbums adds an album from JSON received in the request body.
func postAlbums(c *gin.Context) {
	var newAlbum album

	// Call BindJSON to bind the received JSON to
	// newAlbum.
	if err := c.BindJSON(&newAlbum); err != nil {
		return
	}

	// Add the new album to the slice.
	albums = append(albums, newAlbum)
	c.IndentedJSON(http.StatusCreated, newAlbum)
}

// getAlbumByID locates the album whose ID value matches the id
// parameter sent by the client, then returns that album as a response.
func getAlbumByID(c *gin.Context) {
	id := c.Param("id")

	// Loop over the list of albums, looking for
	// an album whose ID value matches the parameter.
	for _, a := range albums {
		if a.ID == id {
			c.IndentedJSON(http.StatusOK, a)
			return
		}
	}
	c.IndentedJSON(http.StatusNotFound, gin.H{"message": "album not found"})
}

/*
func CsrfProtection(key []byte) gin.HandlerFunc {
	csrfMiddleware := csrf.Protect(
		key,
		csrf.Secure(true), // false in development
		csrf.ErrorHandler(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			http.Error(w, "CSRF token invalid", http.StatusForbidden)
		})),
	)
	return adapter.Wrap(csrfMiddleware) // wraps Gorilla middleware to Gin
}
*/
