package main

// https://codepen.io/Yuvaraj/pen/JVbmaG

// micro service for viewing timetable

// GET - Retrieve all rows
// ========[POST - Creating a new timeslot for students]========
// 1) Check if user is a student
// x2) Assign a new ID number not used
// 3) Ask for SlotDay, StartTime, EndTime, What the task is about (under module name)
// 4) Obtain createdbyaccountId from the GETDB
// 5) Auto Set module_code to SM, class Number to SM, TcherName to null, tchersal to null
// x6) Post it to the Timeslot Database
//
// ========[PUT - Updating Timeslot]================
// - Check if account is student or admin
// - FOR STUDENTS
// 1) Get the necassary row needed to be updated
// 2) Obtain new SlotDay, StartTime, EndTime and Module Name
// 3) If createdByAccountID is "admin", send error message saying that user has no permissions (send as error code in API message)
// 4) Ensure module_code remains as SM, class number is set to SM, tchername to null, tchersal to null
// 5) Update record in Timeslot Table
// - For Admin
// 1) Get necessary row needed to be updated
// 2) Obtain new SlotDay, StartTime, EndTime, module_code, moduleName, class Number, tchername, tchersal
// 3) Update record in Timeslot Table
//
//
// ========[Delete - Deleting Timeslot]================
// - Check if account is student or admin
// - FOR STUDENTS
// x1) Get the necassary row needed to be deleted
// x2) If createdByAccountID is "admin", send error message saying that user has no permissions (send as error code in API message)
// x3) Delete record in Timeslot Table
// - For Admin
// x1) Get necessary row needed to be deleted
// x2) Give warning message
// x3) Delete record from Timeslot Table
//
//

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"io/ioutil"
	"log"
	"net/http"
	"strconv"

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
var newTSID = 0

func main() {

	// https://www.youtube.com/watch?v=UeUDGEa0AX4
	// https://www.youtube.com/watch?v=Uo9MSE2Gbzs

	// mux := http.NewServerMux()
	// tmpl = template.Must(template.ParseFiles("timetable.html"))
	// mux.HandleFunc("/timetable", timetable)

	router := mux.NewRouter()
	// router.HandleFunc("/api/v1/timetable", timetableFilter)
	router.HandleFunc("/api/v1/timetable", timetableFilter)
	router.HandleFunc("/api/v1/timetable/timeslot/{userID}", timetableFunc).Methods("GET")
	router.HandleFunc("/api/v1/timetable/{userID}/{timeslotID}", timetableEdit).Methods("PUT", "POST", "DELETE")

	router.HandleFunc("/api/v1/electives", electivesFilter)
	router.HandleFunc("/api/v1/electives/{userID}", electivesFunc).Methods("GET")
	fmt.Println("Listening at port 1000")
	log.Fatal(http.ListenAndServe(":1000", router))
}

func timetableFilter(w http.ResponseWriter, r *http.Request) {

	w.Header().Set("Content-type", "application/json")

	db, err := sql.Open("mysql", "user:password@tcp(127.0.0.1:3306)/timetable_db")
	// handle error
	if err != nil {
		panic(err.Error())
	}
	defer db.Close()

	GetTimeSlotDB(db)
	ts, err := json.Marshal(timeslotList)
	if err != nil {
		fmt.Println(err)
		return
	}

	fmt.Fprintf(w, "%s\n", ts)

}

func electivesFilter(w http.ResponseWriter, r *http.Request) {

	w.Header().Set("Content-type", "application/json")

	db, err := sql.Open("mysql", "user:password@tcp(127.0.0.1:3306)/timetable_db")
	// handle error
	if err != nil {
		panic(err.Error())
	}
	defer db.Close()

	GetTimeSlotDB(db)
	ts, err := json.Marshal(timeslotList)
	if err != nil {
		fmt.Println(err)
		return
	}

	fmt.Fprintf(w, "%s\n", ts)

}

func electivesFunc(w http.ResponseWriter, r *http.Request) {

	w.Header().Set("Content-type", "application/json")

	db, err := sql.Open("mysql", "user:password@tcp(127.0.0.1:3306)/timetable_db")
	if err != nil {
		panic(err.Error())
	}

	defer db.Close()
	params := mux.Vars(r)
	accountID := params["userID"]

	// Timeslots
	GetTimeSlotDB(db)
	ts, err := json.Marshal(timeslotList)
	if len(ts) > 0 && err != nil {
		fmt.Println(err)
		return
	}

	// Modules
	GetModules(db)
	m, err2 := json.Marshal(modulesTakenList)
	if len(m) > 0 && err2 != nil {
		fmt.Println(err)
		return
	}

	if elecDetails, exists := modulesTakenList[accountID]; exists {
		if r.Method == "GET" { // GET METHOD

			if elecDetails.AccountID == accountID { // check if the accountID and timeslotID of the row match the user's input
				data, _ := json.Marshal(elecDetails)
				if err != nil {
					log.Fatal(err)
				}
				fmt.Fprintf(w, "%s\n", data)
			}
		}
	}

}

