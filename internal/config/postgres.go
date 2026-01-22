package config

import (
	"errors"
	"fmt"

	pgwrapper "gitlab.mk-dev.ru/pkg-go/go-pg-wrapper/pkg"
	"gitlab.mk-dev.ru/pkg-go/services"
)

type (
	PostgresConfig struct {
		DSN string `mapstructure:"dsn"`
	}

	PostgresService struct {
		Config *PostgresConfig
		viper  *services.ViperService
		DB     *pgwrapper.DBService
	}
)

func NewPostgresService(viper *services.ViperService) *ServiceChainMember {
	return &ServiceChainMember{&PostgresService{
		Config: &PostgresConfig{},
		viper:  viper,
	}}
}

func (s *PostgresService) setupMember(services *Services) error {
	s.viper.BindEnv("postgres.dsn", "POSTGRES_MASTER_DSN")

	if err := s.viper.UnmarshalKey("postgres", s.Config); err != nil {
		return fmt.Errorf("failed to unmarshal postgres config: %w", err)
	}

	// Fallback: если по какой-то причине UnmarshalKey не подтянул env, читаем явно
	if s.Config.DSN == "" {
		s.Config.DSN = s.viper.GetString("postgres.dsn")
	}

	if s.Config.DSN == "" {
		return errors.New("postgres.dsn is required")
	}

	poolConfig := pgwrapper.PoolConfig{
		pgwrapper.PoolKeyMaster: {
			DSN:  s.Config.DSN,
			Role: pgwrapper.DBRoleMaster,
		},
	}

	db, err := pgwrapper.NewDBService(poolConfig)
	if err != nil {
		return fmt.Errorf("failed to initialize pg wrapper: %w", err)
	}

	if err := db.Ping(); err != nil {
		db.Close()
		return fmt.Errorf("failed to ping PostgreSQL: %w", err)
	}
	// Женя это временный коммент чтобы проверить коннект не в логах
	fmt.Println("DB connected successfully")
	s.DB = db
	return nil
}

func (s *PostgresService) appendMemberToServices(services *Services) {
	services.PGWrapper = s.DB
}

func (s *PostgresService) Health() error {
	if s.DB == nil {
		return errors.New("postgres DB not initialized")
	}
	return s.DB.Ping()
}

func (s *PostgresService) Close() error {
	if s.DB != nil {
		return s.DB.Close()
	}
	return nil
}
