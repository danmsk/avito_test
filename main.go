package main

import (
	"log"
	"net/http"

	"avito_test/handlers"
	"avito_test/repository"
	"avito_test/service"
)

func main() {
	repo := repository.NewMemoryStorage()

	teamService := service.NewTeamService(repo)
	userService := service.NewUserService(repo)
	prService := service.NewPRService(repo)

	teamHandlers := handlers.NewTeamHandlers(teamService)
	userHandlers := handlers.NewUserHandlers(userService)
	prHandlers := handlers.NewPRHandlers(prService)

	http.HandleFunc("/team/create", teamHandlers.CreateTeam)
	http.HandleFunc("/team/get", teamHandlers.GetTeam)

	http.HandleFunc("/user/activate", userHandlers.SetIsActive)
	http.HandleFunc("/user/reviews", userHandlers.GetReviews)

	http.HandleFunc("/pr/create", prHandlers.CreatePR)
	http.HandleFunc("/pr/merge", prHandlers.MergePR)
	http.HandleFunc("/pr/reassign", prHandlers.ReassignPR)

	log.Println("Starting server on :8080...")
	err := http.ListenAndServe(":8080", nil)
	if err != nil {
		log.Fatalf("Server failed to start: %v", err)
	}
}
