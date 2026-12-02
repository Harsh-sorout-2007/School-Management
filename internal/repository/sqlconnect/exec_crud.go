package sqlconnect

import (
	"crypto/rand"
	"database/sql"
	"encoding/base64"
	"errors"
	"fmt"
	"net/http"
	"reflect"
	"restapi/internal/models"
	"restapi/pkg/utils"
	"strconv"

	"golang.org/x/crypto/argon2"
)

func GetExecsDBHandler(execs []models.Exec, r *http.Request) ([]models.Exec, error) {
	db, err := ConnectDb()
	if err != nil {
		return nil, utils.ErrorHandler(err, "Error connecting to database")
	}
	defer db.Close()

	query := `SELECT id, first_name, last_name, email, username, password,
	password_changed_at, user_created_at, password_reset_token,
	password_token_expires, inactive_status, role FROM execs WHERE 1=1`

	var args []interface{}

	query, args = utils.AddFilters(r, query, args)
	query = utils.AddSorting(r, query)

	rows, err := db.Query(query, args...)
	if err != nil {
		return nil, utils.ErrorHandler(err, "Database query error")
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
			&exec.Password,
			&exec.PasswordChangedAt,
			&exec.UserCreatedAt,
			&exec.PasswordResetToken,
			&exec.PasswordTokenExpires,
			&exec.InactiveStatus,
			&exec.Role,
		)

		if err != nil {
			return nil, utils.ErrorHandler(err, "Error scanning database results")
		}

		execs = append(execs, exec)
	}

	if err := rows.Err(); err != nil {
		return nil, utils.ErrorHandler(err, "Error reading database rows")
	}

	return execs, nil
}

func GetExecByIdDBHandler(id int) (models.Exec, error) {
	db, err := ConnectDb()
	if err != nil {
		return models.Exec{}, utils.ErrorHandler(err, "Error connecting to database")
	}
	defer db.Close()

	var exec models.Exec

	query := `SELECT id, first_name, last_name, email, username, password,
	password_changed_at, user_created_at, password_reset_token,
	password_token_expires, inactive_status, role FROM execs WHERE id=$1`

	err = db.QueryRow(query, id).Scan(
		&exec.ID,
		&exec.FirstName,
		&exec.LastName,
		&exec.Email,
		&exec.Username,
		&exec.Password,
		&exec.PasswordChangedAt,
		&exec.UserCreatedAt,
		&exec.PasswordResetToken,
		&exec.PasswordTokenExpires,
		&exec.InactiveStatus,
		&exec.Role,
	)

	if err == sql.ErrNoRows {
		return models.Exec{}, utils.ErrorHandler(err, "Exec not found")
	} else if err != nil {
		return models.Exec{}, utils.ErrorHandler(err, "Database query error")
	}

	return exec, nil
}

func PostExecDBHandler(newExecs []models.Exec) ([]models.Exec, error) {
	db, err := ConnectDb()
	if err != nil {
		return nil, utils.ErrorHandler(err, "Error connecting to database")
	}
	defer db.Close()

	addedExecs := make([]models.Exec, len(newExecs))

	for i, newExec := range newExecs {
		if newExec.Password==""{
			return nil,utils.ErrorHandler(errors.New("password is blank"),"Please enter Password")
		}

		salt:=make([]byte,16)
		_,err:=rand.Read(salt)
		if err!=nil{
			return nil,utils.ErrorHandler(errors.New("failed to generate salt"),"error adding data")
		}

		hash:=argon2.IDKey([]byte(newExec.Password),salt,1,64*1024,4,32)
		saltBase64:=base64.StdEncoding.EncodeToString(salt)
		hashBase64:=base64.StdEncoding.EncodeToString(hash)
		encodedHash:=fmt.Sprintf("%s.%s",saltBase64,hashBase64)
		newExec.Password=encodedHash

		var lastID int

		query := utils.GenerateInsertQuery("execs", newExec)
		values := utils.GetStructValues(newExec)

		err = db.QueryRow(query, values...).Scan(&lastID)
		if err != nil {
			return nil, utils.ErrorHandler(err, "Error inserting into database")
		}

		newExec.ID = lastID
		addedExecs[i] = newExec
	}

	return addedExecs, nil
}

