package handlers

import (
	"encoding/json"
	"net/http"

	"avito_test/api"
	"avito_test/service"
)

type TeamHandlers struct {
	teamService *service.TeamService
}

func NewTeamHandlers(teamService *service.TeamService) *TeamHandlers {
	return &TeamHandlers{teamService: teamService}
}

func (h *TeamHandlers) CreateTeam(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var team api.Team
	if err := json.NewDecoder(r.Body).Decode(&team); err != nil {
		http.Error(w, "bad json", http.StatusBadRequest)
		return
	}

	if _, err := h.teamService.CreateTeam(&team); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	w.WriteHeader(http.StatusCreated)
}

func (h *TeamHandlers) GetTeam(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	name := r.URL.Query().Get("team")
	if name == "" {
		http.Error(w, "missing team", http.StatusBadRequest)
		return
	}

	team, err := h.teamService.GetTeam(name)
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}

	json.NewEncoder(w).Encode(team)
}
