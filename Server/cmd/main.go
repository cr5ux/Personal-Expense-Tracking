package main

import (
	"log"

	auth "PersonalExpenseTracking/Internal/Auth"
	config "PersonalExpenseTracking/Internal/Config"
	route "PersonalExpenseTracking/Internal/Route"

	// ws "PersonalExpenseTracking/WebSocket"
	"PersonalExpenseTracking/Internal/db"
)

func main() {

	database, err := db.Connect()
	if err != nil {
		log.Fatalf("could not connect to database: %v", err)
	}
	defer database.Close()

	log.Println("connected to database successfully")

	cfg := config.Load()

	oidcService, err := auth.NewOIDCService(cfg)
	if err != nil {
		log.Fatalf("could not create OIDC service: %v", err)
	}
	r := route.Setup(database, oidcService, cfg)

	// r := ws.Setup(database)

	// userRepo := Repo.NewUserRepository(database)
	// userHandler := Handler.NewUserHandler(userRepo)

	// r.POST("/login", userHandler.Login)
	// r.POST("/logout", userHandler.Logout)
	// r.POST("/refresh", userHandler.RefreshToken)

	if err := r.Run(":8080"); err != nil {
		log.Fatalf("could not start server: %v", err)
	}
}
