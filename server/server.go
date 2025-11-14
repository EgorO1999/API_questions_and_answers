package server

import (
	"API_QA/db"
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/gorilla/mux"
	"gorm.io/gorm"
)

var dataBase *gorm.DB

func Init(dbInstance *gorm.DB) {
	dataBase = dbInstance
}

func Run() {
	http.ListenAndServe(":8080", nil)
}

func InitRoutes() {
	router := mux.NewRouter()

	router.HandleFunc("/questions", GetQuestions).Methods("GET")
	router.HandleFunc("/questions", CreateQuestion).Methods("POST")
	router.HandleFunc("/questions/{id}", GetQuestionByID).Methods("GET")
	router.HandleFunc("/questions/{id}", DeleteQuestion).Methods("DELETE")

	router.HandleFunc("/questions/{id}/answers", CreateAnswer).Methods("POST")
	router.HandleFunc("/answers/{id}", GetAnswerByID).Methods("GET")
	router.HandleFunc("/answers/{id}", DeleteAnswer).Methods("DELETE")

	http.Handle("/", router)
}

func GetQuestions(w http.ResponseWriter, r *http.Request) {
	var questions []db.Question
	dataBase.Preload("Answers").Find(&questions)
	json.NewEncoder(w).Encode(questions)
}

func CreateQuestion(w http.ResponseWriter, r *http.Request) {
	var question db.Question
	json.NewDecoder(r.Body).Decode(&question)
	dataBase.Create(&question)
	json.NewEncoder(w).Encode(question)
}

func GetQuestionByID(w http.ResponseWriter, r *http.Request) {
	id := mux.Vars(r)["id"]
	var question db.Question
	err := dataBase.Preload("Answers").First(&question, id).Error
	if err != nil {
		http.NotFound(w, r)
		return
	}
	json.NewEncoder(w).Encode(question)
}

func DeleteQuestion(w http.ResponseWriter, r *http.Request) {
	id := mux.Vars(r)["id"]
	res := dataBase.Delete(&db.Question{}, id)
	if res.RowsAffected == 0 {
		http.Error(w, "Вопрос не существует", http.StatusNotFound)
		return
	}
	w.WriteHeader(http.StatusNoContent)

}

func CreateAnswer(w http.ResponseWriter, r *http.Request) {
	id := mux.Vars(r)["id"]
	var question db.Question
	err := dataBase.First(&question, id).Error
	if err != nil {
		http.Error(w, "Вопрос не найден", http.StatusNotFound)
		return
	}

	var answer db.Answer
	json.NewDecoder(r.Body).Decode(&answer)
	answer.QuestionID, err = strconv.ParseUint(id, 10, 64)
	if err != nil {
		http.Error(w, "Неправильный ID", http.StatusBadRequest)
		return
	}

	dataBase.Create(&answer)
	json.NewEncoder(w).Encode(answer)
}

func GetAnswerByID(w http.ResponseWriter, r *http.Request) {
	id := mux.Vars(r)["id"]
	var answer db.Answer
	err := dataBase.First(&answer, id).Error
	if err != nil {
		http.Error(w, "Ответ не найден", http.StatusNotFound)
		return
	}
	json.NewEncoder(w).Encode(answer)

}

func DeleteAnswer(w http.ResponseWriter, r *http.Request) {
	id := mux.Vars(r)["id"]
	res := dataBase.Delete(&db.Answer{}, id)
	if res.RowsAffected == 0 {
		http.Error(w, "Вопрос не существует", http.StatusNotFound)
		return
	}
	w.WriteHeader(http.StatusNoContent)

}
