package main

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"fmt"
	"io/ioutil"
	"log"
	"net/http"
	"os"
	"strconv"

	_ "github.com/go-sql-driver/mysql"
	"github.com/gorilla/mux"
	"github.com/joho/godotenv"
)

// ====================================[Structs]====================================

type Student struct {
	StudentID string `json:"Student ID"`
	FirstName string `json:"First Name"`
	LastName  string `json:"Last Name"`
	Email     string `json:"Email"`
	aPassword string
}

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

var newTSID = 0
var newEID = 0

var dbConnString string

func main() {

	envErr := godotenv.Load("timetable.env")
	if (envErr != nil) {
		log.Fatalln("Could not load .env file")
	}
	dbConnString = fmt.Sprintf(`%s:%s@tcp(%v:%v)/%s?parseTime=true`,os.Getenv("MYSQL_USER"),os.Getenv("MYSQL_PASSWORD"),os.Getenv("MYSQL_HOST"),os.Getenv("MYSQL_PORT"),os.Getenv("MYSQL_DATABASE"))

	router := mux.NewRouter()
	router.HandleFunc("/test", test).Methods("GET", "OPTIONS")
	router.HandleFunc("/api/v1/timetable/{timeslotID}", timetableEdit).Methods("PUT", "POST", "DELETE", "OPTIONS")
	router.HandleFunc("/api/v1/timetable", timetableFilter)
	router.HandleFunc("/api/v1/timetable/class/{classNum}", timetableClassNum).Methods("GET")
	router.HandleFunc("/api/v1/timetable/module/{moduleCode}", timetableModCode).Methods("GET")

	router.HandleFunc("/api/v1/electives", electivesFilter)
	router.HandleFunc("/api/v1/electives/student/{userID}", electivesuserID).Methods("GET")
	router.HandleFunc("/api/v1/electives/{ID}", electivesEdit).Methods("PUT", "POST", "DELETE", "OPTIONS")

	fmt.Println("Listening at port 1000")
	log.Fatal(http.ListenAndServe(":1000", router))
}

func test(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, "%v", bytes.NewBufferString("Hello testing!"))
}
func timetableFilter(w http.ResponseWriter, r *http.Request) {

	w.Header().Set("Content-type", "application/json")

	if db, err := sql.Open("mysql", dbConnString); err == nil {
		// handle error
		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
		}
		defer db.Close()

		// Get updated data from the database each time this function is called
		GetTimeSlotDB(db)
		ts, err := json.Marshal(timeslotList)
		if err != nil {
			fmt.Println(err)
			return
		}

		fmt.Fprintf(w, "%s\n", ts)
	}

}

func electivesFilter(w http.ResponseWriter, r *http.Request) {

	w.Header().Set("Content-type", "application/json")

	if db, err := sql.Open("mysql", dbConnString); err == nil {
		// handle error
		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
		}
		defer db.Close()

		GetModules(db)
		mods, err := json.Marshal(modulesTakenList)
		if err != nil {
			fmt.Println(err)
			return
		}

		fmt.Fprintf(w, "%s\n", mods)
	}

}

func electivesuserID(w http.ResponseWriter, r *http.Request) {

	w.Header().Set("Content-type", "application/json")

	params := mux.Vars(r)
	userID := params["userID"]

	if db, err := sql.Open("mysql", dbConnString); err == nil {
		// handle error
		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
		}
		defer db.Close()

		GetModules(db)
		mods, err2 := json.Marshal(timeslotList)
		if len(mods) > 0 && err2 != nil {
			fmt.Println(err)
			return
		}

		if r.Method == "GET" { // GET METHOD

			// Create a slice to store timeslot objects with the matching moduleCode
			var matchingElecDetails []Modules
			for _, modDetail := range modulesTakenList {
				if modDetail.AccountID == userID {
					matchingElecDetails = append(matchingElecDetails, modDetail)
				}
			}

			data, _ := json.Marshal(matchingElecDetails)
			if err != nil {
				log.Fatal(err)
			}
			fmt.Fprintf(w, "%s\n", data)
		}
	}

}

func timetableModCode(w http.ResponseWriter, r *http.Request) {

	w.Header().Set("Content-type", "application/json")

	params := mux.Vars(r)
	moduleCode := params["moduleCode"]

	if db, err := sql.Open("mysql", dbConnString); err == nil {
		// handle error
		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
		}
		defer db.Close()

		GetTimeSlotDB(db)
		ts, err2 := json.Marshal(timeslotList)
		if len(ts) > 0 && err2 != nil {
			fmt.Println(err)
			return
		}

		if r.Method == "GET" { // GET METHOD

			// Create a slice to store timeslot objects with the matching moduleCode
			var matchingTsDetails []Timeslot
			for _, tsDetail := range timeslotList {
				if tsDetail.ModuleCode == moduleCode {
					matchingTsDetails = append(matchingTsDetails, tsDetail)
				}
			}

			data, _ := json.Marshal(matchingTsDetails)
			if err != nil {
				log.Fatal(err)
			}
			fmt.Fprintf(w, "%s\n", data)
		}
	}

}

