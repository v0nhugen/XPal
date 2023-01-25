package main

import (
	"database/sql"
	"encoding/json"
	"io/ioutil"

	"fmt"
	"log"
	"net/http"

	_ "github.com/go-sql-driver/mysql"

	"github.com/gorilla/mux"
)

type Facility struct {
	Facility     string `json:"Facility"`
	Description  string `json:"LastName"`
	Capacity     string `json:"Capacity"`
	Availability string `json:"Availability"`
}

type Booking struct {
	StudentId       string `json:"StudentId"`
	FacilityId      string `json:"FacilityId"`
	StartTime       string `json:"StartTime`
	EndTime         string `json:"EndTime`
	BookingValidity string `json:"BookingValidity"`
}

type AllFacility struct {
	Facilities map[string]Facility `json:"Facility"`
}

type AllBooking struct {
	Bookings map[string]Booking `json:"Booking"`
}

var facilitylist = map[string]Facility{}
var bookinglist = map[string]Booking{}

func main() {

	router := mux.NewRouter()

	router.HandleFunc("/facility", viewfacility).Methods("GET")
	router.HandleFunc("/facility/{facilityid}", facility).Methods("POST", "PUT", "DELETE")
	router.HandleFunc("/booking", viewbooking).Methods("GET")
	router.HandleFunc("/booking/{bookingid}/{facilityid}/{studentid}", booking).Methods("POST", "PUT", "DELETE")
	fmt.Println("Listening at port 5000")

	log.Fatal(http.ListenAndServe(":5000", router))
}

// DB to get all the available facilities
func viewfacility(w http.ResponseWriter, r *http.Request) {

	db, err := sql.Open("mysql", "user:password@tcp(127.0.0.1:3306)/facility_db")
	if err != nil {
		fmt.Println(err)
	}
	defer db.Close()

	//Select all passengers from the passenger table
	results, err := db.Query("SELECT * from Facility")
	if err != nil {
		fmt.Println(err)
	}

	for results.Next() {

		var f Facility
		var facilityid string

		err := results.Scan(&facilityid, &f.Facility, &f.Description, &f.Capacity, &f.Availability)
		if err != nil {
			fmt.Println("failed to scan")
			fmt.Println(err)
		}
		fmt.Println("ID No.: ", facilityid, "Facility Name: ", f.Facility, "Description:", f.Description, "Capacity:", f.Capacity, "Availability", f.Availability)

		facilitylist[facilityid] = f
	}
	data, _ := json.Marshal(map[string]map[string]Facility{"Facilities": facilitylist})

	fmt.Fprintf(w, "%s\n", data)

}

func facility(w http.ResponseWriter, r *http.Request) {

	params := mux.Vars(r)

	if r.Method == "POST" {
		if body, err := ioutil.ReadAll(r.Body); err == nil {
			var data Facility //input from the user

			if err := json.Unmarshal(body, &data); err == nil {

				//If passenger does not exist, insert into database.
				_, fExist := facilityExist(params["facilityid"])

				if !fExist {

					createFacility(params["facilityid"], data) //insert to db //passing values into function
					w.WriteHeader(http.StatusAccepted)         //202

				} else {

					w.WriteHeader(http.StatusConflict) //409
					fmt.Fprintf(w, "Fac ID exists")
				}

			} else {
				fmt.Println(err)
			}
		}

		//PUT
	} else if r.Method == "PUT" {
		if body, err := ioutil.ReadAll(r.Body); err == nil {
			var data Facility //input from the user

			if err := json.Unmarshal(body, &data); err == nil {

				//if passenger id exist, update, if not, don't update
				_, pExist := facilityExist(params["facilityid"])

				if pExist {

					fmt.Println("Passenger ID Exists, Updating Passenger Details...")
					updateFacility(params["facilityid"], data)

					w.WriteHeader(http.StatusAccepted) //202

				} else {

					w.WriteHeader(http.StatusNotFound) //404
					fmt.Println("Passenger ID does not exist")

				}
			} else {
				fmt.Println(err)
			}

		} else {
			fmt.Println(err)
		}

	} else if r.Method == "DELETE" {

	}

}

func createFacility(facilityid string, f Facility) {
	db, err := sql.Open("mysql", "user:password@tcp(127.0.0.1:3306)/facility_db")
	if err != nil {
		fmt.Println("Error")
	}
	defer db.Close()

	_, err = db.Exec("INSERT into Facility values(?,?,?,?,?)", facilityid, f.Facility, f.Description, f.Capacity, f.Availability)
	if err != nil {
		fmt.Println("Error")
		fmt.Println(err)
	} else {
		fmt.Println("New Passenger Inserted.")
	}
}

