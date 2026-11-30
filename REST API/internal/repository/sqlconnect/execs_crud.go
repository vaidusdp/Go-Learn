package sqlconnect

import (
	"crypto/rand"
	"database/sql"
	"encoding/base64"
	"errors"
	"fmt"
	"log"
	"net/http"
	"reflect"
	"restapi/internal/models"
	"restapi/pkg/utils"
	"strconv"

	"golang.org/x/crypto/argon2"
)

func GetExecsDbHandler(execs []models.Exec, r *http.Request) ([]models.Exec, error) {
	db, err := ConnectDB()
	if err != nil {
		return nil, utils.ErrorHandler(err, "error retrieving data")
	}
	defer db.Close()

	query := "SELECT id, FirstName, LastName, Email, Username, UserCreatedAt, InactiveStatus, Role FROM execs WHERE 1=1"
	var args []interface{}

	query, args = utils.QueryFilter(r, query, args)
	query = utils.AddSorting(r, query)

	rows, err := db.Query(query, args...)
	if err != nil {
		log.Println(err)
		return nil, utils.ErrorHandler(err, "error retrieving data")
	}
	defer rows.Close()

	for rows.Next() {
		var exec models.Exec

		err := rows.Scan(
			&exec.ID,
			&exec.FirstName,
			&exec.LastName,
			&exec.Email,
			&exec.Username,
			&exec.UserCreatedAt,
			&exec.InactiveStatus,
			&exec.Role,
		)
		if err != nil {
			return nil, utils.ErrorHandler(err, "error retrieving data")
		}

		execs = append(execs, exec)
	}

	if err := rows.Err(); err != nil {
		return nil, utils.ErrorHandler(err, "error retrieving data")
	}

	return execs, nil
}

func GetOneExecDbHandler(id int) (models.Exec, error) {
	db, err := ConnectDB()
	if err != nil {
		return models.Exec{}, utils.ErrorHandler(err, "error retrieving data")
	}
	defer db.Close()

	var exec models.Exec

	err = db.QueryRow(
		"SELECT id, FirstName, LastName, Email, Username, InactiveStatus, Role FROM execs WHERE id = @p1",
		id,
	).Scan(
		&exec.ID,
		&exec.FirstName,
		&exec.LastName,
		&exec.Email,
		&exec.Username,
		&exec.InactiveStatus,
		&exec.Role,
	)

	if err != nil {
		fmt.Println(err)
		return models.Exec{}, utils.ErrorHandler(err, "error retrieving data")
	}

	return exec, nil
}

func AddExecsDBHandler(newExecs []models.Exec) ([]models.Exec, error) {
	db, err := ConnectDB()
	if err != nil {
		return nil, utils.ErrorHandler(err, "error adding data")
	}
	defer db.Close()

	query := `
		INSERT INTO dbo.execs (
			FirstName,
			LastName,
			Email,
			Username,
			Password,
			PasswordChangedAt,
			UserCreatedAt,
			PasswordResetToken,
			PasswordTokenExpires,
			InactiveStatus,
			Role
		)
		OUTPUT INSERTED.id
		VALUES (
			@p1, @p2, @p3, @p4, @p5,
			@p6, @p7, @p8, @p9, @p10, @p11
		)
	`

	stmt, err := db.Prepare(query)
	if err != nil {
		return nil, utils.ErrorHandler(err, "error adding data")
	}
	defer stmt.Close()

	addedExecs := make([]models.Exec, len(newExecs))

	for i, newExec := range newExecs {
		if newExec.Password == "" {
			return nil, utils.ErrorHandler(
				errors.New("please enter password"),
				"please enter password",
			)
		}

		salt := make([]byte, 16)

		_, err = rand.Read(salt)
		if err != nil {
			return nil, utils.ErrorHandler(
				err,
				"failed to generate salt",
			)
		}

		hash := argon2.IDKey(
			[]byte(newExec.Password),
			salt,
			1,
			64*1024,
			4,
			32,
		)

		saltBase64 := base64.StdEncoding.EncodeToString(salt)
		hashBase64 := base64.StdEncoding.EncodeToString(hash)

		newExec.Password = fmt.Sprintf("%s.%s", saltBase64, hashBase64)

		err = stmt.QueryRow(
			newExec.FirstName,
			newExec.LastName,
			newExec.Email,
			newExec.Username,
			newExec.Password,
			newExec.PasswordChangedAt,
			newExec.UserCreatedAt,
			newExec.PasswordResetToken,
			newExec.PasswordTokenExpires,
			newExec.InactiveStatus,
			newExec.Role,
		).Scan(&newExec.ID)

		if err != nil {
			return nil, utils.ErrorHandler(err, "error adding data")
		}

		addedExecs[i] = newExec
	}

	return addedExecs, nil
}

