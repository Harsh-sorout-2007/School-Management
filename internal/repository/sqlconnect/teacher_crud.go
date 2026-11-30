package sqlconnect

import (
	"database/sql"
	"fmt"
	"log"
	"net/http"
	"reflect"
	ml "restapi/internal/models"
	"strconv"
	"strings"
)

func isValidSortOrder(order string) bool {
	return order == "asc" || order == "desc"
}

func isValidSortField(field string) bool {
	validFields := map[string]bool{
		"id":         true,
		"first_name": true,
		"last_name":  true,
		"email":      true,
		"class":      true,
		"subject":    true,
	}
	return validFields[field]
}

func addSorting(r *http.Request, query string) string {
	sortParams := r.URL.Query()["sortby"]
	if len(sortParams) > 0 {
		query += " ORDER BY"
		for i, param := range sortParams {
			parts := strings.Split(param, ":")
			if len(parts) != 2 {
				continue
			}
			field, order := parts[0], parts[1]
			if !isValidSortField(field) || !isValidSortOrder(order) {
				continue
			}

			if i > 0 {
				query += ","
			}
			query += " " + field + " " + order
		}
	}
	return query
}

func addFilters(r *http.Request, query string, args []interface{}) (string, []interface{}) {
	params := map[string]string{
		"first_name": "first_name",
		"last_name":  "last_name",
		"email":      "email",
		"class":      "class",
		"subject":    "subject",
	}
	for param, dbField := range params {
		value := r.URL.Query().Get(param)
		if value != "" {
			query += " AND " + dbField + " =$1"
			args = append(args, value)
		}
	}
	return query, args
}

func GetTeachersDBHandler(teachers []ml.Teacher, r *http.Request) ([]ml.Teacher, error) {
	db, err := ConnectDb()
	if err != nil {
		// http.Error( "Error connecting the database", http.StatusInternalServerError)
		return nil, err
	}
	defer db.Close()

	query := "SELECT id,first_name,last_name,email,class,subject FROM teachers WHERE 1=1"
	var args []interface{}

	query, args = addFilters(r, query, args)

	query = addSorting(r, query)

	rows, err := db.Query(query, args...)
	if err != nil {
		fmt.Println(err)
		// http.Error(w, "Database Query Error", http.StatusInternalServerError)
		return nil, err
	}
	defer rows.Close()

	// teacherList := make([]ml.Teacher, 0)
	for rows.Next() {
		var teacher ml.Teacher
		err := rows.Scan(&teacher.ID, &teacher.FirstName, &teacher.LastName, &teacher.Email, &teacher.Class, &teacher.Subject)
		if err != nil {
			// http.Error(w, "Error scanning database results", http.StatusInternalServerError)
			return nil, err
		}
		teachers = append(teachers, teacher)
	}
	if err := rows.Err(); err != nil {
		// http.Error(w, "Error reading database rows", http.StatusInternalServerError)
		return nil, err
	}
	return teachers, nil
}

func GetTeacherByIdDBHandler(id int) (ml.Teacher, error) {
	db, err := ConnectDb()
	if err != nil {
		// http.Error(w, "Error connecting the database", http.StatusInternalServerError)
		return ml.Teacher{}, err
	}
	defer db.Close()

	var teacher ml.Teacher
	err = db.QueryRow("SELECT id, first_name,last_name,email,class,subject FROM teachers WHERE id=$1", id).Scan(&teacher.ID, &teacher.FirstName, &teacher.LastName, &teacher.Email, &teacher.Class, &teacher.Subject)
	if err == sql.ErrNoRows {
		// http.Error(w, "Teacher Not found", http.StatusNotFound)
		return ml.Teacher{}, err
	} else if err != nil {
		fmt.Println(err)
		// http.Error(w, "Database query error", http.StatusInternalServerError)
		return ml.Teacher{}, err
	}
	return teacher, nil
}

func PostTeacherDBHandler(newTeachers []ml.Teacher) ([]ml.Teacher, error) {
	db, err := ConnectDb()
	if err != nil {
		// http.Error(w, "Error connecting the database", http.StatusInternalServerError)
		return nil, err
	}
	defer db.Close()
	query := "INSERT INTO teachers (first_name, last_name, email, class, subject) VALUES ($1, $2, $3, $4, $5) RETURNING id"

	addedTeachers := make([]ml.Teacher, len(newTeachers))

	for i, newTeacher := range newTeachers {
		var lastID int

		err := db.QueryRow(
			query,
			newTeacher.FirstName,
			newTeacher.LastName,
			newTeacher.Email,
			newTeacher.Class,
			newTeacher.Subject,
		).Scan(&lastID)

		if err != nil {
			// http.Error(w, "Error inserting into database", http.StatusInternalServerError)
			return nil, err
		}

		newTeacher.ID = lastID
		addedTeachers[i] = newTeacher
	}
	return addedTeachers, nil
}

