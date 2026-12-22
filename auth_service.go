package oneclaw

import (
	"context"

	"github.com/1clawAI/1claw-go-sdk/internal/openapi"
)

// APIKeyToken exchanges a user API key for a JWT. Use when you need to obtain a token manually.
func (s *AuthService) APIKeyToken(ctx context.Context, apiKey string) (*Token, error) {
	resp, httpResp, err := s.client.api.AuthenticationAPI.ApiKeyToken(ctx).
		UserApiKeyTokenRequest(openapi.UserApiKeyTokenRequest{ApiKey: apiKey}).
		Execute()
	if err != nil {
		return nil, wrapAPIError(err, httpResp)
	}
	return tokenFromAPI(resp), nil
}

// AgentToken exchanges agent credentials for a JWT.
func (s *AuthService) AgentToken(ctx context.Context, agentID, apiKey string) (*Token, error) {
	req := openapi.NewAgentTokenRequest(apiKey)
	if agentID != "" {
		req.SetAgentId(agentID)
	}
	resp, httpResp, err := s.client.api.AuthenticationAPI.AgentToken(ctx).
		AgentTokenRequest(*req).
		Execute()
	if err != nil {
		return nil, wrapAPIError(err, httpResp)
	}
	return tokenFromAPI(resp), nil
}

// Login authenticates with email and password.
func (s *AuthService) Login(ctx context.Context, email, password string) (*LoginResult, error) {
	resp, httpResp, err := s.client.api.AuthenticationAPI.Login(ctx).
		LoginRequest(openapi.LoginRequest{Email: email, Password: password}).
		Execute()
	if err != nil {
		return nil, wrapAPIError(err, httpResp)
	}
	return loginResultFromAPI(resp), nil
}

// Me returns the current user profile. Requires an authenticated context.
func (s *AuthService) Me(ctx context.Context) (*UserProfile, error) {
	authCtx, err := s.client.authContext(ctx)
	if err != nil {
		return nil, err
	}
	resp, httpResp, err := s.client.api.AuthenticationAPI.GetMe(authCtx).Execute()
	if err != nil {
		return nil, wrapAPIError(err, httpResp)
	}
	return userProfileFromAPI(resp), nil
}

// HumanFactorAuthPolicy is the resolved HFA policy for treasury actions.
type HumanFactorAuthPolicy struct {
	Policy map[string]interface{} `json:"policy"`
	Source string                 `json:"source"`
}

// GetHumanFactorAuth returns the effective human factor auth policy.
func (s *AuthService) GetHumanFactorAuth(ctx context.Context) (*HumanFactorAuthPolicy, error) {
	var resp HumanFactorAuthPolicy
	err := s.client.doJSON(ctx, "GET", "/v1/auth/human-factor-auth", nil, &resp)
	return &resp, err
}

// SetHumanFactorAuth sets the user-level human factor auth policy.
func (s *AuthService) SetHumanFactorAuth(ctx context.Context, policy map[string]interface{}) (*HumanFactorAuthPolicy, error) {
	var resp HumanFactorAuthPolicy
	err := s.client.doJSON(ctx, "PUT", "/v1/auth/human-factor-auth", map[string]interface{}{"policy": policy}, &resp)
	return &resp, err
}
