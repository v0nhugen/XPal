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

	_ "github.com/go-sql-driver/mysql"
	"github.com/gorilla/mux"
	"github.com/joho/godotenv"
	//"strconv"
	//"strings"
	//"github.com/gorilla/mux"
)

type Module struct {
	Mod_code  string  `json:"Mod_code"`
	Mod_name  string  `json:"Mod_name"`
	Mod_units float64 `json:"Mod_units"`
	Mod_type  string  `json:"Mod_type"`
}

type TakenModule struct {
	TakenModID   int     `json:"TakenModID"`
	AccountID    string  `json:"AccountID"`
	AcadYear     int     `json:"AcadYear"`
	AcadSemester int     `json:"AcadSemester"`
	Mod_code     string  `json:"Mod_code"`
	Grade        string  `json:"Grade"`
	Gradepoints  float64 `json:"Gradepoints"`
}

type GPA struct {
	GpaID         int     `json:"GpaID"`
	AccountID     string  `json:"AccountID"`
	AcadYear      int     `json:"AcadYear"`
	AcadSemester  int     `json:"AcadSemester"`
	CurrentGpa    float64 `json:"CurrentGpa"`
	CumulativeGpa float64 `json:"CumulativeGpa"`
}
// db connection string
var dbConnString string 

func main() {
	envErr := godotenv.Load("results.env")
	if envErr != nil {
		log.Fatalln("Could not load .env file")
	}
	dbConnString = fmt.Sprintf(`%s:%s@tcp(%v:%v)/%s?parseTime=true`, os.Getenv("MYSQL_USER"), os.Getenv("MYSQL_PASSWORD"), os.Getenv("MYSQL_HOST"), os.Getenv("MYSQL_PORT"), os.Getenv("MYSQL_DATABASE"))
	router := mux.NewRouter()
	fmt.Println("Listening at port 5460")
	router.HandleFunc("/test", test).Methods("GET", http.MethodOptions)
	router.HandleFunc("/api/v1/Modules", moduleFunc).Methods("GET")
	router.HandleFunc("/api/v1/Results/{accountID}", resultsFunc).Methods("GET", "PUT", "OPTIONS")
	router.HandleFunc("/api/v1/GPA/{accountID}", gpaFunc).Methods("GET")
	log.Fatal(http.ListenAndServe(":5460", router)) // MUST EDIT
}

func test(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, "%v", bytes.NewBufferString("Hello testing!"))
}



func moduleFunc(w http.ResponseWriter, r *http.Request) {
	//====================================
	// Get all Modules
	//====================================
	if r.Method == "GET" {
		db, err := sql.Open("mysql", dbConnString)
		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
		}

		results, err := db.Query("USE results_db; SELECT * FROM Module")
		defer db.Close()
		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
		}

		// Empty Slice
		var allModules []Module

		for results.Next() {
			var m Module
			err = results.Scan(&m.Mod_code, &m.Mod_name, &m.Mod_units, &m.Mod_type)
			if err != nil {
				w.WriteHeader(http.StatusInternalServerError)
			}
			allModules = append(allModules, m)
		}
		// Return http accepted code
		w.WriteHeader(http.StatusAccepted)
		// Return slice containing list of all avaliable modules
		json.NewEncoder(w).Encode(allModules)
	}
}

