package redis

import (
	"context"
	"encoding/json"
	"time"

	"github.com/redis/go-redis/v9"
	"github.com/takiuddinahmed/goauthx/internal/domain"
)

type TokenRepository struct {
	client *redis.Client
}

func NewTokenRepository(client *redis.Client) *TokenRepository {
	return &TokenRepository{client: client}
}

func (r *TokenRepository) CreateToken(ctx context.Context, token *domain.Token) error {
	data, err := json.Marshal(token)
	if err != nil {
		return err
	}

	// Store access token
	err = r.client.Set(ctx, "token:"+token.AccessToken, data, time.Duration(token.ExpiresIn)*time.Second).Err()
	if err != nil {
		return err
	}

	// Store refresh token with longer expiration
	return r.client.Set(ctx, "refresh:"+token.RefreshToken, data, time.Duration(domain.RefreshTokenExpiration)*time.Second).Err()
}

func (r *TokenRepository) GetTokenByAccessToken(ctx context.Context, accessToken string) (*domain.Token, error) {
	data, err := r.client.Get(ctx, "token:"+accessToken).Bytes()
	if err == redis.Nil {
		return nil, domain.ErrTokenExpired
	}
	if err != nil {
		return nil, err
	}

	var token domain.Token
	err = json.Unmarshal(data, &token)
	return &token, err
}

func (r *TokenRepository) DeleteToken(ctx context.Context, accessToken string) error {
	// Get token data to also delete refresh token
	data, err := r.client.Get(ctx, "token:"+accessToken).Bytes()
	if err != nil {
		return err
	}

	var token domain.Token
	if err := json.Unmarshal(data, &token); err != nil {
		return err
	}

	// Delete both access and refresh tokens
	pipe := r.client.Pipeline()
	pipe.Del(ctx, "token:"+accessToken)
	pipe.Del(ctx, "refresh:"+token.RefreshToken)
	_, err = pipe.Exec(ctx)
	return err
}

func (r *TokenRepository) DeleteTokensByUserID(ctx context.Context, userID string) error {
	// This would require a more complex implementation with a secondary index
	// For now, we'll return nil as this is a placeholder
	return nil
}
