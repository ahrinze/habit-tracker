package main

import (
	"log"

	"github.com/ahrinze/habit-tracker/internal/infrastructure/config"
	"github.com/ahrinze/habit-tracker/internal/infrastructure/database/postgres"
	"github.com/google/uuid"
	"github.com/joho/godotenv"
)

type User struct {
	ID       string
	username string
}

type Auth struct {
	user_id  uuid.UUID
	password string
}

func main() {
	log.Print("Started seeding\n")

	// Load env into the environment
	err := godotenv.Load()
	if err != nil {
		log.Println(err)
	}

	cfg := config.Load()

	db, err := postgres.New(cfg)
	if err != nil {
		log.Fatal(err)
	}

	query := `
		WITH new_user AS (
			INSERT INTO users 
				(username) 
			VALUES 
				($1), ($2), ($3) 
			ON CONFLICT 
				(username) 
			DO NOTHING
			RETURNING id
		)
		INSERT INTO auths 
			(user_id, password_hash)
		SELECT 
			id, $4
		FROM new_user
	`

	// Inserting a new user with credentials;
	log.Print("Inserting a user with credentials")
	_, err = db.DB.Query(
		query,
		"john",
		"mary",
		"odogwu",
		"$argon2id$v=19$m=65536, t=2, p=3$eKebc/9PLLueYGh11HRe6w$s9FxMp1HXfDRRx87bTs2aDatG+Lp3DDnXWAgd9e6v8c",
	)
	if err != nil {
		log.Fatal(err)
	}

	// Close the database
	db.Close()
}