func PutExecDBHandler(id int, updateExec models.Exec) (models.Exec, error) {
	db, err := ConnectDb()
	if err != nil {
		return models.Exec{}, utils.ErrorHandler(err, "Unable to connect to database")
	}
	defer db.Close()

	var existingExec models.Exec

	query := `SELECT id, first_name, last_name, email, username, password,
	password_changed_at, user_created_at, password_reset_token,
	password_token_expires, inactive_status, role FROM execs WHERE id=$1`

	err = db.QueryRow(query, id).Scan(
		&existingExec.ID,
		&existingExec.FirstName,
		&existingExec.LastName,
		&existingExec.Email,
		&existingExec.Username,
		&existingExec.Password,
		&existingExec.PasswordChangedAt,
		&existingExec.UserCreatedAt,
		&existingExec.PasswordResetToken,
		&existingExec.PasswordTokenExpires,
		&existingExec.InactiveStatus,
		&existingExec.Role,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return models.Exec{}, utils.ErrorHandler(err, "Exec not found")
		}
		return models.Exec{}, utils.ErrorHandler(err, "Unable to retrieve data")
	}

	updateExec.ID = existingExec.ID

	query = `UPDATE execs SET first_name=$1, last_name=$2, email=$3,
	username=$4, password=$5, password_changed_at=$6, user_created_at=$7,
	password_reset_token=$8, password_token_expires=$9,
	inactive_status=$10, role=$11 WHERE id=$12`

	_, err = db.Exec(
		query,
		updateExec.FirstName,
		updateExec.LastName,
		updateExec.Email,
		updateExec.Username,
		updateExec.Password,
		updateExec.PasswordChangedAt,
		updateExec.UserCreatedAt,
		updateExec.PasswordResetToken,
		updateExec.PasswordTokenExpires,
		updateExec.InactiveStatus,
		updateExec.Role,
		updateExec.ID,
	)

	if err != nil {
		return models.Exec{}, utils.ErrorHandler(err, "Error updating exec")
	}

	return updateExec, nil
}

func UpdateExecsDBHandler(updates []map[string]interface{}) error {
	db, err := ConnectDb()
	if err != nil {
		return utils.ErrorHandler(err, "Unable to connect to database")
	}
	defer db.Close()

	tx, err := db.Begin()
	if err != nil {
		return utils.ErrorHandler(err, "Error starting transaction")
	}

	for _, update := range updates {
		idValue, ok := update["id"]
		if !ok {
			tx.Rollback()
			return utils.ErrorHandler(fmt.Errorf("missing ID"), "Invalid exec ID in update")
		}

		id, err := strconv.Atoi(fmt.Sprint(idValue))
		if err != nil {
			tx.Rollback()
			return utils.ErrorHandler(err, "Error converting ID to int")
		}

		var exec models.Exec

		query := `SELECT id, first_name, last_name, email, username, password,
		password_changed_at, user_created_at, password_reset_token,
		password_token_expires, inactive_status, role FROM execs WHERE id=$1`

		err = tx.QueryRow(query, id).Scan(
			&exec.ID,
			&exec.FirstName,
			&exec.LastName,
			&exec.Email,
			&exec.Username,
			&exec.Password,
			&exec.PasswordChangedAt,
			&exec.UserCreatedAt,
			&exec.PasswordResetToken,
			&exec.PasswordTokenExpires,
			&exec.InactiveStatus,
			&exec.Role,
		)

		if err != nil {
			tx.Rollback()
			return utils.ErrorHandler(err, "Error retrieving exec")
		}

		execVal := reflect.ValueOf(&exec).Elem()
		execType := execVal.Type()

		for k, v := range update {
			if k == "id" {
				continue
			}

			for i := 0; i < execVal.NumField(); i++ {
				field := execType.Field(i)

				if field.Tag.Get("json") == k+",omitempty" {
					fieldVal := execVal.Field(i)

					if !fieldVal.CanSet() {
						continue
					}

					val := reflect.ValueOf(v)

					if fieldVal.Type() == reflect.TypeOf(sql.NullString{}) {
						if val.Kind() == reflect.String {
							fieldVal.Set(reflect.ValueOf(sql.NullString{
								String: val.String(),
								Valid:  true,
							}))
						}
					} else if val.IsValid() && val.Type().ConvertibleTo(fieldVal.Type()) {
						fieldVal.Set(val.Convert(fieldVal.Type()))
					} else {
						tx.Rollback()
						return utils.ErrorHandler(fmt.Errorf("invalid value for %s", k), "Invalid field value")
					}

					break
				}
			}
		}

		query = `UPDATE execs SET first_name=$1, last_name=$2, email=$3,
		username=$4, password=$5, password_changed_at=$6, user_created_at=$7,
		password_reset_token=$8, password_token_expires=$9,
		inactive_status=$10, role=$11 WHERE id=$12`

		_, err = tx.Exec(
			query,
			exec.FirstName,
			exec.LastName,
			exec.Email,
			exec.Username,
			exec.Password,
			exec.PasswordChangedAt,
			exec.UserCreatedAt,
			exec.PasswordResetToken,
			exec.PasswordTokenExpires,
			exec.InactiveStatus,
			exec.Role,
			exec.ID,
		)

		if err != nil {
			tx.Rollback()
			return utils.ErrorHandler(err, "Error updating exec")
		}
	}

	err = tx.Commit()
	if err != nil {
		return utils.ErrorHandler(err, "Error committing transaction")
	}

	return nil
}

