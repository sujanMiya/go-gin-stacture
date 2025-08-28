package controller

import (
	"crud-app/entity"
	"crud-app/service"

	"github.com/gin-gonic/gin"
)

type VideoController interface {
	FindAll() []entity.Video
	Save(ctx *gin.Context) entity.Video
}
type controller struct {
	service service.VideoService
}
func New(service service.VideoService) VideoController {
	return &controller{service: service}
}
func (c *controller) FindAll() []entity.Video {
	return c.service.FindAll()
}
func (c *controller) Save(ctx *gin.Context) entity.Video {
	var video entity.Video
	// if err := ctx.ShouldBindJSON(&video); err != nil {
	// 	ctx.JSON(400, gin.H{"error": err.Error()})
	// 	return entity.Video{}
	// }
	ctx.BindJSON(&video) // Assuming the JSON binding is correct
	c.service.Save(video)
	return video
}