func facilityExist(facilityid string) (Facility, bool) {

	db, err := sql.Open("mysql", "user:password@tcp(127.0.0.1:3306)/facility_db")
	if err != nil {
		panic(err.Error())
	}
	defer db.Close()

	var f Facility
	var id string

	results := db.QueryRow("Select * from Facility where id =?", facilityid)
	err = results.Scan(&id, &f.Facility, &f.Description, &f.Capacity, &f.Availability)
	fmt.Println(err)

	if err == sql.ErrNoRows {
		return f, false
	}
	return f, true
}

func updateFacility(facilityid string, f Facility) {

	db, err := sql.Open("mysql", "user:password@tcp(127.0.0.1:3306)/facility_db")
	if err != nil {
		fmt.Println("Failed to connect to DB")
		fmt.Println(err)
	}
	defer db.Close()

	_, err = db.Exec("UPDATE Facility SET Facility=?, Description=?, Capacity=?, Availability=? WHERE ID = ?", f.Facility, f.Description, f.Capacity, f.Availability, facilityid)
	//db exec will return rows and primary key

	if err != nil {
		fmt.Println(err)
	} else {
		fmt.Println("Record Updated Successfully")
	}

}

// Booking

// DB to get all the available bookings
func viewbooking(w http.ResponseWriter, r *http.Request) {

	db, err := sql.Open("mysql", "user:password@tcp(127.0.0.1:3306)/facility_db")
	if err != nil {
		fmt.Println(err)
	}
	defer db.Close()

	//Select all passengers from the passenger table
	results, err := db.Query("SELECT * from Booking ")
	if err != nil {
		fmt.Println(err)
	}

	for results.Next() {

		var b Booking
		var bookingid string

		err := results.Scan(&bookingid, &b.StudentId, &b.FacilityId, &b.StartTime, &b.EndTime, &b.BookingValidity)
		if err != nil {
			fmt.Println("failed to scan")
		}
		fmt.Println("ID No.: ", bookingid, "StudentId: ", b.StudentId, "FacilityId: ", b.FacilityId, "StartTime:", b.StartTime, "EndTime:", b.EndTime, "Validity:", b.BookingValidity)

		bookinglist[bookingid] = b
	}
	data, _ := json.Marshal(map[string]map[string]Booking{"Bookings": bookinglist})

	fmt.Fprintf(w, "%s\n", data)

}

func booking(w http.ResponseWriter, r *http.Request) {

	params := mux.Vars(r)

	if r.Method == "POST" {
		if body, err := ioutil.ReadAll(r.Body); err == nil {
			var data Booking //input from the user

			if err := json.Unmarshal(body, &data); err == nil {

				//If passenger does not exist, insert into database.
				_, bExist := bookingExist(params["bookingid"])

				if !bExist {

					createBooking(params["bookingid"], params["studentid"], params["facilityid"], data) //insert to db //passing values into function
					w.WriteHeader(http.StatusAccepted)                                                  //202

				} else {

					w.WriteHeader(http.StatusConflict) //409
					fmt.Fprintf(w, "Booking ID exists")
				}

			} else {
				fmt.Println(err)
			}
		}

		//PUT
	} else if r.Method == "DELETE" {
		if body, err := ioutil.ReadAll(r.Body); err == nil {
			var data Facility //input from the user

			if err := json.Unmarshal(body, &data); err == nil {

				//if passenger id exist, update, if not, don't update
				_, bExist := bookingExist(params["bookingid"])

				if bExist {

					fmt.Println("Passenger ID Exists, Updating Passenger Details...")
					deleteBooking(params["facilityid"], data)

					w.WriteHeader(http.StatusAccepted) //202

				} else {

					w.WriteHeader(http.StatusNotFound) //404
					fmt.Println("Passenger ID does not exist")

				}
			} else {
				fmt.Println(err)
			}

		} else {
			fmt.Println(err)
		}

	} else if r.Method == "DELETE" {

	}

}

func createBooking(bookingid string, studentid string, facilityid string, b Booking) {
	db, err := sql.Open("mysql", "user:password@tcp(127.0.0.1:3306)/facility_db")
	if err != nil {
		fmt.Println("Error")
	}
	defer db.Close()

	_, err = db.Exec("INSERT into Booking values(?,?,?,?,?,?)", bookingid, studentid, facilityid, b.StartTime, b.EndTime, b.BookingValidity)
	if err != nil {
		fmt.Println("Error")
		fmt.Println(err)
	} else {
		fmt.Println("New Passenger Inserted.")
	}
}

func bookingExist(bookingid string) (Booking, bool) {

	db, err := sql.Open("mysql", "user:password@tcp(127.0.0.1:3306)/facility_db")
	if err != nil {
		panic(err.Error())
	}
	defer db.Close()

	var b Booking
	var id string

	results := db.QueryRow("Select * from Booking where id =?", bookingid)
	err = results.Scan(&id, &f.Facility, &f.Description, &f.Capacity, &f.Availability)
	fmt.Println(err)

	if err == sql.ErrNoRows {
		return b, false
	}
	return b, true
}
