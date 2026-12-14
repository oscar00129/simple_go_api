package post

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type Handler struct {
	svc *Service
}

func NewHandler(svc *Service) *Handler {
	return &Handler{
		svc: svc,
	}
}

func (h *Handler) RegisterRoutes(r *gin.Engine) {
	r.GET("/posts", h.GetMany)
	r.GET("/posts/:postId", h.GetOne)
	r.POST("/posts", h.Create)
	r.PUT("/posts/:postId", h.Update)
	r.DELETE("/posts/:postId", h.Delete)
}

type createPostDto struct {
	Title string `json:"title" binding:"required,min=10,max=100"`
	Body  string `json:"body"  binding:"required,min=50,max=254"`
}

type updatePostDto struct {
	Title string `json:"title" binding:"required,min=10,max=100"`
	Body  string `json:"body"  binding:"required,min=50,max=254"`
}

func (h *Handler) GetMany(c *gin.Context) {
	posts, err := h.svc.GetMany(c.Request.Context())
	if err != nil {
		c.Status(http.StatusInternalServerError)
		return
	}

	c.JSON(http.StatusOK, posts)
}

func (h *Handler) GetOne(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("postId"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "invalid id",
		})
		return
	}

	post, err := h.svc.GetOne(c.Request.Context(), uint(id))
	if errors.Is(err, ErrNotFound) {
		c.JSON(http.StatusNotFound, gin.H{
			"error": "post not found",
		})
		return
	}

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "could not get post",
		})
		return
	}

	c.JSON(http.StatusOK, post)
}

func (h *Handler) Create(c *gin.Context) {
	var dto createPostDto
	if err := c.ShouldBindJSON(&dto); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	post, err := h.svc.Create(c.Request.Context(), dto.Title, dto.Body)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "could not create post",
		})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"post": post,
	})
}

func (h *Handler) Update(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("postId"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "invalid id",
		})
		return
	}

	var dto updatePostDto
	if err := c.ShouldBindJSON(&dto); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	err = h.svc.Update(c.Request.Context(), uint(id), dto.Title, dto.Body)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "could not update post",
		})
		return
	}

	c.Status(http.StatusNoContent)
}

func (h *Handler) Delete(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("postId"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "invalid id",
		})
		return
	}

	error := h.svc.Delete(c.Request.Context(), uint(id))
	if error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "could not delete post",
		})
		return
	}

	c.Status(http.StatusNoContent)
}
