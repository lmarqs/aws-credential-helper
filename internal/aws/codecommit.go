package aws

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"

	"github.com/lmarqs/aws-credential-helper/internal/credential"
)

// CodeCommit signs the same text as the AWS CLI's credential helper, because the SDK has no call for this password.
func (s Source) CodeCommit(ctx context.Context, registry credential.Registry, path string) (credential.Credential, error) {
	login := login{registry.Host, registry.Region, registry.Profile}
	config, err := login.config(ctx)
	if err != nil {
		return credential.Credential{}, err
	}
	keys, err := config.Credentials.Retrieve(ctx)
	if err != nil {
		return credential.Credential{}, login.failed(err)
	}
	username := keys.AccessKeyID
	if keys.SessionToken != "" {
		username += "%" + keys.SessionToken
	}

	stamp := s.Now().UTC().Format("20060102T150405")
	day := stamp[:8]
	request := sha256.Sum256([]byte("GIT\n/" + path + "\n\nhost:" + registry.Host + "\n\nhost\n"))
	text := "AWS4-HMAC-SHA256\n" + stamp + "\n" + day + "/" + registry.Region + "/codecommit/aws4_request\n" + hex.EncodeToString(request[:])
	key := []byte("AWS4" + keys.SecretAccessKey)
	for _, part := range []string{day, registry.Region, "codecommit", "aws4_request"} {
		key = mac(key, part)
	}
	return credential.Credential{Username: username, Secret: credential.Secret(stamp + "Z" + hex.EncodeToString(mac(key, text)))}, nil
}

func mac(key []byte, text string) []byte {
	hash := hmac.New(sha256.New, key)
	hash.Write([]byte(text))
	return hash.Sum(nil)
}
