package main

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"fmt"
	"io/ioutil"
	"log"
	"net/http"
	"time"

	_ "github.com/go-sql-driver/mysql"

	"github.com/gorilla/mux"
)

// Facility struct holds the properties of a single facility
type Facility struct {
	Facility    string `json:"Facility"`
	Description string `json:"Description"`
	Capacity    string `json:"Capacity"`
}

// Booking struct holds the properties of a single booking
type Booking struct {
	StudentId       string `json:"StudentId"`
	FacilityId      string `json:"FacilityId"`
	StartTime       string `json:"StartTime"`
	EndTime         string `json:"EndTime"`
	BookingValidity string `json:"BookingValidity"`
}

// AllFacility struct holds a map of all facilities with facility ID as key
type AllFacility struct {
	Facilities map[string]Facility `json:"Facility"`
}

// AllBooking struct holds a map of all bookings with booking ID as key
type AllBooking struct {
	Bookings map[string]Booking `json:"Booking"`
}

// facilitylist holds all facilities
var facilitylist = map[string]Facility{}

// bookinglist holds all current bookings
var bookinglist = map[string]Booking{}

// bookinghistorylist holds all completed bookings
var bookinghistorylist = map[string]Booking{}

func main() {
	// Create new router for handling HTTP requests
	router := mux.NewRouter()

	router.HandleFunc("/test", test).Methods("GET", http.MethodOptions)
	
	// Handle request to view all facilities and to perform CRUD operations on a specific facility
	router.HandleFunc("/facility", viewfacility).Methods("GET")
	router.HandleFunc("/facility/{facilityid}", facility).Methods("POST", "PUT", "DELETE", "OPTIONS")

	// Handle request to view all bookings and to perform CRUD operations on a specific booking
	router.HandleFunc("/booking", viewbooking).Methods("GET")
	router.HandleFunc("/booking/{bookingid}/{studentid}/{facilityid}", booking).Methods("POST", "DELETE", "OPTIONS")

	// Handle request to refresh and update the booking validity
	router.HandleFunc("/update-booking-validity", updateBookingValidity).Methods("GET")

	// Handle request to view the booking history of a specific student
	router.HandleFunc("/booking/history/{studentid}", bookinghistory).Methods("GET")

	// Start listening at port 5000
	fmt.Println("Listening at port 5000")
	log.Fatal(http.ListenAndServe(":5000", router))
}
func test(w http.ResponseWriter, r *http.Request){
	fmt.Fprintf(w,"%v",bytes.NewBufferString("Hello testing!"))
}
// refresh button, updates all bookings to completed and updates the respective capacity of facility
func updateBookingValidity(w http.ResponseWriter, r *http.Request) {
	db, err := sql.Open("mysql", "user:password@tcp(127.0.0.1:3306)/facility_db")
	if err != nil {
		fmt.Println(err)
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	defer db.Close()

	now := time.Now()

	rows, err := db.Query("SELECT ID FROM Facility")
	if err != nil {
		fmt.Println("Error getting facility IDs:", err)
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	for rows.Next() {
		var facilityID string
		if err := rows.Scan(&facilityID); err != nil {
			fmt.Println("Error scanning facility ID:", err)
			w.WriteHeader(http.StatusInternalServerError)
			return
		}

		result, err := db.Exec("UPDATE booking SET BookingValidity = 'completed' WHERE EndTime < ? AND BookingValidity = 'pending' AND FacilityID = ?", now, facilityID)
		if err != nil {
			fmt.Println("Error updating bookings:", err)
			w.WriteHeader(http.StatusInternalServerError)
			return
		}

		affectedRows, _ := result.RowsAffected()

		if affectedRows == 0 {
			fmt.Println("No bookings found to be completed for Facility ID: ", facilityID)
		} else {
			_, err = db.Exec("UPDATE Facility SET capacity = capacity + ?  WHERE ID = ?", affectedRows, facilityID)
			if err != nil {
				fmt.Println("Error updating capacity:", err)
				w.WriteHeader(http.StatusInternalServerError)
				return
			}
		}
	}
	w.WriteHeader(http.StatusOK)
}

// Get all the facilities
func viewfacility(w http.ResponseWriter, r *http.Request) {

	db, err := sql.Open("mysql", "user:password@tcp(127.0.0.1:3306)/facility_db")
	if err != nil {
		fmt.Println(err)
	}
	defer db.Close()

	//Select all Facility from the Facility table
	results, err := db.Query("SELECT * from Facility")
	if err != nil {
		fmt.Println(err)
	}
	facilitylist = map[string]Facility{}
	for results.Next() {

		var f Facility
		var facilityid string

		err := results.Scan(&facilityid, &f.Facility, &f.Description, &f.Capacity)
		if err != nil {
			fmt.Println("failed to scan")
			fmt.Println(err)
		}
		fmt.Println("ID No.: ", facilityid, "Facility Name: ", f.Facility, "Description:", f.Description, "Capacity:", f.Capacity)

		facilitylist[facilityid] = f
	}
	data, _ := json.Marshal(map[string]map[string]Facility{"Facilities": facilitylist})

	fmt.Fprintf(w, "%s\n", data)

}

func facility(w http.ResponseWriter, r *http.Request) {

	params := mux.Vars(r)

	if r.Method == "POST" {
		if body, err := ioutil.ReadAll(r.Body); err == nil {
			var data Facility

			if err := json.Unmarshal(body, &data); err == nil {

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

				_, pExist := facilityExist(params["facilityid"])

				if pExist {

					fmt.Println("Facility ID Exists, Updating Facility Details...")
					updateFacility(params["facilityid"], data)

					w.WriteHeader(http.StatusAccepted) //202

				} else {

					w.WriteHeader(http.StatusNotFound) //404
					fmt.Println("Facility ID does not exist")

				}
			} else {
				fmt.Println(err)
			}

		} else {
			fmt.Println(err)
		}

	} else if r.Method == "DELETE" {
		_, pExist := facilityExist(params["facilityid"])
		_, bPExist := pendingBookingsExist(params["facilityid"])

		if pExist {
			if !bPExist {

				fmt.Println("Facility ID Exists, Deleting...")
				deleteFacility(params["facilityid"])
				deleteBooking(params["facilityid"])
				w.WriteHeader(http.StatusAccepted) //202
			} else {

				w.WriteHeader(http.StatusForbidden) //403
				fmt.Println("There are still pending bookings!")
			}

		} else {

			w.WriteHeader(http.StatusNotFound) //404
			fmt.Println("Facility does not exist")

		}
	}

}

// create facility
func createFacility(facilityid string, f Facility) {
	db, err := sql.Open("mysql", "user:password@tcp(127.0.0.1:3306)/facility_db")
	if err != nil {
		fmt.Println("Error")
	}
	defer db.Close()

	_, err = db.Exec("INSERT into Facility values(?,?,?,?)", facilityid, f.Facility, f.Description, f.Capacity)
	if err != nil {
		fmt.Println("Error")
		fmt.Println(err)
	} else {
		fmt.Println("New Facility Inserted.")
	}
}

// check if facility with same id exist
func facilityExist(facilityid string) (Facility, bool) {

	db, err := sql.Open("mysql", "user:password@tcp(127.0.0.1:3306)/facility_db")
	if err != nil {
		log.Fatal(err.Error())
	}
	defer db.Close()

	var f Facility
	var id string

	results := db.QueryRow("Select * from Facility where id =?", facilityid)
	err = results.Scan(&id, &f.Facility, &f.Description, &f.Capacity)
	fmt.Println(err)

	if err == sql.ErrNoRows {
		return f, false
	}
	return f, true
}

// update facility details
func updateFacility(facilityid string, f Facility) {

	db, err := sql.Open("mysql", "user:password@tcp(127.0.0.1:3306)/facility_db")
	if err != nil {
		fmt.Println("Failed to connect to DB")
		fmt.Println(err)
	}
	defer db.Close()

	_, err = db.Exec("UPDATE Facility SET Facility=?, Description=?, Capacity=? WHERE ID = ?", f.Facility, f.Description, f.Capacity, facilityid)
	//db exec will return rows and primary key

	if err != nil {
		fmt.Println(err)
	} else {
		fmt.Println("Record Updated Successfully")
	}

}

func updateFacilityCapacity(facilityid string) {

	db, err := sql.Open("mysql", "user:password@tcp(127.0.0.1:3306)/facility_db")
	if err != nil {
		fmt.Println("Failed to connect to DB")
		fmt.Println(err)
	}
	defer db.Close()

	_, err = db.Exec("UPDATE Facility SET Capacity=Capacity-1 WHERE ID = ?", facilityid)
	//db exec will return rows and primary key

	if err != nil {
		fmt.Println(err)
	} else {
		fmt.Println("Record Updated Successfully")
	}

}

// check if facility is full or open
func facilityDown(facilityid string) (Facility, bool) {

	db, err := sql.Open("mysql", "user:password@tcp(127.0.0.1:3306)/facility_db")
	if err != nil {
		log.Fatal(err.Error())
	}
	defer db.Close()

	var f Facility
	var id string

	results := db.QueryRow("Select * from Facility where (Capacity = 0 OR Description = 'Closed') AND ID = ?", facilityid)
	err = results.Scan(&id, &f.Facility, &f.Description, &f.Capacity)
	fmt.Println(err)

	if err == sql.ErrNoRows {
		return f, false
	}
	return f, true

}

// BOOKING

// DB to get all the booking history of the student
func viewbooking(w http.ResponseWriter, r *http.Request) {

	params := mux.Vars(r)

	db, err := sql.Open("mysql", "user:password@tcp(127.0.0.1:3306)/facility_db")
	if err != nil {
		fmt.Println(err)
	}
	defer db.Close()

	//Select all Facility from the Facility table
	results, err := db.Query("SELECT * from Booking where StudentId = ? ORDER BY EndTime Desc", params["studentid"])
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

				_, fDown := facilityDown(params["facilityid"])
				_, bExist := studentbookingExist(params["studentid"])

				if !bExist {
					if !fDown {

						createBooking(params["bookingid"], params["studentid"], params["facilityid"], data)
						w.WriteHeader(http.StatusAccepted)
						updateFacilityCapacity(params["facilityid"])

					} else {

						w.WriteHeader(http.StatusForbidden)
						fmt.Fprintf(w, "Facility is Full")
					}

				} else {
					w.WriteHeader(http.StatusConflict)
					fmt.Println("You already have an existing booking! ")
				}

			} else {
				fmt.Println(err)
			}
		}
	}

}

