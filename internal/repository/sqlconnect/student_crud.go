package sqlconnect

import (
	"database/sql"
	"fmt"
	"log"
	"net/http"
	"reflect"
	"restapi/internal/models"
	"restapi/pkg/utils"
	"strconv"
)

func GetStudentsDBHandler(students []models.Student, r *http.Request) ([]models.Student, error) {
	db, err := ConnectDb()
	if err != nil {
		return nil, utils.ErrorHandler(err, "Error connecting the database")
	}
	defer db.Close()

	query := "SELECT id,first_name,last_name,email,class FROM students WHERE 1=1"
	var args []interface{}

	query, args = utils.AddFilters(r, query, args)

	query = utils.AddSorting(r, query)

	rows, err := db.Query(query, args...)
	if err != nil {
		fmt.Println(err)
		return nil, utils.ErrorHandler(err, "Database Query Error")
	}
	defer rows.Close()

	for rows.Next() {
		var student models.Student
		err := rows.Scan(&student.ID, &student.FirstName, &student.LastName, &student.Email, &student.Class)
		if err != nil {
			return nil, utils.ErrorHandler(err, "Error scanning database results")
		}
		students = append(students, student)
	}
	if err := rows.Err(); err != nil {
		return nil, utils.ErrorHandler(err, "Error reading database rows")
	}
	return students, nil
}

func GetStudentByIdDBHandler(id int) (models.Student, error) {
	db, err := ConnectDb()
	if err != nil {
		return models.Student{}, utils.ErrorHandler(err, "Error connecting the database")
	}
	defer db.Close()

	var student models.Student
	err = db.QueryRow("SELECT id, first_name,last_name,email,class FROM students WHERE id=$1", id).Scan(&student.ID, &student.FirstName, &student.LastName, &student.Email, &student.Class)
	if err == sql.ErrNoRows {
		return models.Student{}, utils.ErrorHandler(err, "student Not found")
	} else if err != nil {
		fmt.Println(err)
		return models.Student{}, utils.ErrorHandler(err, "Database query error")
	}
	return student, nil
}

func PostStudentDBHandler(newstudents []models.Student) ([]models.Student, error) {
	db, err := ConnectDb()
	if err != nil {
		return nil, utils.ErrorHandler(err, "Error connecting the database")
	}
	defer db.Close()

	addedstudents := make([]models.Student, len(newstudents))

	for i, newstudent := range newstudents {
		var lastID int

		query := utils.GenerateInsertQuery("students", newstudent)
		values := utils.GetStructValues(newstudent)
		fmt.Println("Generated Query:", query)
		fmt.Println("Values:", values)
		err := db.QueryRow(query, values...).Scan(&lastID)

		if err != nil {
			return nil, utils.ErrorHandler(err, "Error inserting into database")
		}

		newstudent.ID = lastID
		addedstudents[i] = newstudent
	}
	return addedstudents, nil
}

func PutStudentDBHandler(id int, updatestudent models.Student) (models.Student, error) {
	db, err := ConnectDb()
	if err != nil {
		log.Println(err)
		return models.Student{}, utils.ErrorHandler(err, "Unable to connect to database")
	}
	defer db.Close()

	var existingstudent models.Student
	err = db.QueryRow("SELECT id , first_name,last_name,email,class FROM students WHERE id=$1", id).Scan(&existingstudent.ID, &existingstudent.FirstName, &existingstudent.LastName, &existingstudent.Email, &existingstudent.Class)

	if err != nil {
		if err == sql.ErrNoRows {
			return models.Student{}, utils.ErrorHandler(err, "student not found")
		}
		log.Println(err)
		return models.Student{}, utils.ErrorHandler(err, "Unable to retrieve data")
	}

	updatestudent.ID = existingstudent.ID
	_, err = db.Exec("UPDATE students SET first_name=$1, last_name=$2,email=$3,class=$4 WHERE id=$5", updatestudent.FirstName, updatestudent.LastName, updatestudent.Email, updatestudent.Class, updatestudent.ID)
	if err == sql.ErrNoRows {
		return models.Student{}, utils.ErrorHandler(err, "Error updating student")
	}
	return updatestudent, nil
}