func resultsFunc(w http.ResponseWriter, r *http.Request) {
	//====================================
	// Login checking if student or admin
	//====================================
	params := mux.Vars(r)

	// Checking if its student or admin login
	loggedAccountID := params["accountID"]

	firstChar := loggedAccountID[0:1] // Takes first character of accountID to check

	//====================================
	// STUDENT FUNCTIONS
	//====================================
	if firstChar == "S" {
		if r.Method == "GET" {
			// Get all taken module results from logged student account
			db, err := sql.Open("mysql", dbConnString)
			if err != nil {
				w.WriteHeader(http.StatusInternalServerError)
			}

			results, err := db.Query("USE results_db; SELECT * FROM TakenModule WHERE accountID = ?", loggedAccountID)
			defer db.Close()
			if err != nil {
				w.WriteHeader(http.StatusInternalServerError)
			}

			// Empty Slice
			var allTakenModules []TakenModule

			for results.Next() {
				var tm TakenModule
				err = results.Scan(&tm.TakenModID, &tm.AccountID, &tm.AcadYear, &tm.AcadSemester, &tm.Mod_code, &tm.Grade, &tm.Gradepoints)
				if err != nil {
					w.WriteHeader(http.StatusInternalServerError)
				}
				allTakenModules = append(allTakenModules, tm)
			}
			// Return http accepted code
			w.WriteHeader(http.StatusAccepted)
			// Return slice containing every module taken by student and their marks
			json.NewEncoder(w).Encode(allTakenModules)
		}
		//====================================
		// ADMIN FUNCTIONS
		//====================================
	} else if firstChar == "a" { // ADMIN FUNCTIONS
		if r.Method == "GET" {
			// Get all taken module results from all student accounts
			db, err := sql.Open("mysql", dbConnString)
			if err != nil {
				w.WriteHeader(http.StatusInternalServerError)
			}

			results, err := db.Query("USE results_db; SELECT * FROM TakenModule")
			defer db.Close()
			if err != nil {
				w.WriteHeader(http.StatusInternalServerError)
			}

			// Empty Slice
			var allTakenModules []TakenModule

			for results.Next() {
				var tm TakenModule
				err = results.Scan(&tm.TakenModID, &tm.AccountID, &tm.AcadYear, &tm.AcadSemester, &tm.Mod_code, &tm.Grade, &tm.Gradepoints)
				if err != nil {
					w.WriteHeader(http.StatusInternalServerError)
				}
				allTakenModules = append(allTakenModules, tm)
			}
			// Return http accepted code
			w.WriteHeader(http.StatusAccepted)
			// Return slice containing every module taken by all students and their marks
			json.NewEncoder(w).Encode(allTakenModules)

		} else if r.Method == "PUT" { // ***To update Grade only!
			//====================================
			// Get all Modules
			//====================================
			db, err := sql.Open("mysql", dbConnString)
			if err != nil {
				w.WriteHeader(http.StatusInternalServerError)
			}
			results, err := db.Query("USE results_db; SELECT * FROM Module")
			defer db.Close()
			if err != nil {
				w.WriteHeader(http.StatusInternalServerError)
			}
			// Empty Slice
			var allModules []Module

			for results.Next() {
				var m Module
				err = results.Scan(&m.Mod_code, &m.Mod_name, &m.Mod_units, &m.Mod_type)
				if err != nil {
					w.WriteHeader(http.StatusInternalServerError)
				}
				allModules = append(allModules, m)
			}

			//====================================
			// Make the map for grades mapping
			//====================================
			gradeBindings := make(map[string]float64)

			gradeBindings["A+"] = 4
			gradeBindings["A"] = 4
			gradeBindings["A-"] = 3.7
			gradeBindings["B+"] = 3.3
			gradeBindings["B"] = 3
			gradeBindings["B-"] = 2.7
			gradeBindings["C+"] = 2.3
			gradeBindings["C"] = 2
			gradeBindings["C-"] = 1.7
			gradeBindings["D+"] = 1.3
			gradeBindings["D"] = 1
			gradeBindings["D-"] = 0.7
			gradeBindings["F"] = 0

			//====================================
			// Reads the request
			//====================================
			if body, err := ioutil.ReadAll(r.Body); err == nil {
				var etm TakenModule // Empty TakenModule object

				if err := json.Unmarshal(body, &etm); err == nil {
					//====================================
					// Finds the grade lettering than updates the gradepoints first before writing to DB
					//====================================
					for _, v1 := range allModules {
						if etm.Mod_code == v1.Mod_code {
							editedModUnits := v1.Mod_units

							for k, v2 := range gradeBindings {
								if etm.Grade == k {
									etm.Gradepoints = v2 * editedModUnits
									break
								}
							}
						}
					}
					//====================================
					// Opens database to write new data in
					//====================================
					db, err := sql.Open("mysql", dbConnString)
					if err != nil {
						w.WriteHeader(http.StatusInternalServerError)
					}
					db.Exec("USE results_db; UPDATE TakenModule SET grade = ?, gradepoints = ? WHERE takenModID = ?", &etm.Grade, &etm.Gradepoints, &etm.TakenModID)
					defer db.Close()

					// Return http accepted code
					w.WriteHeader(http.StatusAccepted)

				}
			}
		}
	} else {
		w.WriteHeader(http.StatusBadRequest)
	}
}

