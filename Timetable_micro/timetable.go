package main

// https://codepen.io/Yuvaraj/pen/JVbmaG

// micro service for viewing timetable

import ( 
	“fmt”
	“time”
)


// ====================================[Structs]====================================

type admin struct {
	// tbc w/ keane

}

type student struct {
	// tbc w/ keane
	StudentID string `json:"Student ID"`
	StudentName string `json:"Student Name"`
}

type timetable struct {
	StudentID string `json:"Student ID"`
	StudentName string `json:"Student Name"`
	CourseType string `json:"Course Type"` // Academic, Minor Programme, CCA, Student-created
}

type timeslot struct {
	Subject                string `json:"Subject"`
	Day 				   string `json:"Day"`
	ClassNumber            string `json:"Class Number"`
	ClassTeacherLastName   string `json:"Mobile Number"`
	ClassTeacherSalutation string `json:"Email Address"`
	ClassStartTime time.Time `json:"Start Time"`
	ClassEndTime time.Time `json:"Start Time"`
	CreatedByAccountType string `json:"Created By Account Type"`
	CourseType string `json:"Course Type"` // Academic, Minor Programme, CCA, Student-created
}

type Subject struct {
	SubjectID     string `json:"First Name"`
	SubjectName string `json:"Subject Name"`
}


var timeslots = map[string]map[string]timeslot{} // CourseType, then day
var timeslotAcademic = map[string]map[string]timeslot{} 
var timeslotMinorProg = map[string]map[string]timeslot{} 
var timeslotCCA = map[string]map[string]timeslot{}

func main() {

	// https://www.youtube.com/watch?v=UeUDGEa0AX4
	// https://www.youtube.com/watch?v=Uo9MSE2Gbzs

	// mux := http.NewServerMux()
	// tmpl = template.Must(template.ParseFiles("timetable.html"))
	// mux.HandleFunc("/timetable", timetable)

	router := mux.NewRouter()
	router.HandleFunc("/api/v1/timetable", timetableFilter)
	router.HandleFunc("/api/v1/timetable/{userID}", timetable).Methods("GET", "DELETE", "PUT", "POST")
	fmt.Println("Listening at port 1000")
	log.Fatal(http.ListenAndServe(":1000", router))

}

// func timetable(w http.ResponseWriter, r *http.Request) {

// 	data

// }

func timetable(w http.ResponseWriter, r *http.Request) {

	w.Header().Set("Content-type", "application/json")

	params := mux.Vars(r)
	userID := params["userID"]

	db, err := sql.Open("mysql", "user:password@tcp(127.0.0.1:3306)/timetable_db")
	if err != nil {
		panic(err.Error())
	}
	defer db.Close()

	GetDB(db)
	e, err := json.Marshal(timetableList)
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println(string(e))
	if details, exists := timetablelist[userID]; exists {
		if r.Method == "GET" { // GET METHOD
			data, _ := json.Marshal(details)
			if err != nil {
				log.Fatal(err)
			}
			fmt.Fprintf(w, "%s\n", data)

		} else if r.Method == "DELETE" {
			// to change later
			_, err := db.Exec("DELETE FROM PASSENGER WHERE ID=?", userID)
			if err != nil {
				panic(err.Error())
			}
			fmt.Fprintf(w, driverVal, "Deleted")

		} else if r.Method == "POST" {
			w.WriteHeader(http.StatusConflict)

		} else if r.Method == "PUT" {
			updatedTImetable := timeslot{}
			reqBody, _ := ioutil.ReadAll(r.Body)
			json.Unmarshal(reqBody, &updatedTimeslot)

			// to change later
			_, err := db.Exec("UPDATE Driver SET FirstName=?, LastName=?, MobileNum=?, EmailAddress=?, DriverStatus=?, LicenceNumber=? Where ID=?", updatedDriver.FirstName, updatedDriver.LastName, updatedDriver.MobileNum, updatedDriver.EmailAddr, updatedDriver.DriverStatus, updatedDriver.LicenceNumber, driverVal)
			fmt.Println("Successfull")
			if err != nil {
				panic(err.Error())
			}
			w.WriteHeader(http.StatusAccepted)

		} else {
			fmt.Fprintf(w, "Invalid Passenger ID")
		}
	} else {

		if r.Method == "POST" {

			// to change later
			newDriver := Driver{}
			reqBody, _ := ioutil.ReadAll(r.Body)
			json.Unmarshal(reqBody, &newDriver)
			_, err := db.Exec("INSERT into Driver (ID, FirstName, LastName, MobileNum, EmailAddress, DriverStatus, LicenceNumber) value(?, ?, ?, ?, ?, ?)", driverVal, newDriver.FirstName, newDriver.LastName, newDriver.MobileNum, newDriver.EmailAddr, newDriver.DriverStatus, newDriver.LicenceNumber)
			if err != nil {
				panic(err.Error())
			}
			driverList[driverVal] = newDriver
			w.WriteHeader(http.StatusAccepted)

		} else if r.Method == "PUT" {
			w.WriteHeader(http.StatusNotFound)
			fmt.Fprintf(w, "Passenger ID Does Not Exist!")
		}

	}

}