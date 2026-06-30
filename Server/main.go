package main

import (
	"log"

	"PersonalExpenseTracking/Handler"
	"PersonalExpenseTracking/Repo"
	route "PersonalExpenseTracking/Route"

	// ws "PersonalExpenseTracking/WebSocket"
	"PersonalExpenseTracking/db"
)

func main() {

	database, err := db.Connect()
	if err != nil {
		log.Fatalf("could not connect to database: %v", err)
	}
	defer database.Close()

	log.Println("connected to database successfully")

	r := route.Setup(database)
	// r := ws.Setup(database)

	userRepo := Repo.NewUserRepository(database)
	userHandler := Handler.NewUserHandler(userRepo)

	r.POST("/login", userHandler.Login)
	r.POST("/logout", userHandler.Logout)
	r.POST("/refresh", userHandler.RefreshToken)

	if err := r.Run(":8080"); err != nil {
		log.Fatalf("could not start server: %v", err)
	}
}
