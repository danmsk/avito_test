package repository

import (
    "errors"
    "sync"
    
    "avito_test/api"
)

type MemoryStorage struct {
    mu           sync.RWMutex
    Teams map[string]*api.Team
    Users map[string]*api.User
    PullRequests map[string]*api.PullRequest
}

func NewMemoryStorage() *MemoryStorage {
    return &MemoryStorage{
        Teams: make(map[string]*api.Team),
        Users: make(map[string]*api.User),
        PullRequests: make(map[string]*api.PullRequest),
    }
}

func (s *MemoryStorage) AddTeam(team *api.Team) error {
    s.mu.Lock()
    defer s.mu.Unlock()

    if _, exists := s.Teams[team.Team_name]; exists {
        err := errors.New("team already exists")
        return err
    }
    s.Teams[team.Team_name] = team
    return nil
}

func (s *MemoryStorage) GetTeam(team_name string) (*api.Team, error) {
    s.mu.RLock()
    defer s.mu.RUnlock()
    
    if _, exists := s.Teams[team_name]; exists {
        return s.Teams[team_name], nil
    }
    err := errors.New("team not found")
    return nil, err
}

func (s *MemoryStorage) UpdateTeam(team_name string, team *api.Team) error {
    s.mu.Lock()
    defer s.mu.Unlock()
    
    if old_team, exists := s.Teams[team_name]; exists {
        *old_team = *team
        return nil
    }
    err := errors.New("team not found")
    return err
}

func (s *MemoryStorage) AddUser(user *api.User) error {
    s.mu.Lock()
    defer s.mu.Unlock()
    
    if _, exists := s.Users[user.User_id]; exists {
        err := errors.New("User already exists")
        return err
    }
    s.Users[user.User_id] = user
    return nil
}

func (s *MemoryStorage) GetUser(user_id string) (*api.User, error) {
    s.mu.RLock()
    defer s.mu.RUnlock()
    
    if _, exists := s.Users[user_id]; exists {
        return s.Users[user_id], nil
    }
    err := errors.New("User not found")
    return nil, err
}

func (s *MemoryStorage) UpdateUser(user_id string, user *api.User) error {
    s.mu.Lock()
    defer s.mu.Unlock()
    
    if old_user, exists := s.Users[user_id]; exists {
        *old_user = *user
        return nil
    }
    err := errors.New("User not found")
    return err
}

func (s *MemoryStorage) AddPR(pr *api.PullRequest) error {
    s.mu.Lock()
    defer s.mu.Unlock()
    
    if _, exists := s.PullRequests[pr.Pull_request_id]; exists {
        err := errors.New("PR already exists")
        return err
    }
    s.PullRequests[pr.Pull_request_id] = pr
    return nil
}

func (s *MemoryStorage) GetPR(pull_request_id string) (*api.PullRequest, error) {
    s.mu.RLock()
    defer s.mu.RUnlock()
    
    if _, exists := s.PullRequests[pull_request_id]; exists {
        return s.PullRequests[pull_request_id], nil
    }
    err := errors.New("PR not found")
    return nil, err
}

func (s *MemoryStorage) UpdatePR(pull_request_id string, pr *api.PullRequest) error {
    s.mu.Lock()
    defer s.mu.Unlock()
    
    if old_pr, exists := s.PullRequests[pull_request_id]; exists {
        *old_pr = *pr
        return nil
    }
    err := errors.New("PR not found")
    return err
}
