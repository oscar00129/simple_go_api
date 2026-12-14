package main

import (
	"log"
	"os"

	"github.com/gin-gonic/gin"
	"oscar00129.github.com/internal/database"
	"oscar00129.github.com/internal/env"
	"oscar00129.github.com/internal/post"
)

func init() {
	env.LoadEnvVariables()
}

func main() {
	db, err := database.Connect(os.Getenv("CONNECTION_STRING"))
	if err != nil {
		log.Fatal("could not connect to the database: ", err)
	}

	database.Migrate(db)

	store := post.NewGormStore(db)
	svc := post.NewService(store)
	handler := post.NewHandler(svc)

	r := gin.Default()
	handler.RegisterRoutes(r)
	log.Fatal(r.Run())
}
