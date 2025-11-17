package main

import (
	"blog-application-go/internal/config"
	"blog-application-go/internal/handlers"

	"github.com/gin-gonic/gin"
)

func main() {
	config.InitDB()

	r := gin.Default()
	r.LoadHTMLGlob("templates/*.html")

	ph := handlers.NewPostHandler()

	r.GET("/", ph.Home)
	r.GET("/post/:id", ph.ViewPost)

	r.GET("/posts/new", ph.ShowCreatePostForm)
	r.POST("/posts", ph.CreatePost)

	r.POST("/post/:id/comment", ph.AddComment)

	r.GET("/comment/:id/edit", ph.EditCommentForm)
	r.POST("comment/:id/update", ph.UpdateComment)

	r.Run(":8080")
}
