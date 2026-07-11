package auth

import (
	"encoding/json"
	"fmt"
	"hash/fnv"
	"net/http"
	"os"
	"strings"

	"github.com/gin-gonic/gin"
	"golang.org/x/oauth2"
	"gorm.io/gorm"
)

const (
	bitbucketStateProvider = "bitbucket"
	bitbucketLoginFlow     = "bitbucket_login"
	bitbucketSignupFlow    = "bitbucket_signup"
)

type bitbucketOAuthUser struct {
	AccountID   string `json:"account_id"`
	DisplayName string `json:"display_name"`
	Nickname    string `json:"nickname"`
	Username    string `json:"username"`
	UUID        string `json:"uuid"`
}

type bitbucketOAuthEmail struct {
	Email       string `json:"email"`
	IsPrimary   bool   `json:"is_primary"`
	IsConfirmed bool   `json:"is_confirmed"`
}

type bitbucketOAuthEmailList struct {
	Values []bitbucketOAuthEmail `json:"values"`
}

func RegisterBitbucketOAuthAuthRoutes(api *gin.RouterGroup, db *gorm.DB) {
	handler := newProviderOAuthAuthHandler(
		db,
		bitbucketStateProvider,
		"Bitbucket",
		bitbucketLoginFlow,
		bitbucketSignupFlow,
		getBitbucketOauthConfig,
		fetchBitbucketIdentity,
		func(db *gorm.DB, userID uint, identity providerIdentity) error {
			username := identity.Username
			if username == "" {
				username = identity.Email
			}
			return saveSignupProviderRecord(db, userID, "Bitbucket", "bitbucket", username, identity.ProviderID)
		},
	)
	handler.register(api)
}

func getBitbucketOauthConfig(flowType string) *oauth2.Config {
	clientID := os.Getenv("BITBUCKET_OAUTH_CLIENT_ID")
	clientSecret := os.Getenv("BITBUCKET_OAUTH_CLIENT_SECRET")
	redirectURL := os.Getenv("BITBUCKET_OAUTH_REDIRECT_URL")

	if redirectURL == "" {
		redirectURL = "http://localhost:8000/apis/auth/bitbucket/callback"
	}

	if flowType == bitbucketLoginFlow {
		redirectURL += "/login"
	}

	if flowType == bitbucketSignupFlow {
		redirectURL += "/signup"
	}

	return &oauth2.Config{
		ClientID:     clientID,
		ClientSecret: clientSecret,
		RedirectURL:  redirectURL,
		Scopes:       []string{"account", "email"},
		Endpoint: oauth2.Endpoint{
			AuthURL:  "https://bitbucket.org/site/oauth2/authorize",
			TokenURL: "https://bitbucket.org/site/oauth2/access_token",
		},
	}
}

func fetchBitbucketIdentity(client *http.Client) (providerIdentity, error) {
	resp, err := client.Get("https://api.bitbucket.org/2.0/user")
	if err != nil {
		return providerIdentity{}, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return providerIdentity{}, fmt.Errorf("bitbucket user returned status %d", resp.StatusCode)
	}

	var user bitbucketOAuthUser
	if err := json.NewDecoder(resp.Body).Decode(&user); err != nil {
		return providerIdentity{}, err
	}

	emailResp, err := client.Get("https://api.bitbucket.org/2.0/user/emails")
	if err == nil {
		defer emailResp.Body.Close()
		if emailResp.StatusCode == http.StatusOK {
			var emailList bitbucketOAuthEmailList
			if err := json.NewDecoder(emailResp.Body).Decode(&emailList); err == nil {
				for _, email := range emailList.Values {
					if email.Email != "" && email.IsPrimary && email.IsConfirmed {
						return providerIdentity{Email: email.Email, Username: providerUsernameFromBitbucketUser(&user), ProviderID: stableBitbucketProviderID(user)}, nil
					}
				}
				for _, email := range emailList.Values {
					if email.Email != "" && email.IsConfirmed {
						return providerIdentity{Email: email.Email, Username: providerUsernameFromBitbucketUser(&user), ProviderID: stableBitbucketProviderID(user)}, nil
					}
				}
				for _, email := range emailList.Values {
					if email.Email != "" {
						return providerIdentity{Email: email.Email, Username: providerUsernameFromBitbucketUser(&user), ProviderID: stableBitbucketProviderID(user)}, nil
					}
				}
			}
		}
	}

	if user.Username != "" {
		return providerIdentity{Email: fmt.Sprintf("%s@bitbucket.invalid", user.Username), Username: user.Username, ProviderID: stableBitbucketProviderID(user)}, nil
	}
	if user.Nickname != "" {
		return providerIdentity{Email: fmt.Sprintf("%s@bitbucket.invalid", user.Nickname), Username: user.Nickname, ProviderID: stableBitbucketProviderID(user)}, nil
	}
	if user.DisplayName != "" {
		slug := strings.ToLower(strings.ReplaceAll(user.DisplayName, " ", "."))
		return providerIdentity{Email: fmt.Sprintf("%s@bitbucket.invalid", slug), Username: user.DisplayName, ProviderID: stableBitbucketProviderID(user)}, nil
	}
	if user.UUID != "" {
		u := strings.Trim(user.UUID, "{}")
		u = strings.ReplaceAll(u, "-", "")
		return providerIdentity{Email: fmt.Sprintf("%s@bitbucket.invalid", u), Username: user.UUID, ProviderID: stableBitbucketProviderID(user)}, nil
	}

	return providerIdentity{}, fmt.Errorf("bitbucket account has no usable email")
}

func providerUsernameFromBitbucketUser(user *bitbucketOAuthUser) string {
	switch {
	case user.Nickname != "":
		return user.Nickname
	case user.Username != "":
		return user.Username
	case user.DisplayName != "":
		return user.DisplayName
	case user.UUID != "":
		return user.UUID
	default:
		return user.AccountID
	}
}

func stableBitbucketProviderID(user bitbucketOAuthUser) int64 {
	value := user.AccountID
	if value == "" {
		value = user.UUID
	}
	if value == "" {
		value = user.Username
	}
	if value == "" {
		value = user.Nickname
	}
	if value == "" {
		value = user.DisplayName
	}

	h := fnv.New64a()
	_, _ = h.Write([]byte(value))
	return int64(h.Sum64() & 0x7fffffffffffffff)
}
