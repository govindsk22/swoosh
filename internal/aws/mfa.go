package aws

import (
	"context"
	"fmt"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/sts"
)

type SessionCredentials struct {
	AccessKeyID     string
	SecretAccessKey string
	SessionToken    string
	Expiration      time.Time
}

func GetSessionToken(profileName string, mfaSerial string, tokenCode string) (*SessionCredentials, error) {
	// Load config for the specific profile
	cfg, err := config.LoadDefaultConfig(context.TODO(),
		config.WithSharedConfigProfile(profileName),
	)
	if err != nil {
		return nil, fmt.Errorf("failed to load aws config: %w", err)
	}

	client := sts.NewFromConfig(cfg)

	input := &sts.GetSessionTokenInput{
		SerialNumber: aws.String(mfaSerial),
		TokenCode:    aws.String(tokenCode),
	}

	output, err := client.GetSessionToken(context.TODO(), input)
	if err != nil {
		return nil, fmt.Errorf("failed to get session token: %w", err)
	}

	if output.Credentials == nil {
		return nil, fmt.Errorf("received nil credentials from STS")
	}

	return &SessionCredentials{
		AccessKeyID:     *output.Credentials.AccessKeyId,
		SecretAccessKey: *output.Credentials.SecretAccessKey,
		SessionToken:    *output.Credentials.SessionToken,
		Expiration:      *output.Credentials.Expiration,
	}, nil
}
