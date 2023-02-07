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
)

type Account struct { //Uppecase to make Struct Public
	FirstName string `json:"FirstName"`
	LastName  string `json:"LastName"`
	Email     string `json:"Email"`
	Password  string `json:"Password"`
}

var (
	accountValue string
	account_list = map[string]Account{}
	dbConnString string
)

func main() {

	envErr := godotenv.Load("account.env")
	if envErr != nil {
		log.Fatalln("Could not load .env file")
	}

	dbConnString = fmt.Sprintf("%s:%s@tcp(%v:%v)/%s?parseTime=true", os.Getenv("MYSQL_USER"), os.Getenv("MYSQL_PASSWORD"), os.Getenv("MYSQL_HOST"), os.Getenv("MYSQL_PORT"), os.Getenv("MYSQL_DATABASE"))
	router := mux.NewRouter()

	router.HandleFunc("/test", test).Methods("GET", http.MethodOptions)

	// View Map of Accounts, function returns map of all Accounts.
	router.HandleFunc("/api/v1/account", allaccount)

	// Get/Add/Update Specific Account, function either retrieves, creates or updates a Account based on method.
	router.HandleFunc("/api/v1/account/{accountid}", account).Methods("GET", "POST", "PUT", "DELETE", "OPTIONS")

	router.HandleFunc("/api/v1/password/{accountid}/{password}", passwordUpdate)

	fmt.Println("Listening at port 3042")
	log.Fatal(http.ListenAndServe(":3042", router)) //Port 3042 will be used for the Account API
}
func test(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, "%v", bytes.NewBufferString("Hello testing!"))
}

// Used in "/api/v1/account"
func allaccount(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-type", "application/json")
	db, err := sql.Open("mysql", dbConnString)
	if err != nil {
		db.Close()
		w.WriteHeader(http.StatusInternalServerError)
	}
	defer db.Close()

	// Retrieve All Accounts from Database and Populate Map
	RetreiveAccounts(db)

	// Prints out the Account List If No Errors Occur
	data, err := json.Marshal(map[string]map[string]Account{"Accounts": account_list})
	if err != nil {
		log.Fatal(err)
	}
	if len(account_list) != 0 {
		fmt.Fprintf(w, "%s\n", data)
	}
}