func timetableClassNum(w http.ResponseWriter, r *http.Request) {

	w.Header().Set("Content-type", "application/json")

	params := mux.Vars(r)
	classNum := params["classNum"]

	if db, err := sql.Open("mysql", dbConnString); err == nil {
		// handle error
		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
		}
		defer db.Close()

		GetTimeSlotDB(db)
		ts, err2 := json.Marshal(timeslotList)
		if len(ts) > 0 && err2 != nil {
			fmt.Println(err)
			return
		}

		if r.Method == "GET" { // GET METHOD

			// Create a slice to store timeslot objects with the matching moduleCode
			var matchingTsDetails []Timeslot
			for _, tsDetail := range timeslotList {
				if tsDetail.ClassNumber == classNum {
					matchingTsDetails = append(matchingTsDetails, tsDetail)
				}
			}

			data, _ := json.Marshal(matchingTsDetails)
			if err != nil {
				log.Fatal(err)
			}
			fmt.Fprintf(w, "%s\n", data)
		}
	}

}

func timetableEdit(w http.ResponseWriter, r *http.Request) {

	w.Header().Set("Content-type", "application/json")

	params := mux.Vars(r)
	tsID := params["timeslotID"]

	if db, err := sql.Open("mysql", dbConnString); err == nil {
		// handle error
		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
		}
		defer db.Close()

		GetTimeSlotDB(db)
		ts, err2 := json.Marshal(timeslotList)
		if len(ts) > 0 && err2 != nil {
			fmt.Println(err)
			return
		}

		if _, exists := timeslotList[tsID]; exists {
			if r.Method == "DELETE" {

				_, err := db.Exec("USE timetable_db; DELETE FROM Timeslot WHERE ID=?", tsID)
				if err != nil {
					w.WriteHeader(http.StatusInternalServerError)
				}
				fmt.Fprintf(w, tsID, "Deleted")
				delete(timeslotList, tsID)

			} else if r.Method == "POST" {

				w.WriteHeader(http.StatusConflict)

			} else if r.Method == "PUT" {
				updatedTS := Timeslot{}
				reqBody, _ := ioutil.ReadAll(r.Body)
				json.Unmarshal(reqBody, &updatedTS)

				_, err := db.Exec("USE timetable_db; UPDATE Timeslot SET module_code=?, slotDay=?, classNumber=?, module_name=?, classTeacherName=?, classTeacherSalutation=?, classStartTime=?, classEndTime=?, createdbyAccountId=?, moduleType=? WHERE ID=?", updatedTS.ModuleCode, updatedTS.SlotDay, updatedTS.ClassNumber, updatedTS.ModuleName,
					updatedTS.ClassTeacherName, updatedTS.ClassTeacherSalutation, updatedTS.ClassStartTime, updatedTS.ClassEndTime, updatedTS.CreatedByAccountID, updatedTS.ModuleType, tsID)

				delete(timeslotList, tsID)
				timeslotList[tsID] = updatedTS

				fmt.Fprintf(w, tsID, "Updated")

				if err != nil {
					w.WriteHeader(http.StatusInternalServerError)
				}
				w.WriteHeader(http.StatusAccepted)

			} else {
				fmt.Fprintf(w, "Invalid Passenger ID")
			}
		} else {

			if r.Method == "Delete" {

				w.WriteHeader(http.StatusNotFound)
				fmt.Fprintf(w, "Timeslot ID Does Not Exist!")

			}

			if r.Method == "POST" {

				generateNewTimeslotID()

				newTS := Timeslot{}
				reqBody, _ := ioutil.ReadAll(r.Body)
				json.Unmarshal(reqBody, &newTS)
				_, err := db.Exec("USE timetable_db; INSERT INTO Timeslot (ID, module_code, slotDay, classNumber, classTeacherName, classTeacherSalutation, classStartTime, classEndTime, createdbyAccountId, moduleType) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?);", newTSID, newTS.ModuleCode, newTS.SlotDay, newTS.ClassNumber, newTS.ModuleName,
					newTS.ClassTeacherName, newTS.ClassTeacherSalutation, newTS.ClassStartTime, newTS.ClassEndTime, newTS.CreatedByAccountID, newTS.ModuleType, newTSID)
				if err != nil {
					w.WriteHeader(http.StatusInternalServerError)
				}
				timeslotList[tsID] = newTS
				w.WriteHeader(http.StatusAccepted)
				fmt.Fprintf(w, tsID, "Updated")

			} else if r.Method == "PUT" {
				// error message
				w.WriteHeader(http.StatusNotFound)
				fmt.Fprintf(w, "Timeslot ID Does Not Exist!")

			}

		}
	}

}

