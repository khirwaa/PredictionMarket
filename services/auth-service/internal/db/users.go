package db

import (
	"database/sql"
)

type User struct {
	ID            string
	Email         string
	WalletAddress string
}

// CreateUserIfNotExists inserts the user and returns true if the row was
// newly inserted. Returns false if the user already existed — this makes
// it safe to call on duplicate webhook deliveries from Privy.
func CreateUserIfNotExists(database *sql.DB, privyID, email, walletAddress string) (bool, error) {
	result, err := database.Exec(`
		INSERT INTO users (user_id, email, wallet_address, created_at)
		VALUES ($1, $2, $3, now())
		ON CONFLICT (user_id) DO NOTHING
	`, privyID, email, walletAddress)

	if err != nil {
		return false, err
	}

	rows, _ := result.RowsAffected()
	return rows == 1, nil
}

func GetUserByID(database *sql.DB, privyID string) (*User, error) {
	row := database.QueryRow(`
		SELECT id, email, wallet_address FROM users WHERE id = $1
	`, privyID)

	var u User
	err := row.Scan(&u.ID, &u.Email, &u.WalletAddress)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	return &u, err
}
