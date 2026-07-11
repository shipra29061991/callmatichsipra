package aws

import (
	"cm-api/utils"
	"context"
	"errors"
	"fmt"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/ecr"
	"github.com/aws/aws-sdk-go-v2/service/ecr/types"
)

type ECRClient struct {
	client *ecr.Client
}

func NewECRClient(ctx context.Context) (*ECRClient, error) {
	aws_region := utils.GetEnv("AWS_REGION", "ap-south-1")
	logger.Info("starting ecr client", "region", aws_region)
	cfg, err := config.LoadDefaultConfig(ctx, config.WithRegion(aws_region))
	if err != nil {
		return nil, err
	}

	return &ECRClient{
		client: ecr.NewFromConfig(cfg),
	}, nil
}

// EnsureRepository ensures that the given ECR repository exists.
// If it already exists, it returns the existing repository URI.
// If it does not exist, it creates it and returns the new URI.
func (e *ECRClient) EnsureRepository(
	ctx context.Context,
	repoName string,
) (string, error) {

	// 1. Check if repository exists
	logger.Info("getting ecr repository", "name", repoName)
	describeOut, err := e.client.DescribeRepositories(ctx, &ecr.DescribeRepositoriesInput{
		RepositoryNames: []string{repoName},
	})

	logger.Debug("got ecr repositories", "resp", describeOut, "error", err)

	if err == nil {
		logger.Info("got ecr repositories", "length", len(describeOut.Repositories))
		if len(describeOut.Repositories) > 0 {
			logger.Info("returning registry", "uri", describeOut.Repositories[0].RepositoryUri)
			return aws.ToString(describeOut.Repositories[0].RepositoryUri), nil
		}
	}

	// 2. If error is not "RepositoryNotFound", return it
	var notFound *types.RepositoryNotFoundException
	if !errors.As(err, &notFound) {
		logger.Error("error getting ecr repositories", "error", err.Error())
		return "", err
	} else {
		logger.Info("got no repositories", "resp", err)
	}

	logger.Info("creating new ecr repository", "name", repoName)
	// 3. Repository does not exist → create it
	createOut, err := e.client.CreateRepository(ctx, &ecr.CreateRepositoryInput{
		RepositoryName: aws.String(repoName),
		ImageScanningConfiguration: &types.ImageScanningConfiguration{
			ScanOnPush: true,
		},
		ImageTagMutability: types.ImageTagMutabilityMutable,
	})

	logger.Debug("Created ecr repository", "created response", createOut, "error", err)

	if err != nil {
		return "", err
	}

	logger.Info("returning registry", "uri", createOut.Repository.RepositoryUri)
	return aws.ToString(createOut.Repository.RepositoryUri), nil
}

func (c *ECRClient) DeleteRepository(
	ctx context.Context,
	repositoryName string,
	force bool,
) error {
	if repositoryName == "" {
		return fmt.Errorf("repository name cannot be empty")
	}

	_, err := c.client.DeleteRepository(ctx, &ecr.DeleteRepositoryInput{
		RepositoryName: &repositoryName,
		Force:          force,
	})
	if err != nil {
		return fmt.Errorf("failed to delete ECR repository %q: %w", repositoryName, err)
	}

	return nil
}