// create new booking.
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
		fmt.Println("New Booking Added.")
	}
}

// student already has an existing booking
func studentbookingExist(studentid string) (Booking, bool) {

	db, err := sql.Open("mysql", "user:password@tcp(127.0.0.1:3306)/facility_db")
	if err != nil {
		log.Fatal(err.Error())
	}
	defer db.Close()

	var b Booking
	var id string

	results := db.QueryRow("Select * from Booking where BookingValidity = 'Pending' AND StudentId = ?", studentid)
	err = results.Scan(&id, &b.StudentId, &b.FacilityId, &b.StartTime, &b.EndTime, b.BookingValidity)
	fmt.Println(err)

	if err == sql.ErrNoRows {
		return b, false
	}
	return b, true
}

func bookinghistory(w http.ResponseWriter, r *http.Request) {

	params := mux.Vars(r)

	db, err := sql.Open("mysql", "user:password@tcp(127.0.0.1:3306)/facility_db")
	if err != nil {
		fmt.Println("failed to connect to db")
	}
	defer db.Close()

	//get all the trips for a specific Booking id, then order it by tripdate in reverse chronological order
	results, err := db.Query("select * from Booking where StudentID = ? ORDER BY StartTime Desc", params["studentid"])
	if err != nil {
		fmt.Println("failed to connect ")
		fmt.Println(err)
	}
	bookinghistorylist = map[string]Booking{}
	//adding this map keeps it empty

	for results.Next() {
		var b Booking
		var bookingid string

		err := results.Scan(&bookingid, &b.StudentId, &b.FacilityId, &b.StartTime, &b.EndTime, &b.BookingValidity)
		if err != nil {
			fmt.Println("failed to scan")
			fmt.Println(err)
		}

		bookinghistorylist[bookingid] = b
		//empty map created ontop ; tripid key ; Trip struct

	}
	data, _ := json.Marshal(map[string]map[string]Booking{"History": bookinghistorylist})

	fmt.Fprintf(w, "%s\n", data)
}