func gpaFunc(w http.ResponseWriter, r *http.Request) {
	// ADMIN has no functionality here, as GPA is calculated automatically and cannot be altered.
	//====================================
	// Login checking if student or admin
	//====================================
	params := mux.Vars(r)

	// Checking if its student or admin login
	loggedAccountID := params["accountID"]

	firstChar := loggedAccountID[0:1] // Takes first character of accountID to check

	if firstChar == "S" {
		if r.Method == "GET" {
			// Updates all GPA records of the logged student to ensure latest results
			updatingGPARecords(loggedAccountID)

			//====================================
			// Open database to retrieve ga data
			//====================================
			db, err := sql.Open("mysql", dbConnString)
			if err != nil {
				w.WriteHeader(http.StatusInternalServerError)
			}

			results, err := db.Query("USE results_db; SELECT * FROM GPA WHERE accountID = ?", loggedAccountID)
			defer db.Close()
			if err != nil {
				w.WriteHeader(http.StatusInternalServerError)
			}

			// Empty Slice
			var allGPA []GPA

			for results.Next() {
				var g GPA
				err = results.Scan(&g.GpaID, &g.AccountID, &g.AcadYear, &g.AcadSemester, &g.CurrentGpa, &g.CumulativeGpa)
				if err != nil {
					w.WriteHeader(http.StatusInternalServerError)
				}
				allGPA = append(allGPA, g)
			}
			// Return http accepted code
			w.WriteHeader(http.StatusAccepted)
			// Return slice containing list of all avaliable modules
			json.NewEncoder(w).Encode(allGPA)
		}

	} else {
		w.WriteHeader(http.StatusBadRequest)
	}
}