func PutTeacherDBHandler(id int, updateTeacher ml.Teacher) (ml.Teacher, error) {
	db, err := ConnectDb()
	if err != nil {
		// http.Error(w, "Unable to connect to database", http.StatusInternalServerError)
		log.Println(err)
		return ml.Teacher{}, err
	}
	defer db.Close()

	var existingTeacher ml.Teacher
	err = db.QueryRow("SELECT id , first_name,last_name,email,class,subject FROM teachers WHERE id=$1", id).Scan(&existingTeacher.ID, &existingTeacher.FirstName, &existingTeacher.LastName, &existingTeacher.Email, &existingTeacher.Class, &existingTeacher.Subject)

	if err != nil {
		if err == sql.ErrNoRows {
			// http.Error(w, "Teacher not found", http.StatusNotFound)
			return ml.Teacher{}, err
		}
		// http.Error(w, "Unable to retrieve data", http.StatusInternalServerError)
		log.Println(err)
		return ml.Teacher{}, err
	}

	updateTeacher.ID = existingTeacher.ID
	_, err = db.Exec("UPDATE teachers SET first_name=$1, last_name=$2,email=$3,class=$4,subject=$5 WHERE id=$6", updateTeacher.FirstName, updateTeacher.LastName, updateTeacher.Email, updateTeacher.Class, updateTeacher.Subject, updateTeacher.ID)
	if err == sql.ErrNoRows {
		// http.Error(w, "Error updating teacher", http.StatusInternalServerError)
		return ml.Teacher{}, err
	}
	return updateTeacher, nil
}

func UpdateTeachersDBHandler(updates []map[string]interface{}) error {
	db, err := ConnectDb()
	if err != nil {
		// http.Error(w, "Unable to connect to database", http.StatusInternalServerError)
		log.Println(err)
		return err
	}
	defer db.Close()

	tx, err := db.Begin()

	if err != nil {
		// http.Error(w, "Errort starting transaction", http.StatusInternalServerError)
		return err
	}

	for _, update := range updates {
		idStr, ok := update["id"].(string)
		if !ok {
			tx.Rollback()
			// http.Error(w, "Invalid teacher ID in update", http.StatusBadRequest)
			return err
		}

		id, err := strconv.Atoi(idStr)
		if err != nil {
			tx.Rollback()
			// http.Error(w, "Error converting ID to int", http.StatusBadRequest)
			return err
		}

		var teacherFromDb ml.Teacher
		err = tx.QueryRow("SELECT id , first_name,last_name,email,class,subject From teachers where id=$1", id).Scan(&teacherFromDb.ID, &teacherFromDb.FirstName, &teacherFromDb.LastName, &teacherFromDb.Email, &teacherFromDb.Class, &teacherFromDb.Subject)
		if err != nil {
			if err == sql.ErrNoRows {
				tx.Rollback()
				// http.Error(w, "Teacher not found", http.StatusNotFound)
				return err
			}
			tx.Rollback()
			// http.Error(w, "Error retrieving teacher", http.StatusInternalServerError)
			return err
		}

		teacherVal := reflect.ValueOf(&teacherFromDb).Elem()
		teacherType := teacherVal.Type()

		for k, v := range update {
			if k == "id" {
				continue //skip updating id field
			}
			for i := 0; i < teacherVal.NumField(); i++ {
				field := teacherType.Field(i)
				if field.Tag.Get("json") == k+",omitempty" {
					fieldVal := teacherVal.Field(i)
					if fieldVal.CanSet() {
						val := reflect.ValueOf(v)
						if val.Type().ConvertibleTo(fieldVal.Type()) {
							fieldVal.Set(val.Convert(fieldVal.Type()))
						} else {
							tx.Rollback()
							log.Printf("cannot convert %v to %v", val.Type(), fieldVal.Type())
							return err
						}
					}
					break
				}
			}
		}
		_, err = tx.Exec("UPDATE teachers SET first_name=$1,last_name=$2,email=$3,class=$4,subject=$5 WHERE id=$6", teacherFromDb.FirstName, teacherFromDb.LastName, teacherFromDb.Email, teacherFromDb.Class, teacherFromDb.Subject, teacherFromDb.ID)
		if err != nil {
			tx.Rollback()
			// http.Error(w, "Error updating teacher", http.StatusInternalServerError)
			return err
		}
	}

	err = tx.Commit()
	if err != nil {
		// http.Error(w, "Error Committing transaction", http.StatusInternalServerError)
		return err
	}
	return nil
}

