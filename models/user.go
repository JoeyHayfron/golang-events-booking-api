package models

import (
	"errors"

	"github.com/JoeyHayfron/events-booking-api/db"
	"github.com/JoeyHayfron/events-booking-api/utils"
)

type User struct {
	ID       int64
	Email    string `binding:"required"`
	Password string `binding:"required"`
}

func (u User) Save() error {
	query := "INSERT INTO users (email, password) VALUES(?, ?)"
	stmt, err := db.DB.Prepare(query)

	if err != nil {
		return nil
	}

	hashedPassword, err := utils.HashPassword(u.Password)

	if err != nil {
		return err
	}

	res, err := stmt.Exec(u.Email, hashedPassword)

	defer stmt.Close()

	if err != nil {
		return err
	}

	id, err := res.LastInsertId()

	u.ID = id

	if err != nil {
		return err
	}

	return nil
}

func (u *User) ValidateCredentials() error {
	query := "SELECT id, password from users where email = ?"

	stmt, err := db.DB.Prepare(query)

	if err != nil {
		return errors.New("invalid credentials")
	}

	var userPassword string
	row := stmt.QueryRow(u.Email)
	row.Scan(&u.ID, &userPassword)

	passwordIsValid := utils.ComparePasswords(userPassword, u.Password)

	if !passwordIsValid {
		return errors.New("invalid credentials")
	}

	return nil
}
