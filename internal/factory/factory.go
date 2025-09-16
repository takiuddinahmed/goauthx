package factory

import (
	"database/sql"

	"github.com/redis/go-redis/v9"
	"github.com/takiuddinahmed/goauthx/config"
	"github.com/takiuddinahmed/goauthx/internal/domain"
	postgresRepo "github.com/takiuddinahmed/goauthx/internal/repository/postgres"
	redisRepo "github.com/takiuddinahmed/goauthx/internal/repository/redis"
	"github.com/takiuddinahmed/goauthx/internal/usecase"
)

// Factory handles the creation of all dependencies
type Factory struct {
	cfg         *config.Config
	db          *sql.DB
	redis       *redis.Client
	userRepo    domain.AuthRepository
	tokenRepo   domain.TokenRepository
	authUsecase domain.AuthUsecase
}

// NewFactory creates a new factory instance
func NewFactory(cfg *config.Config, db *sql.DB, redis *redis.Client) *Factory {
	return &Factory{
		cfg:   cfg,
		db:    db,
		redis: redis,
	}
}

// GetUserRepository returns the user repository
func (f *Factory) GetUserRepository() domain.AuthRepository {
	if f.userRepo == nil {
		f.userRepo = postgresRepo.NewUserRepository(f.db)
	}
	return f.userRepo
}

// GetTokenRepository returns the token repository
func (f *Factory) GetTokenRepository() domain.TokenRepository {
	if f.tokenRepo == nil {
		f.tokenRepo = redisRepo.NewTokenRepository(f.redis)
	}
	return f.tokenRepo
}

// GetAuthUsecase returns the auth usecase
func (f *Factory) GetAuthUsecase() domain.AuthUsecase {
	if f.authUsecase == nil {
		f.authUsecase = usecase.NewAuthUsecase(
			f.GetUserRepository(),
			f.GetTokenRepository(),
			f.cfg,
		)
	}
	return f.authUsecase
}
