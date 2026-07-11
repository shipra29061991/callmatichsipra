package dto

import "time"

type GithubOAuthCallbackRequest struct {
	UserID uint
	Code   string
}

type GithubOAuthCallbackResponse struct {
	Connected bool
}

type GithubReposRequest struct {
	ProviderID uint
}

type GithubBranchesRequest struct {
	ProviderID uint
	Owner      string
	Repo       string
}

type GithubCommitsRequest struct {
	ProviderID uint
	Owner      string
	Repo       string
	Branch     string
}

type GithubDownloadCommitRequest struct {
	ProviderID uint
	Owner      string
	Repo       string
	CommitSHA  string
	TargetDir  string
}

type GithubRepoResponse struct {
	ID            int64  `json:"id"`
	Name          string `json:"name"`
	FullName      string `json:"full_name"`
	Private       bool   `json:"private"`
	Description   string `json:"description"`
	HTMLURL       string `json:"html_url"`
	DefaultBranch string `json:"default_branch"`
}

/* ---------- BRANCHES ---------- */

type GithubBranchResponse struct {
	Name   string `json:"name"`
	Commit struct {
		SHA string `json:"sha"`
		URL string `json:"url"`
	} `json:"commit"`
	Protected bool `json:"protected"`
}

/* ---------- COMMITS ---------- */

type GithubCommitResponse struct {
	SHA     string `json:"sha"`
	HTMLURL string `json:"html_url"`

	Commit struct {
		Message string `json:"message"`
		Author  struct {
			Name  string    `json:"name"`
			Email string    `json:"email"`
			Date  time.Time `json:"date"`
		} `json:"author"`
	} `json:"commit"`

	Author *struct {
		Login string `json:"login"`
		ID    int64  `json:"id"`
	} `json:"author"`
}
