// Package internal contains dependency imports to ensure they are recorded in go.mod
// This file will be removed once actual implementation uses these packages
package internal

import (
	// HTTP framework
	_ "github.com/gin-gonic/gin"
	
	// PostgreSQL driver
	_ "github.com/jackc/pgx/v5"
	_ "github.com/jackc/pgx/v5/pgxpool"
	
	// Testing framework
	_ "github.com/stretchr/testify"
	
	// Environment variables
	_ "github.com/joho/godotenv"
)