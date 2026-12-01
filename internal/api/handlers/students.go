package handlers

import (
	"encoding/json"
	"io"
	"log"
	"net/http"
	"restapi/internal/models"
	"restapi/internal/repository/sqlconnect"
	"strconv"
)

func GetStudentsHandler(w http.ResponseWriter, r *http.Request) {

	var students []models.Student
	students, err := sqlconnect.GetStudentsDBHandler(students, r)
	if err != nil {
		http.Error(w, "Unable to get students", http.StatusInternalServerError)
		return
	}

	response := struct {
		Status string           `json:"status"`
		Count  int              `json:"count"`
		Data   []models.Student `json:"data"`
	}{
		Status: "success",
		Count:  len(students),
		Data:   students,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

func GetStudentByIdHandler(w http.ResponseWriter, r *http.Request) {

	idStr := r.PathValue("id")

	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "Invalid student ID", http.StatusBadRequest)
		return
	}

	student, err := sqlconnect.GetStudentByIdDBHandler(id)
	if err != nil {
		http.Error(w, "Unable to get student", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(student)

}

func PostStudentHandler(w http.ResponseWriter, r *http.Request) {

	var newstudents []models.Student
	var rawstudents []map[string]interface{}

	Body, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, "Error Reading request body", http.StatusInternalServerError)
		return
	}
	defer r.Body.Close()

	err = json.Unmarshal(Body, &rawstudents)
	if err != nil {
		http.Error(w, "Invalid Request Body", http.StatusBadRequest)
		return
	}

	fields := GetFieldNames(models.Student{})

	allowedFields := make(map[string]struct{})
	for _, field := range fields {
		allowedFields[field] = struct{}{}
	}

	for _, student := range rawstudents {
		for key := range student {
			_, ok := allowedFields[key]
			if !ok {
				http.Error(w, "Unacceptable field found in request.Only use allowed fields", http.StatusBadRequest)
				return
			}
		}
	}

	err = json.Unmarshal(Body, &newstudents)
	if err != nil {
		http.Error(w, "Invalid Request Body", http.StatusBadRequest)
		return
	}

	for _, student := range newstudents {
		err = CheckBlankFields(student)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
	}

	addedstudents, err := sqlconnect.PostStudentDBHandler(newstudents)
	if err != nil {
		http.Error(w, "Unable to add students", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	response := struct {
		Status string           `json:"status"`
		Count  int              `json:"count"`
		Data   []models.Student `json:"data"`
	}{
		Status: "success",
		Count:  len(addedstudents),
		Data:   addedstudents,
	}

	json.NewEncoder(w).Encode(response)
}

// Put /Students/{id}
func PutStudentByIdHandler(w http.ResponseWriter, r *http.Request) {
	idstr := r.PathValue("id")
	id, err := strconv.Atoi(idstr)
	if err != nil {
		log.Println(err)
		http.Error(w, "Invalid student ID", http.StatusBadRequest)
		return
	}

	var updatestudent models.Student
	err = json.NewDecoder(r.Body).Decode(&updatestudent)
	if err != nil {
		http.Error(w, "Invalid Request Payload", http.StatusBadRequest)
		log.Println(err)
		return
	}

	updatedstudentFromDB, err := sqlconnect.PutStudentDBHandler(id, updatestudent)
	if err != nil {
		http.Error(w, "Unable to update student", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(updatedstudentFromDB)
}

// Patch /Students
func UpdateStudentsHandler(w http.ResponseWriter, r *http.Request) {

	var updates []map[string]interface{}
	err := json.NewDecoder(r.Body).Decode(&updates)
	if err != nil {
		http.Error(w, "Invalid Request Payload", http.StatusBadRequest)
		return
	}

	err = sqlconnect.UpdateStudentsDBHandler(updates)
	if err != nil {
		http.Error(w, "Unable to update students", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)

}

// Patch /Students/{id}
func UpdateStudentByIdHandler(w http.ResponseWriter, r *http.Request) {
	idstr := r.PathValue("id")
	id, err := strconv.Atoi(idstr)
	if err != nil {
		log.Println(err)
		http.Error(w, "Invalid student Id", http.StatusBadRequest)
		return
	}
	var updates map[string]interface{}
	err = json.NewDecoder(r.Body).Decode(&updates)
	if err != nil {
		http.Error(w, "Invalid Request Payload", http.StatusBadRequest)
		log.Println(err)
		return
	}

	updatedstudent, err := sqlconnect.UpdateStudentByIdDBHandler(id, updates)
	if err != nil {
		http.Error(w, "Unable to update student", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(updatedstudent)

}

// DELETE /Students/{id}
func DeleteStudentByIdHandler(w http.ResponseWriter, r *http.Request) {
	idstr := r.PathValue("id")
	id, err := strconv.Atoi(idstr)
	if err != nil {
		log.Println(err)
		http.Error(w, "Invalid Request Payload", http.StatusBadRequest)
		return
	}

	err = sqlconnect.DeleteStudentByIdDBHandler(id)
	if err != nil {
		http.Error(w, "Unable to delete student", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	response := struct {
		Status string `json:"status"`
		ID     int    `json:"id"`
	}{
		Status: "student successfully deleted",
		ID:     id,
	}

	json.NewEncoder(w).Encode(response)

}

// DELETE /Students
func DeleteStudentsdHandler(w http.ResponseWriter, r *http.Request) {

	var ids []int
	err := json.NewDecoder(r.Body).Decode(&ids)
	if err != nil {
		http.Error(w, "Invalid Request Payload", http.StatusBadRequest)
		return
	}

	deletedIds, err := sqlconnect.DeleteStudentsdDBHandler(ids)
	if err != nil {
		http.Error(w, "Unable to delete students", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	response := struct {
		Status     string `json:"status"`
		DeletedIDs []int  `json:"deleted_ids"`
	}{
		Status:     "students Successfully Deleted",
		DeletedIDs: deletedIds,
	}

	json.NewEncoder(w).Encode(response)
}
