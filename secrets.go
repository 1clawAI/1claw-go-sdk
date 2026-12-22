package oneclaw

import (
	"context"

	"github.com/1clawAI/1claw-go-sdk/internal/openapi"
)

// Put creates or updates a secret.
func (s *SecretsService) Put(ctx context.Context, vaultID, path, value string, secretType string) (*SecretMetadata, error) {
	authCtx, err := s.client.authContext(ctx)
	if err != nil {
		return nil, err
	}
	req := openapi.PutSecretRequest{Value: value}
	if secretType != "" {
		req.Type = &secretType
	}
	resp, httpResp, err := s.client.api.SecretsAPI.PutSecret(authCtx, vaultID, path).
		PutSecretRequest(req).
		Execute()
	if err != nil {
		return nil, wrapAPIError(err, httpResp)
	}
	sm := secretMetadataFromAPI(resp)
	return &sm, nil
}

// Get retrieves a decrypted secret.
func (s *SecretsService) Get(ctx context.Context, vaultID, path string) (*Secret, error) {
	authCtx, err := s.client.authContext(ctx)
	if err != nil {
		return nil, err
	}
	resp, httpResp, err := s.client.api.SecretsAPI.GetSecret(authCtx, vaultID, path).Execute()
	if err != nil {
		return nil, wrapAPIError(err, httpResp)
	}
	return secretFromAPI(resp), nil
}

// Delete deletes a secret.
func (s *SecretsService) Delete(ctx context.Context, vaultID, path string) error {
	authCtx, err := s.client.authContext(ctx)
	if err != nil {
		return err
	}
	httpResp, err := s.client.api.SecretsAPI.DeleteSecret(authCtx, vaultID, path).Execute()
	return wrapAPIError(err, httpResp)
}

// List lists secrets in a vault.
func (s *SecretsService) List(ctx context.Context, vaultID string) (*SecretList, error) {
	authCtx, err := s.client.authContext(ctx)
	if err != nil {
		return nil, err
	}
	resp, httpResp, err := s.client.api.SecretsAPI.ListSecrets(authCtx, vaultID).Execute()
	if err != nil {
		return nil, wrapAPIError(err, httpResp)
	}
	return secretListFromAPI(resp), nil
}