func PatchExecDbHandler(updates []map[string]interface{}) error {
	db, err := ConnectDB()
	if err != nil {
		return utils.ErrorHandler(err, "error updating data")
	}
	defer db.Close()

	tx, err := db.Begin()
	if err != nil {
		return utils.ErrorHandler(err, "error starting transaction")
	}

	for _, update := range updates {
		idStr, ok := update["id"].(string)
		if !ok {
			tx.Rollback()
			return utils.ErrorHandler(fmt.Errorf("invalid ID"), "invalid Id")
		}

		id, err := strconv.Atoi(idStr)
		if err != nil {
			tx.Rollback()
			return utils.ErrorHandler(err, "invalid Id")
		}

		var execFromDb models.Exec

		err = tx.QueryRow(
			"SELECT id, FirstName, LastName, Email, Username, InactiveStatus, Role FROM execs WHERE id = @p1",
			id,
		).Scan(
			&execFromDb.ID,
			&execFromDb.FirstName,
			&execFromDb.LastName,
			&execFromDb.Email,
			&execFromDb.Username,
			&execFromDb.InactiveStatus,
			&execFromDb.Role,
		)

		if err != nil {
			tx.Rollback()
			return utils.ErrorHandler(err, "Exec not found")
		}

		execVal := reflect.ValueOf(&execFromDb).Elem()
		execType := execVal.Type()

		for k, v := range update {
			if k == "id" {
				continue
			}

			for i := 0; i < execVal.NumField(); i++ {
				field := execType.Field(i)

				if field.Tag.Get("json") == k+",omitempty" {
					fieldVal := execVal.Field(i)

					if fieldVal.CanSet() {
						val := reflect.ValueOf(v)

						if val.IsValid() && val.Type().ConvertibleTo(fieldVal.Type()) {
							fieldVal.Set(val.Convert(fieldVal.Type()))
						} else {
							tx.Rollback()
							return utils.ErrorHandler(
								fmt.Errorf("cannot convert value for field %s", k),
								"invalid field value",
							)
						}
					}
					break
				}
			}
		}

		_, err = tx.Exec(
			`UPDATE execs
			SET FirstName = @p1,
				LastName = @p2,
				Email = @p3,
				Username = @p4,
				InactiveStatus = @p5,
				Role = @p6
			WHERE id = @p7`,
			execFromDb.FirstName,
			execFromDb.LastName,
			execFromDb.Email,
			execFromDb.Username,
			execFromDb.InactiveStatus,
			execFromDb.Role,
			execFromDb.ID,
		)

		if err != nil {
			tx.Rollback()
			return utils.ErrorHandler(err, "error updating data")
		}
	}

	err = tx.Commit()
	if err != nil {
		return utils.ErrorHandler(err, "error committing transaction")
	}

	return nil
}

func PatchOneExecDbHandler(id int, updates map[string]interface{}) (models.Exec, error) {
	db, err := ConnectDB()
	if err != nil {
		log.Println(err)
		return models.Exec{}, utils.ErrorHandler(err, "error updating data")
	}
	defer db.Close()

	var existingExec models.Exec

	err = db.QueryRow(
		"SELECT id, FirstName, LastName, Email, Username, InactiveStatus, Role FROM execs WHERE id = @p1",
		id,
	).Scan(
		&existingExec.ID,
		&existingExec.FirstName,
		&existingExec.LastName,
		&existingExec.Email,
		&existingExec.Username,
		&existingExec.InactiveStatus,
		&existingExec.Role,
	)

	if err != nil {
		return models.Exec{}, utils.ErrorHandler(err, "error retrieving exec")
	}

	execVal := reflect.ValueOf(&existingExec).Elem()
	execType := execVal.Type()

	for k, v := range updates {
		if k == "id" {
			continue
		}

		for i := 0; i < execVal.NumField(); i++ {
			field := execType.Field(i)

			if field.Tag.Get("json") == k+",omitempty" {
				fieldVal := execVal.Field(i)
				val := reflect.ValueOf(v)

				if fieldVal.CanSet() && val.IsValid() && val.Type().ConvertibleTo(fieldVal.Type()) {
					fieldVal.Set(val.Convert(fieldVal.Type()))
				} else {
					return models.Exec{}, utils.ErrorHandler(
						fmt.Errorf("invalid value for field %s", k),
						"invalid field value",
					)
				}
				break
			}
		}
	}

	_, err = db.Exec(
		`UPDATE execs
		SET FirstName = @p1,
			LastName = @p2,
			Email = @p3,
			Username = @p4,
			InactiveStatus = @p5,
			Role = @p6
		WHERE id = @p7`,
		existingExec.FirstName,
		existingExec.LastName,
		existingExec.Email,
		existingExec.Username,
		existingExec.InactiveStatus,
		existingExec.Role,
		existingExec.ID,
	)

	if err != nil {
		return models.Exec{}, utils.ErrorHandler(err, "error updating data")
	}

	return existingExec, nil
}

func DeleteOneExecDbHandler(id int) error {
	db, err := ConnectDB()
	if err != nil {
		return utils.ErrorHandler(err, "error deleting data")
	}
	defer db.Close()

	result, err := db.Exec("DELETE FROM execs WHERE id = @p1", id)
	if err != nil {
		return utils.ErrorHandler(err, "error deleting data")
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return utils.ErrorHandler(err, "error deleting data")
	}

	if rowsAffected == 0 {
		return utils.ErrorHandler(sql.ErrNoRows, "Exec not found")
	}

	return nil
}

func GetUserByUsername(username string) (*models.Exec, error) {
	db, err := ConnectDB()
	if err != nil {
		return nil, utils.ErrorHandler(err, "internal error")
	}
	defer db.Close()

	user := &models.Exec{}
	err = db.QueryRow("SELECT id, FirstName, LastName, Email, Username, Password, InactiveStatus, Role FROM dbo.execs WHERE Username = @p1", username).Scan(&user.ID, &user.FirstName, &user.LastName, &user.Email, &user.Username, &user.Password, &user.InactiveStatus, &user.Role)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, utils.ErrorHandler(err, "user not found")
		}
		return nil, utils.ErrorHandler(err, "user not found")
	}
	return user, nil
}