func UpdateStudentsDBHandler(updates []map[string]interface{}) error {
	db, err := ConnectDb()
	if err != nil {
		log.Println(err)
		return utils.ErrorHandler(err, "Unable to connect to database")
	}
	defer db.Close()

	tx, err := db.Begin()

	if err != nil {
		return utils.ErrorHandler(err, "Errort starting transaction")
	}

	for _, update := range updates {
		idStr, ok := update["id"].(string)
		if !ok {
			tx.Rollback()
			return utils.ErrorHandler(err, "Invalid student ID in update")
		}

		id, err := strconv.Atoi(idStr)
		if err != nil {
			tx.Rollback()
			return utils.ErrorHandler(err, "Error converting ID to int")
		}

		var studentFromDb models.Student
		err = tx.QueryRow("SELECT id, first_name,last_name,email,class FROM students WHERE id=$1", id).Scan(&studentFromDb.ID, &studentFromDb.FirstName, &studentFromDb.LastName, &studentFromDb.Email, &studentFromDb.Class)
		if err != nil {
			if err == sql.ErrNoRows {
				tx.Rollback()
				return utils.ErrorHandler(err, "student not found")
			}
			tx.Rollback()
			return utils.ErrorHandler(err, "Error retrieving student")
		}

		studentVal := reflect.ValueOf(&studentFromDb).Elem()
		studentType := studentVal.Type()

		for k, v := range update {
			if k == "id" {
				continue //skip updating id field
			}
			for i := 0; i < studentVal.NumField(); i++ {
				field := studentType.Field(i)
				if field.Tag.Get("json") == k+",omitempty" {
					fieldVal := studentVal.Field(i)
					if fieldVal.CanSet() {
						val := reflect.ValueOf(v)
						if val.Type().ConvertibleTo(fieldVal.Type()) {
							fieldVal.Set(val.Convert(fieldVal.Type()))
						} else {
							tx.Rollback()
							return utils.ErrorHandler(fmt.Errorf("cannot convert %v to %v", val.Type(), fieldVal.Type()), "Invalid field value")
						}
					}
					break
				}
			}
		}
		_, err = tx.Exec("UPDATE students SET first_name=$1,last_name=$2,email=$3,class=$4 WHERE id=$5", studentFromDb.FirstName, studentFromDb.LastName, studentFromDb.Email, studentFromDb.Class, studentFromDb.ID)
		if err != nil {
			tx.Rollback()
			return utils.ErrorHandler(err, "Error updating student")
		}
	}

	err = tx.Commit()
	if err != nil {
		return utils.ErrorHandler(err, "Error Committing transaction")
	}
	return nil
}

func UpdateStudentByIdDBHandler(id int, updates map[string]interface{}) (models.Student, error) {
	db, err := ConnectDb()
	if err != nil {
		log.Println(err)
		return models.Student{}, utils.ErrorHandler(err, "Unable to connect to database")
	}
	defer db.Close()

	var existingstudent models.Student
	err = db.QueryRow("SELECT id, first_name,last_name,email,class FROM students WHERE id=$1", id).Scan(&existingstudent.ID, &existingstudent.FirstName, &existingstudent.LastName, &existingstudent.Email, &existingstudent.Class)

	if err != nil {
		if err == sql.ErrNoRows {
			return models.Student{}, utils.ErrorHandler(err, "student not found")
		}
		log.Println(err)
		return models.Student{}, utils.ErrorHandler(err, "Unable to retrieve data")
	}

	studentVal := reflect.ValueOf(&existingstudent).Elem()
	studentType := studentVal.Type()

	for k, v := range updates {
		for i := 0; i < studentVal.NumField(); i++ {
			field := studentType.Field(i)
			if field.Tag.Get("json") == k+",omitempty" {
				if studentVal.Field(i).CanSet() {
					studentVal.Field(i).Set(reflect.ValueOf(v).Convert(studentVal.Field(i).Type()))
				}
			}
		}
	}

	_, err = db.Exec("UPDATE students SET first_name=$1, last_name=$2,email=$3,class=$4 WHERE id=$5", existingstudent.FirstName, existingstudent.LastName, existingstudent.Email, existingstudent.Class, existingstudent.ID)
	if err == sql.ErrNoRows {
		return models.Student{}, utils.ErrorHandler(err, "Error updating student")
	}
	return existingstudent, nil
}

func DeleteStudentByIdDBHandler(id int) error {
	db, err := ConnectDb()
	if err != nil {
		log.Println(err)
		return utils.ErrorHandler(err, "Unable to connect to database")
	}
	defer db.Close()

	result, err := db.Exec("DELETE FROM students WHERE id=$1", id)
	if err != nil {
		return utils.ErrorHandler(err, "Error Deleting student")
	}
	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return utils.ErrorHandler(err, "Error retrieving delete result")
	}

	if rowsAffected == 0 {
		return utils.ErrorHandler(fmt.Errorf("student with ID %d not found", id), "student not found")
	}
	return nil
}

func DeleteStudentsdDBHandler(ids []int) ([]int, error) {
	db, err := ConnectDb()
	if err != nil {
		log.Println(err)
		return nil, utils.ErrorHandler(err, "Unable to connect to database")
	}
	defer db.Close()

	tx, err := db.Begin()
	if err != nil {
		return nil, utils.ErrorHandler(err, "Error starting Transaction")
	}

	stmt, err := tx.Prepare("DELETE FROM students WHERE id=$1")
	if err != nil {
		tx.Rollback()
		return nil, utils.ErrorHandler(err, "Error preparing delete query")
	}
	defer stmt.Close()

	deletedIds := []int{}
	for _, id := range ids {
		result, err := stmt.Exec(id)
		if err != nil {
			tx.Rollback()
			return nil, utils.ErrorHandler(err, "Error deleting student")
		}

		rowsAffected, err := result.RowsAffected()
		if err != nil {
			tx.Rollback()
			return nil, utils.ErrorHandler(err, "Error retrieving delete result")
		}

		if rowsAffected > 0 {
			deletedIds = append(deletedIds, id)
		}

		if rowsAffected < 1 {
			tx.Rollback()
			return nil, utils.ErrorHandler(err, fmt.Sprintf("ID %d does not exist", id))
		}
	}

	err = tx.Commit()
	if err != nil {
		return nil, utils.ErrorHandler(err, "Error Committing Transaction")
	}

	if len(deletedIds) < 1 {
		return nil, utils.ErrorHandler(err, "IDs do not exist")
	}
	return deletedIds, nil
}