func UpdateExecByIdDBHandler(id int, updates map[string]interface{}) (models.Exec, error) {
	db, err := ConnectDb()
	if err != nil {
		return models.Exec{}, utils.ErrorHandler(err, "Unable to connect to database")
	}
	defer db.Close()

	var exec models.Exec

	query := `SELECT id, first_name, last_name, email, username, password,
	password_changed_at, user_created_at, password_reset_token,
	password_token_expires, inactive_status, role FROM execs WHERE id=$1`

	err = db.QueryRow(query, id).Scan(
		&exec.ID,
		&exec.FirstName,
		&exec.LastName,
		&exec.Email,
		&exec.Username,
		&exec.Password,
		&exec.PasswordChangedAt,
		&exec.UserCreatedAt,
		&exec.PasswordResetToken,
		&exec.PasswordTokenExpires,
		&exec.InactiveStatus,
		&exec.Role,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return models.Exec{}, utils.ErrorHandler(err, "Exec not found")
		}
		return models.Exec{}, utils.ErrorHandler(err, "Unable to retrieve data")
	}

	execVal := reflect.ValueOf(&exec).Elem()
	execType := execVal.Type()

	for k, v := range updates {
		if k == "id" {
			continue
		}

		for i := 0; i < execVal.NumField(); i++ {
			field := execType.Field(i)

			if field.Tag.Get("json") == k+",omitempty" {
				fieldVal := execVal.Field(i)

				if fieldVal.Type() == reflect.TypeOf(sql.NullString{}) {
					if v == nil {
						fieldVal.Set(reflect.ValueOf(sql.NullString{}))
					} else if value, ok := v.(string); ok {
						fieldVal.Set(reflect.ValueOf(sql.NullString{
							String: value,
							Valid:  true,
						}))
					}
				} else {
					val := reflect.ValueOf(v)
					if val.IsValid() && val.Type().ConvertibleTo(fieldVal.Type()) {
						fieldVal.Set(val.Convert(fieldVal.Type()))
					}
				}

				break
			}
		}
	}

	query = `UPDATE execs SET first_name=$1, last_name=$2, email=$3,
	username=$4, password=$5, password_changed_at=$6, user_created_at=$7,
	password_reset_token=$8, password_token_expires=$9,
	inactive_status=$10, role=$11 WHERE id=$12`

	_, err = db.Exec(
		query,
		exec.FirstName,
		exec.LastName,
		exec.Email,
		exec.Username,
		exec.Password,
		exec.PasswordChangedAt,
		exec.UserCreatedAt,
		exec.PasswordResetToken,
		exec.PasswordTokenExpires,
		exec.InactiveStatus,
		exec.Role,
		exec.ID,
	)

	if err != nil {
		return models.Exec{}, utils.ErrorHandler(err, "Error updating exec")
	}

	return exec, nil
}

func DeleteExecByIdDBHandler(id int) error {
	db, err := ConnectDb()
	if err != nil {
		return utils.ErrorHandler(err, "Unable to connect to database")
	}
	defer db.Close()

	result, err := db.Exec("DELETE FROM execs WHERE id=$1", id)
	if err != nil {
		return utils.ErrorHandler(err, "Error deleting exec")
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return utils.ErrorHandler(err, "Error retrieving delete result")
	}

	if rowsAffected == 0 {
		return utils.ErrorHandler(fmt.Errorf("exec with ID %d not found", id), "Exec not found")
	}

	return nil
}

func DeleteExecsDBHandler(ids []int) ([]int, error) {
	db, err := ConnectDb()
	if err != nil {
		return nil, utils.ErrorHandler(err, "Unable to connect to database")
	}
	defer db.Close()

	tx, err := db.Begin()
	if err != nil {
		return nil, utils.ErrorHandler(err, "Error starting transaction")
	}

	stmt, err := tx.Prepare("DELETE FROM execs WHERE id=$1")
	if err != nil {
		tx.Rollback()
		return nil, utils.ErrorHandler(err, "Error preparing delete query")
	}
	defer stmt.Close()

	deletedIDs := []int{}

	for _, id := range ids {
		result, err := stmt.Exec(id)
		if err != nil {
			tx.Rollback()
			return nil, utils.ErrorHandler(err, "Error deleting exec")
		}

		rowsAffected, err := result.RowsAffected()
		if err != nil {
			tx.Rollback()
			return nil, utils.ErrorHandler(err, "Error retrieving delete result")
		}

		if rowsAffected == 0 {
			tx.Rollback()
			return nil, utils.ErrorHandler(fmt.Errorf("ID %d does not exist", id), "Exec not found")
		}

		deletedIDs = append(deletedIDs, id)
	}

	err = tx.Commit()
	if err != nil {
		return nil, utils.ErrorHandler(err, "Error committing transaction")
	}

	return deletedIDs, nil
}

func GetUserByUsername(username string) (*models.Exec, error) {
	db, err := ConnectDb()
	if err != nil {
		return nil, utils.ErrorHandler(err,"Internal Error")
	}

	defer db.Close()
	user := &models.Exec{}
	err = db.QueryRow(`SELECT id,first_name,last_name,email,username,password,inactive_status,role FROM execs WHERE username=$1`, username).Scan(&user.ID, &user.FirstName, &user.LastName, &user.Email, &user.Username, &user.Password, &user.InactiveStatus, &user.Role)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, utils.ErrorHandler(err,"User not found")
		}
		return nil, utils.ErrorHandler(err,"Database query error")
	}
	return user, nil
}