func deleteFacility(facilityid string) {

	// Connect to database
	db, err := sql.Open("mysql", "user:password@tcp(127.0.0.1:3306)/facility_db")
	if err != nil {
		fmt.Println(err)
	}
	defer db.Close()

	_, err = db.Exec("Delete from Facility where ID = ?", facilityid)

	if err != nil {
		fmt.Println(err)

	} else {
		fmt.Println("Facility Deleted Successfully.")
		delete(facilitylist, facilityid)
	}
}

func pendingBookingsExist(facilityid string) (Booking, bool) {

	// Connect to database
	db, err := sql.Open("mysql", "user:password@tcp(127.0.0.1:3306)/facility_db")
	if err != nil {
		fmt.Println(err)
	}
	defer db.Close()

	var b Booking
	var id string

	results := db.QueryRow("Select * from Booking where BookingValidity = 'Pending' AND FacilityId = ?", facilityid)
	err = results.Scan(&id, &b.StudentId, &b.FacilityId, &b.StartTime, &b.EndTime, b.BookingValidity)
	fmt.Println(err)

	if err == sql.ErrNoRows {
		return b, false
	}
	return b, true

}

func deleteBooking(facilityid string) {

	db, err := sql.Open("mysql", "user:password@tcp(127.0.0.1:3306)/facility_db")
	if err != nil {
		fmt.Println(err)
	}
	defer db.Close()

	_, err = db.Exec("Delete from Booking where FacilityID = ?", facilityid)

	if err != nil {
		fmt.Println(err)

	} else {
		fmt.Println("Completed Bookings Deleted Successfully.")
		delete(bookinglist, facilityid)
	}

}