func electivesEdit(w http.ResponseWriter, r *http.Request) {

	w.Header().Set("Content-type", "application/json")

	params := mux.Vars(r)
	ID := params["ID"]

	if db, err := sql.Open("mysql", dbConnString); err == nil {
		// handle error
		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
		}
		defer db.Close()

		GetModules(db)
		mod, err2 := json.Marshal(timeslotList)
		if len(mod) > 0 && err2 != nil {
			fmt.Println(err)
			return
		}
		fmt.Println(string(mod))

		if _, exists := modulesTakenList[ID]; exists {
			if r.Method == "DELETE" {

				fmt.Printf(ID)

				_, err := db.Exec("USE timetable_db; DELETE FROM ModulesTaken WHERE ID=?", ID)
				if err != nil {
					w.WriteHeader(http.StatusInternalServerError)
				}
				fmt.Fprintf(w, ID, "Deleted")

			} else if r.Method == "POST" {

				w.WriteHeader(http.StatusConflict)

			} else if r.Method == "PUT" {
				updatedMod := Modules{}
				reqBody, _ := ioutil.ReadAll(r.Body)
				json.Unmarshal(reqBody, &updatedMod)

				_, err := db.Exec("USE timetable_db; UPDATE ModulesTaken SET accountID=?, module_code=?, module_name=?, classNumber=? WHERE ID=?", updatedMod.AccountID,
					updatedMod.ModuleCode, updatedMod.ModuleName, updatedMod.ClassNumber, ID)

				fmt.Fprintf(w, ID, "Updated")

				if err != nil {
					w.WriteHeader(http.StatusInternalServerError)
				}
				w.WriteHeader(http.StatusAccepted)

			} else {
				fmt.Fprintf(w, "Invalid Passenger ID")
			}
		} else {

			if r.Method == "POST" {

				generateNewElecID()

				newMod := Modules{}
				reqBody, _ := ioutil.ReadAll(r.Body)
				json.Unmarshal(reqBody, &newMod)
				_, err := db.Exec("USE timetable_db; INSERT INTO Timeslot (ID, accountID, module_code, module_name, classNumber) VALUES (?, ?, ?, ?, ?);", newEID, newMod.AccountID, newMod.ModuleCode, newMod.ModuleName, newMod.ClassNumber)
				if err != nil {
					w.WriteHeader(http.StatusInternalServerError)
				}
				modulesTakenList[ID] = newMod
				w.WriteHeader(http.StatusAccepted)
				fmt.Fprintf(w, ID, "Updated")

			} else if r.Method == "PUT" {
				// error message
				w.WriteHeader(http.StatusNotFound)
				fmt.Fprintf(w, "Passenger ID Does Not Exist!")

			}

		}
	}

}

func GetTimeSlotDB(db *sql.DB) {
	results, err := db.Query("USE timetable_db; SELECT * FROM Timeslot")
	if err != nil {
		log.Fatal(err.Error())
	}
	for results.Next() {
		var rowID string
		var ts Timeslot
		err = results.Scan(&rowID, &ts.ModuleCode, &ts.SlotDay, &ts.ClassNumber, &ts.ModuleName, &ts.ClassTeacherName, &ts.ClassTeacherSalutation, &ts.ClassStartTime, &ts.ClassEndTime, &ts.CreatedByAccountID, &ts.ModuleType)
		if err != nil {
			log.Fatal(err.Error())
		}
		fmt.Println(rowID, ts.ModuleCode, ts.SlotDay, ts.ClassNumber, &ts.ModuleName, ts.ClassTeacherName, ts.ClassTeacherSalutation, ts.ClassStartTime, ts.ClassEndTime, ts.CreatedByAccountID, ts.ModuleType)
		timeslotList[rowID] = ts
	}
}

func GetModules(db *sql.DB) {
	results, err := db.Query("USE timetable_db; SELECT * FROM ModulesTaken")
	if err != nil {
		log.Fatal(err.Error())
	}
	for results.Next() {
		var rowID string
		var m Modules
		err = results.Scan(&rowID, &m.AccountID, &m.ModuleCode, &m.ModuleName, &m.ClassNumber)
		if err != nil {
			log.Fatal(err.Error())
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

func generateNewElecID() {

	idList := []int{}
	for a, _ := range modulesTakenList {
		aC, _ := strconv.Atoi(a)
		idList = append(idList, aC)
	}

	newEID = idList[len(idList)-1] + 1
}