// Used in "/api/v1/accounts/{accountid}"
func account(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-type", "application/json")

	db, err := sql.Open("mysql", dbConnString)
	if err != nil {
		db.Close()
		w.WriteHeader(http.StatusInternalServerError)
	}
	defer db.Close()

	// Retrieve the List of accounts in DB & Update Map
	RetreiveAccounts(db)

	// Get Params & Check if account Exists
	params := mux.Vars(r)
	// Retrieves the accountid specified in the API Endpoint which will be used to either Get, Post or Put.
	accountValue = params["accountid"]

	// Check if account ID in accountValue Exists in Map
	accountDetails, exists := account_list[accountValue]

	inputAccount := Account{}
	reqBody, _ := ioutil.ReadAll(r.Body)
	json.Unmarshal(reqBody, &inputAccount)

	if !exists { // Check If account Details Does Not Exist in Map
		if r.Method == "POST" { // If New account is Being Created
			// Insert Into DB (accountValue Will Be Randomly Generated in the Console Application)
			_, err := db.Exec("INSERT INTO Account (AccountID, FirstName, LastName, Email, Password) values(?, ?, ?, ?, ?)", accountValue, inputAccount.FirstName, inputAccount.LastName, inputAccount.Email, inputAccount.Password)
			if err != nil {
				w.WriteHeader(http.StatusInternalServerError)
			}

			// Insert Into Map
			account_list[accountValue] = inputAccount

			// Write StatusAccepted Header
			w.WriteHeader(http.StatusAccepted)
			fmt.Fprintf(w, "The account Profile "+inputAccount.FirstName+" "+inputAccount.LastName+") Has Been Created!")

		} else if r.Method == "PUT" { // If account is Being Updated but Not Found in DB
			// Missing Profile ID Error (Cannot Update a Missing Profile)
			w.WriteHeader(http.StatusNotFound)
			fmt.Fprintf(w, "Error! Account Missing. Please Contact Our Staff at 91234567.")

		} else if r.Method == "DELETE" {
			w.WriteHeader(http.StatusNotFound)
			fmt.Fprintf(w, "Error! Account Missing. Please Contact Our Staff at 91234567.")

		} else if r.Method == "GET" {
			w.WriteHeader(http.StatusNotFound)
			fmt.Fprintf(w, "Error! Account Missing. Please Contact Our Staff at 91234567.")
		}

	} else if exists { // Check If account Details Exists in DB
		if r.Method == "GET" { // If account Data is Being Called
			// Print the specified account details retrieved from the map
			data, _ := json.Marshal(accountDetails)
			w.WriteHeader(http.StatusAccepted)
			fmt.Fprintf(w, "%s\n", data)

		} else if r.Method == "POST" { // If New account is Being Created but ID already exists in the DB
			// Existing Profile Error
			w.WriteHeader(http.StatusConflict)
			fmt.Fprintf(w, "Error! Your Mobile Number or Identification Number Is Already in Use. Please Contact Our Staff at 91234567.")

		} else if r.Method == "PUT" { // If account is Being Updated
			// Update the DB
			_, err := db.Exec("UPDATE Account SET FirstName=?, LastName=?, Email=?, Password=? WHERE AccountID=?", inputAccount.FirstName, inputAccount.LastName, inputAccount.Email, inputAccount.Password, accountValue)
			if err != nil {
				w.WriteHeader(http.StatusInternalServerError)
			}
			// Update Map
			account_list[accountValue] = inputAccount

			w.WriteHeader(http.StatusAccepted)
			fmt.Fprintf(w, "Profile Update Successful!")

		} else if r.Method == "DELETE" {
			_, err := db.Exec("DELETE FROM Account WHERE AccountID = ?", accountValue)
			if err != nil {
				w.WriteHeader(http.StatusInternalServerError)
			}

			// Update Map
			delete(account_list, accountValue)

			w.WriteHeader(http.StatusAccepted)
		}

	} else { // Error Validation
		w.WriteHeader(http.StatusNotFound) // Error 404
		// account ID Does Not Exist
		fmt.Fprintf(w, "Oops! You seem to have encountered an error. Please Contact Our Staff at 91234567.")
	}
}

func passwordUpdate(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-type", "application/json")

	db, err := sql.Open("mysql", dbConnString)
	if err != nil {
		db.Close()
		w.WriteHeader(http.StatusInternalServerError)
	}
	defer db.Close()

	// Retrieve the List of accounts in DB & Update Map
	RetreiveAccounts(db)

	// Get Params & Check if account Exists
	params := mux.Vars(r)
	// Retrieves the accountid specified in the API Endpoint which will be used to either Get, Post or Put.
	accountValue = params["accountid"]
	newPass := params["password"]

	// Check if account ID in accoountValue Exists in Map
	inputAccount, exists := account_list[accountValue]

	if exists {
		// Update the DB
		_, err := db.Exec("UPDATE Account SET FirstName=?, LastName=?, Email=?, Password=? WHERE accountID=?", inputAccount.FirstName, inputAccount.LastName, inputAccount.Email, newPass, accountValue)
		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
		}
		// Update Map
		account_list[accountValue] = inputAccount

		w.WriteHeader(http.StatusAccepted)
		fmt.Fprintf(w, "Profile Update Successful!")
	}
}

// This Function Updates the Display Map (Account_list) with the Account Data in the DB (Used in Letting user choose which Account to login as)
func RetreiveAccounts(db *sql.DB) {
	// SQL Query to Retrieve all Account Data
	results, err := db.Query("SELECT * FROM Account")
	if err != nil {
		db.Close()
	}
	for results.Next() { // Scan through each Account Record from the DB Query to add to a Account Struct
		var a Account
		var accountID string
		err = results.Scan(&accountID, &a.FirstName, &a.LastName, &a.Email, &a.Password)
		if err != nil {
			db.Close()
		}

		// Update Account List Map with Accounts
		account_list[accountID] = a
	}
}
