package aws

import (
	"cm-api/dto"
	"context"
	"encoding/base64"
	"fmt"
	"strings"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/ecr"
)

func (c *ECRClient) GetAuth(ctx context.Context) (*dto.ECRAuth, error) {
	out, err := c.client.GetAuthorizationToken(ctx, &ecr.GetAuthorizationTokenInput{})
	if err != nil {
		return nil, err
	}

	if len(out.AuthorizationData) == 0 {
		return nil, fmt.Errorf("no authorization data returned from ECR")
	}

	authData := out.AuthorizationData[0]

	decoded, err := base64.StdEncoding.DecodeString(
		aws.ToString(authData.AuthorizationToken),
	)
	if err != nil {
		return nil, err
	}

	parts := strings.SplitN(string(decoded), ":", 2)
	if len(parts) != 2 {
		return nil, fmt.Errorf("invalid authorization token format")
	}

	// ProxyEndpoint example:
	// https://940482415263.dkr.ecr.ap-south-1.amazonaws.com
	registry := strings.TrimPrefix(
		aws.ToString(authData.ProxyEndpoint),
		"https://",
	)

	return &dto.ECRAuth{
		Username: parts[0], // always "AWS"
		Password: parts[1],
		Registry: registry,
	}, nil
}
