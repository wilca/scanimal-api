package config

import (
	"database/sql"
	"fmt"
	"os"

	_ "github.com/go-sql-driver/mysql"
)

type Config struct {
	DBHost     string
	DBPort     string
	DBUser     string
	DBPassword string
	DBName     string
	JWTSecret  string
	JWTExpiry  string
	Port       string
	CORSOrigin string

	FirebaseProjectID    string
	FirebasePrivateKey   string
	FirebaseClientEmail  string
	FirebaseStorageBucket string

	GoogleClientID     string
	GoogleClientSecret string
}

func Load() *Config {
	return &Config{
		DBHost:               getEnv("DB_HOST", "localhost"),
		DBPort:               getEnv("DB_PORT", "3306"),
		DBUser:               getEnv("DB_USER", "root"),
		DBPassword:           getEnv("DB_PASSWORD", ""),
		DBName:               getEnv("DB_NAME", "scanimal"),
		JWTSecret:            getEnv("JWT_SECRET", "change-me-in-production"),
		JWTExpiry:            getEnv("JWT_EXPIRATION", "24h"),
		Port:                 getEnv("PORT", "8080"),
		CORSOrigin:           getEnv("CORS_ORIGIN", "http://localhost:5173"),
		FirebaseProjectID:    getEnv("FIREBASE_PROJECT_ID", ""),
		FirebasePrivateKey:   getEnv("FIREBASE_PRIVATE_KEY", ""),
		FirebaseClientEmail:  getEnv("FIREBASE_CLIENT_EMAIL", ""),
		FirebaseStorageBucket: getEnv("FIREBASE_STORAGE_BUCKET", ""),
		GoogleClientID:       getEnv("GOOGLE_CLIENT_ID", ""),
		GoogleClientSecret:   getEnv("GOOGLE_CLIENT_SECRET", ""),
	}
}

func NewMySQL(cfg *Config) (*sql.DB, error) {
	dsn := fmt.Sprintf(
		"%s:%s@tcp(%s:%s)/%s?parseTime=true&charset=utf8mb4&loc=Local",
		cfg.DBUser, cfg.DBPassword, cfg.DBHost, cfg.DBPort, cfg.DBName,
	)
	db, err := sql.Open("mysql", dsn)
	if err != nil {
		return nil, err
	}
	if err = db.Ping(); err != nil {
		return nil, fmt.Errorf("cannot ping database: %w", err)
	}
	db.SetMaxOpenConns(25)
	db.SetMaxIdleConns(5)
	return db, nil
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