func timetableFunc(w http.ResponseWriter, r *http.Request) {

	w.Header().Set("Content-type", "application/json")

	db, err := sql.Open("mysql", "user:password@tcp(127.0.0.1:3306)/timetable_db")
	if err != nil {
		panic(err.Error())
	}

	defer db.Close()
	params := mux.Vars(r)
	accountID := params["userID"]

	// Timeslots
	GetTimeSlotDB(db)
	ts, err := json.Marshal(timeslotList)
	if err != nil {
		fmt.Println(err)
		return
	}

	// Modules
	GetModules(db)
	m, err2 := json.Marshal(modulesTakenList)
	if err2 != nil {
		fmt.Println(err)
		return
	}

	fmt.Println(string(ts) + string(m))

	if tsDetails, exists := timeslotList[accountID]; exists {
		if r.Method == "GET" { // GET METHOD

			if tsDetails.CreatedByAccountID == accountID { // check if the accountID and timeslotID of the row match the user's input
				data, _ := json.Marshal(tsDetails)
				if err != nil {
					log.Fatal(err)
				}
				fmt.Fprintf(w, "%s\n", data)
			}
		}
	}

}

func timetableEdit(w http.ResponseWriter, r *http.Request) {

	w.Header().Set("Content-type", "application/json")

	db, err := sql.Open("mysql", "user:password@tcp(127.0.0.1:3306)/timetable_db")
	if err != nil {
		panic(err.Error())
	}

	defer db.Close()
	params := mux.Vars(r)
	accountID := params["userID"]
	timeslotID := params["timeslotID"]

	// Timeslots
	GetTimeSlotDB(db)
	ts, err := json.Marshal(timeslotList)
	if err != nil {
		fmt.Println(err)
		return
	}

	// Modules
	GetModules(db)
	m, err2 := json.Marshal(modulesTakenList)
	if err2 != nil {
		fmt.Println(err)
		return
	}

	fmt.Println(string(ts) + string(m))

	if _, exists := timeslotList[accountID]; exists {
		if r.Method == "DELETE" {

			if accountID == "admin" {
				_, err := db.Exec("DELETE FROM Timeslot WHERE accountID=? AND ID=?", accountID, timeslotID)
				if err != nil {
					panic(err.Error())
				}
			} else if accountID != "admin" {
				var selectedts = timeslotList[accountID]
				if selectedts.CreatedByAccountID == "admin" {
					fmt.Printf("Permission not granted")
				} else {
					_, err := db.Exec("DELETE FROM Timeslot WHERE accountID=? and ID=?", accountID, timeslotID)
					if err != nil {
						panic(err.Error())
					}
				}
			}

		} else if r.Method == "POST" {

			w.WriteHeader(http.StatusConflict)

		} else if r.Method == "PUT" {
			updatedTS := Timeslot{}
			reqBody, _ := ioutil.ReadAll(r.Body)
			json.Unmarshal(reqBody, &updatedTS)

			if accountID == "admin" {
				_, err := db.Exec("UPDATE Timeslot SET module_code=?, slotDay=?, classNumber=?, module_Name=?, classTeacherName=?, classTeacherSalutation=?, classStartTime=?, classEndTime=?, createdbyAccountId=?, moduleType=? WHERE ID=?", updatedTS.ModuleCode, updatedTS.SlotDay, updatedTS.ClassNumber, updatedTS.ModuleName,
					updatedTS.ClassTeacherName, updatedTS.ClassTeacherSalutation, updatedTS.ClassStartTime, updatedTS.ClassEndTime, updatedTS.CreatedByAccountID, updatedTS.ModuleType, timeslotID)
				if err != nil {
					panic(err.Error())
				}
				w.WriteHeader(http.StatusAccepted)

			} else if accountID != "admin" {
				var selectedts = timeslotList[accountID]
				if selectedts.CreatedByAccountID == "admin" {
					fmt.Printf("Permission not granted")
				} else {
					_, err := db.Exec("DELETE FROM Timeslot WHERE accountID=?", accountID)
					if err != nil {
						panic(err.Error())
					}
				}
			}

		}
	} else {

		if r.Method == "POST" {

			newTS := Timeslot{}
			reqBody, _ := ioutil.ReadAll(r.Body)
			json.Unmarshal(reqBody, &newTS)

			generateNewTimeslotID()

			_, err := db.Exec("INSERT INTO Timeslot (ID, module_code, slotDay, classNumber, classTeacherName, classTeacherSalutation, classStartTime, classEndTime, createdbyAccountId, moduleType) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?);", newTSID, newTS.ModuleCode, newTS.SlotDay, newTS.ClassNumber, newTS.ModuleName,
				newTS.ClassTeacherName, newTS.ClassTeacherSalutation, newTS.ClassStartTime, newTS.ClassEndTime, newTS.CreatedByAccountID, newTS.ModuleType, newTSID)
			if err != nil {
				panic(err.Error())
			}
			timeslotList[timeslotID] = newTS
			w.WriteHeader(http.StatusAccepted)

		} else if r.Method == "PUT" {
			// error message
			w.WriteHeader(http.StatusNotFound)
			fmt.Fprintf(w, "Timeslot ID Does Not Exist!")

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

func generateNewTimeslotID() {

	idList := []int{}
	for a, _ := range timeslotList {
		aC, _ := strconv.Atoi(a)
		idList = append(idList, aC)
	}

	newTSID = idList[len(idList)-1] + 1
}
