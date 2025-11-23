package service

import (
	"errors"
	"avito_test/api"
	"avito_test/repository"
)

type TeamService struct {
    repo *repository.MemoryStorage
}

func NewTeamService(repo *repository.MemoryStorage) *TeamService {
	return &TeamService {
		repo: repo, 
	}
}

func (s *TeamService) CreateTeam(team *api.Team) (*api.Team, error) {
	_, err := s.repo.GetTeam(team.Team_name)
	if err == nil {
		return nil, errors.New("team already exists")
	}
	for _, member := range team.Members {

		user := &api.User{
			User_id:   member.User_id,
			Username:  member.Username,
			Team_name: team.Team_name,
			Is_active: member.Is_active,
		}
		if _, err := s.repo.GetUser(member.User_id); err == nil {
			s.repo.UpdateUser(member.User_id, user)
		} else {
			s.repo.AddUser(user)
		}
	}
	err = s.repo.AddTeam(team)
	if err != nil {
		return nil, err
	}

	return team, nil
}

func (s *TeamService) GetTeam(team_name string) (*api.Team, error) {
	return s.repo.GetTeam(team_name)
}

