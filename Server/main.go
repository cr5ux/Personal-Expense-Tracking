package main

import (
	"log"

	route "PersonalExpenseTracking/Route"
	"PersonalExpenseTracking/db"
)

func main() {

	database, err := db.Connect()
	if err != nil {
		log.Fatalf("could not connect to database: %v", err)
	}
	defer database.Close()

	log.Println("connected to database successfully")

	// setup routes and start server
	r := route.Setup(database)

	log.Println("server running on port 8080")

	if err := r.Run(":8080"); err != nil {
		log.Fatalf("could not start server: %v", err)
	}
}
