package handlers

import (
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"

	"blog-application-go/internal/config"
	"blog-application-go/internal/models"
)

type PostHandler struct{}

func NewPostHandler() *PostHandler {
	return &PostHandler{}
}

func (h *PostHandler) Home(c *gin.Context) {
	var posts []models.Post
	config.DB.Preload("User").Find(&posts)

	c.HTML(http.StatusOK, "home.html", gin.H{
		"Posts": posts,
	})
}

func (h *PostHandler) ViewPost(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))

	var post models.Post
	err := config.DB.
		Preload("User").
		Preload("Comments").
		Preload("Tags").
		First(&post, id).Error

	if err != nil {
		c.Redirect(302, "/")
		return
	}

	c.HTML(http.StatusOK, "viewPost.html", gin.H{
		"Post": post,
	})
}

func (h *PostHandler) ShowCreatePostForm(c *gin.Context) {
	c.HTML(http.StatusOK, "new_post.html", nil)
}

func (h *PostHandler) CreatePost(c *gin.Context) {
	title := c.PostForm("title")
	content := c.PostForm("content")

	if title == "" || content == "" {
		c.String(http.StatusBadRequest, "title and content required")
		return
	}

	// Create excerpt (first 200 chars)
	excerpt := content
	if len(excerpt) > 200 {
		excerpt = excerpt[:200]
	}

	post := models.Post{
		Title:       title,
		Content:     content,
		Excerpt:     excerpt,
		UserID:      1, // placeholder now, until auth is added
		Published:   true,
		PublishedAt: time.Now(),
	}

	result := config.DB.Create(&post)
	if result.Error != nil {
		c.String(500, result.Error.Error())
		return
	}

	c.Redirect(302, "/")
}

func (h *PostHandler) AddComment(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))

	name := c.PostForm("name")
	email := c.PostForm("email")
	commentContent := c.PostForm("comment_content")

	if name == "" || email == "" || commentContent == "" {
		c.String(400, "all fields required")
		return
	}

	comment := models.Comment{
		Name:           name,
		Email:          email,
		CommentContent: commentContent,
		PostID:         uint(id),
	}

	result := config.DB.Create(&comment)
	if result.Error != nil {
		c.String(500, result.Error.Error())
		return
	}

	c.Redirect(302, "/post/"+strconv.Itoa(id))
}

func (h *PostHandler) EditCommentForm(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	var comment models.Comment
	err := config.DB.First(&comment, id).Error

	if err != nil {
		c.Redirect(302, "/")
		return
	}

	c.HTML(http.StatusOK, "edit_comment.html", gin.H{
		"Comment": comment,
	})
}

func (h *PostHandler) UpdateComment(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	name := c.PostForm("name")
	email := c.PostForm("email")
	content := c.PostForm("comment_content")

	if name == "" || email == "" || content == "" {
		c.String(400, "all fields required")
		return
	}

	var comment models.Comment
	err := config.DB.First(&comment, id).Error

	if err != nil {
		c.Redirect(302, "/")
		return
	}
	comment.Name = name
	comment.Email = email
	comment.CommentContent = content

	if err := config.DB.Save(&comment).Error; err != nil {
		c.String(500, err.Error())
		return
	}

	c.Redirect(302, "/post/"+strconv.Itoa(int(comment.PostID)))

}
