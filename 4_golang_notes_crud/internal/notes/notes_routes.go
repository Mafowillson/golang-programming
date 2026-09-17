package notes

import (
	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

func RegisterRoutes(r *gin.Engine, db *mongo.Database) {
	// create the repo and handler once at startup
	repo := NewRepo(db)
	handl := NewHandler(repo)

	notesGroup := r.Group("/notes")
	{
		notesGroup.POST("", handl.CreateNote)
		notesGroup.GET("", handl.ListNotes)
		notesGroup.GET("/:id", handl.GetNoteByID)
		notesGroup.PUT("/:id", handl.UpdatedNoteByID)
		notesGroup.DELETE("/id", handl.DeleteNotesByID)
	}
}