func UpdateTeacherByIdDBHandler(id int, updates map[string]interface{}) (ml.Teacher, error) {
	db, err := ConnectDb()
	if err != nil {
		// http.Error(w, "Unable to connect to database", http.StatusInternalServerError)
		log.Println(err)
		return ml.Teacher{}, err
	}
	defer db.Close()

	var existingTeacher ml.Teacher
	err = db.QueryRow("SELECT id , first_name,last_name,email,class,subject FROM teachers WHERE id=$1", id).Scan(&existingTeacher.ID, &existingTeacher.FirstName, &existingTeacher.LastName, &existingTeacher.Email, &existingTeacher.Class, &existingTeacher.Subject)

	if err != nil {
		if err == sql.ErrNoRows {
			// http.Error(w, "Teacher not found", http.StatusNotFound)
			return ml.Teacher{}, err
		}
		// http.Error(w, "Unable to retrieve data", http.StatusInternalServerError)
		log.Println(err)
		return ml.Teacher{}, err
	}

	teacherVal := reflect.ValueOf(&existingTeacher).Elem()
	teacherType := teacherVal.Type()

	for k, v := range updates {
		for i := 0; i < teacherVal.NumField(); i++ {
			field := teacherType.Field(i)
			if field.Tag.Get("json") == k+",omitempty" {
				if teacherVal.Field(i).CanSet() {
					teacherVal.Field(i).Set(reflect.ValueOf(v).Convert(teacherVal.Field(i).Type()))
				}
			}
		}
	}

	_, err = db.Exec("UPDATE teachers SET first_name=$1, last_name=$2,email=$3,class=$4,subject=$5 WHERE id=$6", existingTeacher.FirstName, existingTeacher.LastName, existingTeacher.Email, existingTeacher.Class, existingTeacher.Subject, existingTeacher.ID)
	if err == sql.ErrNoRows {
		// http.Error(w, "Error updating teacher", http.StatusInternalServerError)
		return ml.Teacher{}, err
	}
	return existingTeacher, nil
}

func DeleteTeacherByIdDBHandler(id int) error {
	db, err := ConnectDb()
	if err != nil {
		// http.Error(w, "Unable to connect to database", http.StatusInternalServerError)
		log.Println(err)
		return err
	}
	defer db.Close()

	result, err := db.Exec("DELETE FROM teachers WHERE id=$1", id)
	if err != nil {
		// http.Error(w, "Error Deleting Teacher ", http.StatusInternalServerError)
		return err
	}
	rowsAffected, err := result.RowsAffected()
	if err != nil {
		// http.Error(w, "Error retrieving delete result", http.StatusInternalServerError)
		return err
	}

	if rowsAffected == 0 {
		// http.Error(w, "Teacher not Found", http.StatusNotFound)
		return err
	}
	return nil
}

func DeleteTeachersdDBHandler(ids []int) ([]int, error) {
	db, err := ConnectDb()
	if err != nil {
		// http.Error(w, "Unable to connect to database", http.StatusInternalServerError)
		log.Println(err)
		return nil, err
	}
	defer db.Close()

	tx, err := db.Begin()
	if err != nil {
		// http.Error(w, "Error starting Transaction ", http.StatusBadRequest)
		return nil, err
	}

	stmt, err := tx.Prepare("DELETE FROM teachers WHERE id=$1")
	if err != nil {
		tx.Rollback()
		// http.Error(w, "Error preparing delete query", http.StatusInternalServerError)
		return nil, err
	}
	defer stmt.Close()

	deletedIds := []int{}
	for _, id := range ids {
		result, err := stmt.Exec(id)
		if err != nil {
			tx.Rollback()
			// http.Error(w, "Error deleting teacher", http.StatusInternalServerError)
			return nil, err
		}

		rowsAffected, err := result.RowsAffected()
		if err != nil {
			tx.Rollback()
			// http.Error(w, "Error retrieving delete result", http.StatusInternalServerError)
			return nil, err
		}

		if rowsAffected > 0 {
			deletedIds = append(deletedIds, id)
		}

		if rowsAffected < 1 {
			tx.Rollback()
			// http.Error(w, fmt.Sprintf("ID %d does not exist", id), http.StatusInternalServerError)
			return nil, err
		}
	}

	err = tx.Commit()
	if err != nil {
		// http.Error(w, "Error Committing Transaction", http.StatusInternalServerError)
		return nil, err
	}

	if len(deletedIds) < 1 {
		// http.Error(w, "IDs do not exist", http.StatusBadRequest)
		return nil, err
	}
	return deletedIds, nil
}
