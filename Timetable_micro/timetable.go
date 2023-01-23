package main

// https://codepen.io/Yuvaraj/pen/JVbmaG

// micro service for viewing timetable

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"net/http"

	_ "github.com/go-sql-driver/mysql"
	"github.com/gorilla/mux"
)

// ====================================[Structs]====================================

type Student struct {
	// tbc w/ keane
	StudentID string `json:"Student ID"`
	FirstName string `json:"First Name"`
	LastName  string `json:"Last Name"`
	Email     string `json:"Email"`
	aPassword string
}

// type timetable struct {
// 	StudentID   string `json:"Student ID"`
// 	StudentName string `json:"Student Name"`
// 	CourseType  string `json:"Course Type"` // Academic, Minor Programme, CCA, Student-created
// }

type Timeslot struct {
	ModuleCode             string `json:"Module Code"`
	SlotDay                string `json:"Slot Day"`
	ClassNumber            string `json:"Class Number"`
	ModuleName             string `json:"Module Name"`
	ClassTeacherName       string `json:"Class Teacher Name"`
	ClassTeacherSalutation string `json:"Salutation"`
	ClassStartTime         string `json:"Start Time"`
	ClassEndTime           string `json:"End Time"`
	CreatedByAccountID     string `json:"Created By Account ID"`
	ModuleType             string `json:"Course Type"` // Academic, Minor Programme, CCA, Student-created
}

type Modules struct {
	AccountID   string `json:"First Name"`
	ModuleCode  string `json:"Module Code"`
	ModuleName  string `json:"Module Name"`
	ClassNumber string `json:"Class Number"`
}

var timeslotList map[string]Timeslot = map[string]Timeslot{} // CourseType, then day
var modulesTakenList map[string]Modules = map[string]Modules{}

// var timeslotAcademic = map[string]map[string]timeslot{}
// var timeslotMinorProg = map[string]map[string]timeslot{}
// var timeslotCCA = map[string]map[string]timeslot{}
var accountID = "S10202630"

func main() {

	// https://www.youtube.com/watch?v=UeUDGEa0AX4
	// https://www.youtube.com/watch?v=Uo9MSE2Gbzs

	// mux := http.NewServerMux()
	// tmpl = template.Must(template.ParseFiles("timetable.html"))
	// mux.HandleFunc("/timetable", timetable)

	router := mux.NewRouter()
	// router.HandleFunc("/api/v1/timetable", timetableFilter)
	router.HandleFunc("/api/v1/timetable/{userID}", timetableFunc).Methods("GET", "DELETE", "PUT", "POST")
	fmt.Println("Listening at port 1000")
	log.Fatal(http.ListenAndServe(":1000", router))

}

func timetableFunc(w http.ResponseWriter, r *http.Request) {

	w.Header().Set("Content-type", "application/json")

	db, err := sql.Open("mysql", "user:password@tcp(127.0.0.1:3306)/timetable_db")
	if err != nil {
		panic(err.Error())
	}

	defer db.Close()
	params := mux.Vars(r)
	userID := params["userID"]

	GetTimeSlotDB(db)
	ts, err := json.Marshal(timeslotList)
	if err != nil {
		fmt.Println(err)
		return
	}

	GetModules(db)
	m, err2 := json.Marshal(modulesTakenList)
	if err2 != nil {
		fmt.Println(err)
		return
	}

	fmt.Println(string(ts) + string(m))

	if details, exists := modulesTakenList[userID]; exists {
		if r.Method == "GET" { // GET METHOD
			data, _ := json.Marshal(details)
			if err != nil {
				log.Fatal(err)
			}
			fmt.Fprintf(w, "%s\n", data)
		}

	}

}

func GetTimeSlotDB(db *sql.DB) {
	results, err := db.Query("SELECT * FROM Timeslot")
	if err != nil {
		panic(err.Error())
	}
	for results.Next() {
		var rowID string
		var ts Timeslot
		err = results.Scan(&rowID, &ts.ModuleCode, &ts.SlotDay, &ts.ClassNumber, &ts.ModuleName, &ts.ClassTeacherName, &ts.ClassTeacherSalutation, &ts.ClassStartTime, &ts.ClassEndTime, &ts.CreatedByAccountID, &ts.ModuleType)
		if err != nil {
			panic(err.Error())
		}
		fmt.Println(rowID, ts.ModuleCode, ts.SlotDay, ts.ClassNumber, &ts.ModuleName, ts.ClassTeacherName, ts.ClassTeacherSalutation, ts.ClassStartTime, ts.ClassEndTime, ts.CreatedByAccountID, ts.ModuleType)
		timeslotList[rowID] = ts
	}
}

func GetModules(db *sql.DB) {
	results, err := db.Query("SELECT * FROM ModulesTaken")
	if err != nil {
		panic(err.Error())
	}
	for results.Next() {
		var rowID string
		var m Modules
		err = results.Scan(&rowID, &m.AccountID, &m.ModuleCode, &m.ModuleName, &m.ClassNumber)
		if err != nil {
			panic(err.Error())
		}
		fmt.Println(rowID, m.AccountID, m.ModuleCode, m.ModuleName, m.ClassNumber)
		modulesTakenList[rowID] = m
	}
}