func updatingGPARecords(loggedAccountID string) {
	//====================================
	// Take all taken modules from logged student account
	//====================================
	db, err := sql.Open("mysql", dbConnString)
	if err != nil {
		log.Fatal(err.Error())
	}
	results, err := db.Query("USE results_db; SELECT * FROM TakenModule WHERE accountID = ?", loggedAccountID)
	defer db.Close()
	if err != nil {
		log.Fatal(err.Error())
	}

	// Empty Slice
	var allTakenModules []TakenModule

	for results.Next() {
		var tm TakenModule
		err = results.Scan(&tm.TakenModID, &tm.AccountID, &tm.AcadYear, &tm.AcadSemester, &tm.Mod_code, &tm.Grade, &tm.Gradepoints)
		if err != nil {
			log.Fatal(err.Error())
		}
		allTakenModules = append(allTakenModules, tm)
	}

	//====================================
	// Get all modules (For their units)
	//====================================
	db2, err2 := sql.Open("mysql", dbConnString)
	if err2 != nil {
		panic(err2.Error())
	}

	results2, err3 := db2.Query("USE results_db; SELECT * FROM Module")
	defer db2.Close()
	if err3 != nil {
		panic(err3.Error())
	}

	// Empty Slice
	var allModules []Module

	for results2.Next() {
		var m Module
		err = results2.Scan(&m.Mod_code, &m.Mod_name, &m.Mod_units, &m.Mod_type)
		if err != nil {
			log.Fatal(err.Error())
		}
		allModules = append(allModules, m)
	}

	// Total Gradepoint variables
	var y1s1TotalGradePoints float64
	var y1s2TotalGradePoints float64

	var y2s3TotalGradePoints float64
	var y2s4TotalGradePoints float64

	var y3s5TotalGradePoints float64
	var y3s6TotalGradePoints float64

	// Total Units variables
	var y1s1TotalUnits float64
	var y1s2TotalUnits float64

	var y2s3TotalUnits float64
	var y2s4TotalUnits float64

	var y3s5TotalUnits float64
	var y3s6TotalUnits float64

	//====================================
	// Cumulating gradepoints and units for each year and their semesters
	//====================================
	for _, v := range allTakenModules {
		if v.AcadYear == 1 && v.AcadSemester == 1 {
			// Calculate Total Gradepoints
			y1s1TotalGradePoints = y1s1TotalGradePoints + v.Gradepoints

			// Calculate Total Units
			for _, v2 := range allModules {
				if v.Mod_code == v2.Mod_code {
					y1s1TotalUnits = y1s1TotalUnits + v2.Mod_units
				}
			}

		} else if v.AcadYear == 1 && v.AcadSemester == 2 {
			// Calculate Total Gradepoints
			y1s2TotalGradePoints = y1s2TotalGradePoints + v.Gradepoints

			// Calculate Total Units
			for _, v2 := range allModules {
				if v.Mod_code == v2.Mod_code {
					y1s2TotalUnits = y1s2TotalUnits + v2.Mod_units
				}
			}

		} else if v.AcadYear == 2 && v.AcadSemester == 3 {
			// Calculate Total Gradepoints
			y2s3TotalGradePoints = y2s3TotalGradePoints + v.Gradepoints

			// Calculate Total Units
			for _, v2 := range allModules {
				if v.Mod_code == v2.Mod_code {
					y2s3TotalUnits = y2s3TotalUnits + v2.Mod_units
				}
			}

		} else if v.AcadYear == 2 && v.AcadSemester == 4 {
			// Calculate Total Gradepoints
			y2s4TotalGradePoints = y2s4TotalGradePoints + v.Gradepoints

			// Calculate Total Units
			for _, v2 := range allModules {
				if v.Mod_code == v2.Mod_code {
					y2s4TotalUnits = y2s4TotalUnits + v2.Mod_units
				}
			}

		} else if v.AcadYear == 3 && v.AcadSemester == 5 {
			// Calculate Total Gradepoints
			y3s5TotalGradePoints = y3s5TotalGradePoints + v.Gradepoints

			// Calculate Total Units
			for _, v2 := range allModules {
				if v.Mod_code == v2.Mod_code {
					y3s5TotalUnits = y3s5TotalUnits + v2.Mod_units
				}
			}

		} else if v.AcadYear == 3 && v.AcadSemester == 6 {
			// Calculate Total Gradepoints
			y3s6TotalGradePoints = y3s6TotalGradePoints + v.Gradepoints

			// Calculate Total Units
			for _, v2 := range allModules {
				if v.Mod_code == v2.Mod_code {
					y3s6TotalUnits = y3s6TotalUnits + v2.Mod_units
				}
			}

		}
	}
	//====================================
	// Updating to database on latest GPA calculations
	//====================================
	// Y1S1 Total GPA (Cumulative & Current)
	y1s1CurrentGPA := y1s1TotalGradePoints / y1s1TotalUnits
	y1s1CumulativeGPA := y1s1TotalGradePoints / y1s1TotalUnits

	// Open Database connection
	db3, err3 := sql.Open("mysql", dbConnString)
	if err3 != nil {
		panic(err3.Error())
	}
	db3.Exec("USE results_db; UPDATE GPA SET currentGpa = ?, cumulativeGpa = ? WHERE accountID = ? AND acadYear = ? AND acadSemester = ?", y1s1CurrentGPA, y1s1CumulativeGPA, loggedAccountID, 1, 1)
	defer db3.Close()

	// Y1S2 Total GPA (Cumulative & Current)
	y1s2CurrentGPA := y1s2TotalGradePoints / y1s2TotalUnits
	y1s2CumulativeGPA := (y1s1TotalGradePoints + y1s2TotalGradePoints) / (y1s1TotalUnits + y1s2TotalUnits)

	// Open Database connection
	db4, err4 := sql.Open("mysql", dbConnString)
	if err4 != nil {
		panic(err4.Error())
	}
	db4.Exec("USE results_db; UPDATE GPA SET currentGpa = ?, cumulativeGpa = ? WHERE accountID = ? AND acadYear = ? AND acadSemester = ?", y1s2CurrentGPA, y1s2CumulativeGPA, loggedAccountID, 1, 2)
	defer db4.Close()

	// Y2S3 Total GPA (Cumulative & Current)
	y2s3CurrentGPA := y2s3TotalGradePoints / y2s3TotalUnits
	y2s3CumulativeGPA := (y1s1TotalGradePoints + y1s2TotalGradePoints + y2s3TotalGradePoints) / (y1s1TotalUnits + y1s2TotalUnits + y2s3TotalUnits)

	// Open Database connection
	db5, err5 := sql.Open("mysql", dbConnString)
	if err5 != nil {
		panic(err5.Error())
	}
	db5.Exec("USE results_db; UPDATE GPA SET currentGpa = ?, cumulativeGpa = ? WHERE accountID = ? AND acadYear = ? AND acadSemester = ?", y2s3CurrentGPA, y2s3CumulativeGPA, loggedAccountID, 2, 3)
	defer db5.Close()

	// Y2S4 Total GPA (Cumulative & Current)
	y2s4CurrentGPA := y2s4TotalGradePoints / y2s4TotalUnits
	y2s4CumulativeGPA := (y1s1TotalGradePoints + y1s2TotalGradePoints + y2s3TotalGradePoints + y2s4TotalGradePoints) / (y1s1TotalUnits + y1s2TotalUnits + y2s3TotalUnits + y2s4TotalUnits)

	// Open Database connection
	db6, err6 := sql.Open("mysql", dbConnString)
	if err6 != nil {
		panic(err6.Error())
	}
	db6.Exec("USE results_db; UPDATE GPA SET currentGpa = ?, cumulativeGpa = ? WHERE accountID = ? AND acadYear = ? AND acadSemester = ?", y2s4CurrentGPA, y2s4CumulativeGPA, loggedAccountID, 2, 4)
	defer db6.Close()

	// Y3S5 Total GPA (Cumulative & Current)
	y3s5CurrentGPA := y3s5TotalGradePoints / y3s5TotalUnits
	y3s5CumulativeGPA := (y1s1TotalGradePoints + y1s2TotalGradePoints + y2s3TotalGradePoints + y2s4TotalGradePoints + y3s5TotalGradePoints) / (y1s1TotalUnits + y1s2TotalUnits + y2s3TotalUnits + y2s4TotalUnits + y3s5TotalUnits)

	// Open Database connection
	db7, err7 := sql.Open("mysql", dbConnString)
	if err7 != nil {
		panic(err7.Error())
	}
	db7.Exec("USE results_db; UPDATE GPA SET currentGpa = ?, cumulativeGpa = ? WHERE accountID = ? AND acadYear = ? AND acadSemester = ?", y3s5CurrentGPA, y3s5CumulativeGPA, loggedAccountID, 3, 5)
	defer db7.Close()

	// Y3S6 Total GPA (Cumulative & Current)
	y3s6CurrentGPA := y3s6TotalGradePoints / y3s6TotalUnits
	y3s6CumulativeGPA := (y1s1TotalGradePoints + y1s2TotalGradePoints + y2s3TotalGradePoints + y2s4TotalGradePoints + y3s5TotalGradePoints + y3s6TotalGradePoints) / (y1s1TotalUnits + y1s2TotalUnits + y2s3TotalUnits + y2s4TotalUnits + y3s5TotalUnits + y3s6TotalUnits)

	// Open Database connection
	db8, err8 := sql.Open("mysql", dbConnString)
	if err8 != nil {
		panic(err8.Error())
	}
	db8.Exec("USE results_db; UPDATE GPA SET currentGpa = ?, cumulativeGpa = ? WHERE accountID = ? AND acadYear = ? AND acadSemester = ?", y3s6CurrentGPA, y3s6CumulativeGPA, loggedAccountID, 3, 6)
	defer db8.Close()
}
