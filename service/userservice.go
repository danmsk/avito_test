package service

import (

	"avito_test/api"
	"avito_test/repository"
)

type UserService struct {
    repo *repository.MemoryStorage
}

func NewUserService(repo *repository.MemoryStorage) *UserService {
	return &UserService {
		repo: repo, 
	}
}

func (s *UserService) SetIsActive(user_id string) error {
	user_to_change, _ := s.repo.GetUser(user_id)
	user := *user_to_change
	user.Is_active = true
	
	return s.repo.UpdateUser(user_id, &user)
}

func (s *UserService) GetReview(user_id string) (string, []*api.PullRequestShort, error) {
	_, err := s.repo.GetUser(user_id)
	var PullRequests []*api.PullRequestShort
	for _, pr := range s.repo.PullRequests {
		if pr.Author_id == user_id {
			PRS := &api.PullRequestShort{
				Pull_request_id: pr.Pull_request_id,
				Pull_request_name: pr.Pull_request_name,
				Author_id: pr.Author_id,
				Status: pr.Status,
			}
			PullRequests = append(PullRequests, PRS)
		}
	}
	return user_id, PullRequests, err 
}

