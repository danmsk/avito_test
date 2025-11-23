package api



type ErrorResponse struct {
	Error struct {
		Code string `json:"code"`
		Message string `json:"message"`
	}
}

type TeamMember struct {
	User_id string `json:"user_id"`
	Username string `json:"username"`
	Is_active bool `json:"is_active"`
}

type Team struct {
	Team_name string `json:"team_name"`
	Members []TeamMember `json:"members"`
}

type User struct {
	User_id string `json:"user_id"`
	Username string `json:"username"`
	Team_name string `json:"team_name"`
	Is_active bool `json:"is_active"`
}

type PullRequest struct {
	Pull_request_id string `json:"pull_request_id"`
	Pull_request_name string `json:"pull_request_name"`
	Author_id string `json:"author_id"`
	Status string `json:"status"`
	Assigned_reviewers []string `json:"assigned_reviewers"`
	Created_at string `json:"createdAt"`
	Merged_at string `json:"mergedAt"`
}

type PullRequestShort struct {
	Pull_request_id string `json:"pull_request_id"`
	Pull_request_name string `json:"pull_request_name"`
	Author_id string `json:"author_id"`
	Status string `json:"status"`
}