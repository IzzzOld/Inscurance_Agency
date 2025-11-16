package main

import (
    "github.com/gorilla/mux"
    "log"
    "net/http"
)

func CreateClient(w http.ResponseWriter, r *http.Request) {
    w.Write([]byte("Создание нового клиента"))
}

func GetClient(w http.ResponseWriter, r *http.Request) {
    vars := mux.Vars(r)
    w.Write([]byte("Получение информации о клиенте " + vars["id"]))
}

func UpdateClient(w http.ResponseWriter, r *http.Request) {
    vars := mux.Vars(r)
    w.Write([]byte("Обновление данных клиента " + vars["id"]))
}

func DeleteClient(w http.ResponseWriter, r *http.Request) {
    vars := mux.Vars(r)
    w.Write([]byte("Удаление клиента " + vars["id"]))
}

func GetAllClients(w http.ResponseWriter, r *http.Request) {
    w.Write([]byte("Получение списка всех клиентов"))
}

func CreateAgent(w http.ResponseWriter, r *http.Request) {
    w.Write([]byte("Создание нового агента"))
}

func GetAgent(w http.ResponseWriter, r *http.Request) {
    vars := mux.Vars(r)
    w.Write([]byte("Получение информации об агенте " + vars["id"]))
}

func DeleteAgent(w http.ResponseWriter, r *http.Request) {
    vars := mux.Vars(r)
    w.Write([]byte("Удаление агента " + vars["id"]))
}

func GetAllAgents(w http.ResponseWriter, r *http.Request) {
    w.Write([]byte("Получение списка всех агентов"))
}

func CreateInscurancePolicy(w http.ResponseWriter, r *http.Request) {
    w.Write([]byte("Оформление нового страхового полиса"))
}

func GetInscurancePolicy(w http.ResponseWriter, r *http.Request) {
    vars := mux.Vars(r)
    w.Write([]byte("Получение информации о страховом полисе " + vars["id"]))
}

func UpdateInscurancePolicy(w http.ResponseWriter, r *http.Request) {
    vars := mux.Vars(r)
    w.Write([]byte("Обновление данных страхового полиса " + vars["id"]))
}

func DeleteInscurancePolicy(w http.ResponseWriter, r *http.Request) {
    vars := mux.Vars(r)
    w.Write([]byte("Удаление страхового полиса " + vars["id"]))
}

func GetAllInscurancePolicies(w http.ResponseWriter, r *http.Request) {
    w.Write([]byte("Получение списка всех страховых полисов"))
}

func CreateInscuranceEvent(w http.ResponseWriter, r *http.Request) {
    w.Write([]byte("Регистрация нового страхового случая"))
}

func GetInscuranceEvent(w http.ResponseWriter, r *http.Request) {
    vars := mux.Vars(r)
    w.Write([]byte("Получение информации о страховом случае " + vars["id"]))
}

func GetAllInscuranceEvents(w http.ResponseWriter, r *http.Request) {
    w.Write([]byte("Получение списка всех страховых случаев"))
}

func main() {
    r := mux.NewRouter()

    r.HandleFunc("/clients", GetAllClients).Methods(http.MethodGet)
    r.HandleFunc("/clients", CreateClient).Methods(http.MethodPost)
    r.HandleFunc("/clients/{id}", GetClient).Methods(http.MethodGet)
    r.HandleFunc("/clients/{id}", UpdateClient).Methods(http.MethodPut)
    r.HandleFunc("/clients/{id}", DeleteClient).Methods(http.MethodDelete)

    r.HandleFunc("/agents", GetAllAgents).Methods(http.MethodGet)
    r.HandleFunc("/agents", CreateAgent).Methods(http.MethodPost)
    r.HandleFunc("/agents/{id}", GetAgent).Methods(http.MethodGet)
    r.HandleFunc("/agents/{id}", DeleteAgent).Methods(http.MethodDelete)

    r.HandleFunc("/inscurance-policies", GetAllInscurancePolicies).Methods(http.MethodGet)
    r.HandleFunc("/inscurance-policies", CreateInscurancePolicy).Methods(http.MethodPost)
    r.HandleFunc("/inscurance-policies/{id}", GetInscurancePolicy).Methods(http.MethodGet)
    r.HandleFunc("/inscurance-policies/{id}", UpdateInscurancePolicy).Methods(http.MethodPut)
    r.HandleFunc("/inscurance-policies/{id}", DeleteInscurancePolicy).Methods(http.MethodDelete)

    r.HandleFunc("/inscurance-event", GetAllInscuranceEvents).Methods(http.MethodGet)
    r.HandleFunc("/inscurance-event", CreateInscuranceEvent).Methods(http.MethodPost)
    r.HandleFunc("/inscurance-events/{id}", GetInscuranceEvent).Methods(http.MethodGet)

    log.Fatal(http.ListenAndServe(":8000", r))
}