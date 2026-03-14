package repository

import (
	"fmt"
	"log"
	"time"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)


type PostgresConfig struct {
	Host     string
	Port     string
	User     string
	Password string
	DBName   string
	SSLMode  string
}


func NewPostgresConnection(cfg PostgresConfig) *gorm.DB {
	dsn := fmt.Sprintf("host=%s user=%s password=%s dbname=%s port=%s sslmode=%s",
		cfg.Host, cfg.User, cfg.Password, cfg.DBName, cfg.Port, cfg.SSLMode)

	var db *gorm.DB
	var err error

	for i := 0; i < 5; i++ {
		db, err = gorm.Open(postgres.Open(dsn), &gorm.Config{})
		if err == nil {
			fmt.Println(" Conexão com o PostgreSQL estabelecida!")
			return db
		}
		fmt.Printf(" Aguardando banco de dados... (tentativa %d/5)\n", i+1)
		time.Sleep(2 * time.Second)
	}

	log.Fatal(" Falha crítica ao conectar no banco:", err)
	return nil
}
