package kube

import (
	"cm-api/bitbucket"
	"cm-api/github"
	"cm-api/gitlab"
	"cm-api/models"
	"cm-api/repository"
	"context"
	"fmt"
	"net/url"
	"strings"

	"gorm.io/gorm"
)

type ResolvedGitSource struct {
	ProviderID   uint
	ProviderKind string
	RepoURL      string
	PrivateKey   string
	AccessToken  string
}

func ResolveGitSource(ctx context.Context, db *gorm.DB, userID uint, sourceProviderID uint, gitRepo string) (*ResolvedGitSource, error) {
	providerRepo := repository.NewProviderRepo(db)
	privateKeyRepo := repository.NewPrivateKeyConfigRepository(db)

	provider, err := providerRepo.GetByID(sourceProviderID)
	if err == nil {
		if provider.UserID == userID {
			switch normalizeProviderKind(provider) {
			case "ssh":
				privateKey, err := privateKeyRepo.GetById(ctx, uint(provider.InstallationID))
				if err != nil {
					return nil, err
				}

				return &ResolvedGitSource{
					ProviderID:   sourceProviderID,
					ProviderKind: "ssh",
					RepoURL:      gitRepo,
					PrivateKey:   privateKey.PrivateKey,
				}, nil
			case "github":
				token, err := github.GetInstallationTokenByProviderID(ctx, db, sourceProviderID)
				if err != nil {
					return nil, err
				}

				repoPath := normalizeRepoPath(gitRepo)
				return &ResolvedGitSource{
					ProviderID:   sourceProviderID,
					ProviderKind: "github",
					RepoURL:      buildRepoURL("github.com", repoPath, "x-access-token", token.AccessToken),
					AccessToken:  token.AccessToken,
				}, nil
			case "gitlab":
				token, err := gitlab.GetAccessToken(ctx, db, userID)
				if err != nil {
					return nil, err
				}

				return &ResolvedGitSource{
					ProviderID:   sourceProviderID,
					ProviderKind: "gitlab",
					RepoURL:      buildRepoURL("gitlab.com", normalizeRepoPath(gitRepo), "oauth2", token),
					AccessToken:  token,
				}, nil
			case "bitbucket":
				token, err := bitbucket.GetAccessToken(ctx, db, userID)
				if err != nil {
					return nil, err
				}

				return &ResolvedGitSource{
					ProviderID:   sourceProviderID,
					ProviderKind: "bitbucket",
					RepoURL:      buildRepoURL("bitbucket.org", normalizeRepoPath(gitRepo), "x-token-auth", token),
					AccessToken:  token,
				}, nil
			default:
				return nil, fmt.Errorf("unsupported provider type: %s", provider.Name)
			}
		}
	} else if err != gorm.ErrRecordNotFound {
		return nil, err
	}

	// Backward compatibility for existing services that still store the raw private key ID.
	privateKey, err := privateKeyRepo.GetById(ctx, sourceProviderID)
	if err != nil {
		return nil, err
	}

	return &ResolvedGitSource{
		ProviderID:   sourceProviderID,
		ProviderKind: "ssh",
		RepoURL:      gitRepo,
		PrivateKey:   privateKey.PrivateKey,
	}, nil
}

func normalizeProviderKind(provider *models.Provider) string {
	name := strings.ToLower(strings.TrimSpace(provider.Name))
	switch name {
	case "ssh", "github", "gitlab", "bitbucket":
		return name
	default:
		return strings.ToLower(strings.TrimSpace(provider.AppSlug))
	}
}

func normalizeRepoPath(repo string) string {
	repo = strings.TrimSpace(repo)
	repo = strings.TrimSuffix(repo, ".git")

	if strings.HasPrefix(repo, "git@") {
		if idx := strings.Index(repo, ":"); idx >= 0 {
			return strings.TrimPrefix(repo[idx+1:], "/")
		}
	}

	if strings.Contains(repo, "://") {
		if parsed, err := url.Parse(repo); err == nil {
			return strings.Trim(parsed.Path, "/")
		}
	}

	return strings.Trim(repo, "/")
}

func buildRepoURL(host, repoPath, username, token string) string {
	u := &url.URL{
		Scheme: "https",
		Host:   host,
		Path:   "/" + strings.TrimPrefix(repoPath, "/") + ".git",
		User:   url.UserPassword(username, token),
	}
	return u.String()
}

func splitGitHubRepoPath(repoPath string) (string, string, error) {
	parts := strings.Split(strings.Trim(normalizeRepoPath(repoPath), "/"), "/")
	if len(parts) < 2 {
		return "", "", fmt.Errorf("invalid github repo path: %s", repoPath)
	}
	return parts[0], parts[1], nil
}

func buildGitHubArchiveURL(owner, repo, ref string) string {
	return fmt.Sprintf("https://api.github.com/repos/%s/%s/zipball/%s", owner, repo, ref)
}

func buildGitLabArchiveURL(projectPath, repoName, commit string) string {
	return fmt.Sprintf("https://gitlab.com/%s/-/archive/%s/%s-%s.zip", strings.Trim(projectPath, "/"), commit, repoName, commit)
}
