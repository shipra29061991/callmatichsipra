package aws

import "strings"

func ExtractECRRegistry(repositoryURI string) string {
	if idx := strings.Index(repositoryURI, "/"); idx != -1 {
		return repositoryURI[:idx]
	}
	return repositoryURI
}
