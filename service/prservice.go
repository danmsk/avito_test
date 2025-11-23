package service

import (
	"errors"
	"time"

	"avito_test/api"
	"avito_test/repository"
)

type PRService struct {
    repo *repository.MemoryStorage
}


func NewPRService(repo *repository.MemoryStorage) *PRService {
	return &PRService {
		repo: repo, 
	}
}

func (s *PRService) CreatePR(pull_request_id, pull_request_name, author_id string) error {
	author, err := s.repo.GetUser(author_id)
	if err != nil {
		return errors.New("No such author")
	}

	team, err := s.repo.GetTeam(author.Team_name)
	if err != nil {
		return errors.New("No such team")
	}

	new_pr := &api.PullRequest{
		Pull_request_id:   pull_request_id,
        Pull_request_name: pull_request_name,
        Author_id:         author_id,
        Status:            "OPEN",
        Assigned_reviewers: []string{},
        Created_at:         time.Now().Format(time.RFC3339),
		Merged_at:			"",
	}

	var reviewers []string
	for _, member := range team.Members {
		if len(reviewers) < 2 && member.Is_active && member.User_id != author_id {
			reviewers = append(reviewers, member.User_id)
		}
	}
	new_pr.Assigned_reviewers = reviewers
	err = s.repo.AddPR(new_pr)
	return err
}

func (s *PRService) MergePR(pull_request_id string) (*api.PullRequest, error) {
	pr, err := s.repo.GetPR(pull_request_id)
	if err != nil {
		return nil, errors.New("No such PR")
	}
	pr.Status = "MERGED"
	pr.Merged_at = time.Now().Format(time.RFC3339)
	return pr, nil
}

func (s *PRService) ReassignPR(pull_request_id, old_user_id string) (*api.PullRequest, string, error) {
	pr, err := s.repo.GetPR(pull_request_id) 
	old_user, err := s.repo.GetUser(old_user_id)
	reviewers := pr.Assigned_reviewers
	isReviewer := false
	reviewer_id := -1
	team, _ := s.repo.GetTeam(old_user.Team_name)
	if err != nil {
		return nil, "", errors.New("No such PR or User")
	}
	if pr.Status == "MERGED" {
		return nil, "", errors.New("Cannot reassign on merged PR")
	}
	for i, r := range reviewers {
		if r == old_user_id {
			isReviewer = true
			reviewer_id = i
		}
	}
	if !isReviewer {
		return nil, "", errors.New("Reviewer is not assigned to this PR")
	}
	for _, member := range team.Members {
		if (member.Is_active) && (member.User_id != old_user_id) {
			reviewers[reviewer_id] = member.User_id
			s.repo.UpdatePR(pull_request_id, pr)
			return pr, reviewers[reviewer_id], nil
		}
	}
	
	return nil, "", errors.New("No active replacement candidate in team")

}

