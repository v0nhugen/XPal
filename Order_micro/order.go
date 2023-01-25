package main

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"strconv"

	"strings"

	_ "github.com/go-sql-driver/mysql"

	"github.com/gorilla/mux"
)

// microservice for ordering Food & Drinks from Food courts
type Merchant struct {
	MerchantID       int
	MerchantName     string `json:"MerchantName"`
	HalalStatus      bool   `json:"HalalStatus"`
	Cuisine          string `json:"Cuisine"`
	MerchantLocation string `json:"MerchantLocation"`
}
type MenuItem struct {
	ItemID          int
	ItemDescription string   `json:"ItemDescription"`
	Price           float32  `json:"Price"`
	UpsizeOption    bool     `json:"UpsizeOption"`
	UpsizePrice     *float32 `json:"UpsizePrice"`
}

func main() {
	router := mux.NewRouter()
	router.HandleFunc("/order/merchant", manageMerchant).Methods("GET", "POST", http.MethodOptions)
	router.HandleFunc("/order/merchant/menu", manageMenuItems).Methods("GET", "POST", "PUT", http.MethodOptions)

	fmt.Println("Ordering Microservice listening on port 5884..")
	log.Fatal(http.ListenAndServe(":5884", router))
}

// API callback functions
// Administrative features
func manageMerchant(w http.ResponseWriter, r *http.Request) {
	//initialise database variable

	var newMerchantData Merchant

	if r.Method == http.MethodPost {
		postBody, _ := io.ReadAll(r.Body)
		json.Unmarshal(postBody, &newMerchantData)
		fmt.Println(newMerchantData)
		if order_db, err := sql.Open("mysql", "user:password@tcp(127.0.0.1:3306)/order_db"); err == nil {

			if invalidData, errorMessage1 := validateMerchantData(newMerchantData); !invalidData { // if valid merchant data fields are provided
				if merchantFound, _ := merchantExists(*order_db, 0, newMerchantData.MerchantName); !merchantFound {
					if inserted, newMerchantId := insertNewMerchant(*order_db, newMerchantData); inserted { //successfully inserted record
						resBody := map[string]int{"New Merchant ID": newMerchantId}
						output, _ := json.Marshal(resBody)

						w.WriteHeader(http.StatusCreated)
						fmt.Fprintf(w, "%v", bytes.NewBuffer(output))

					} else {
						w.WriteHeader(http.StatusInternalServerError)
						errorMessage2, _ := json.Marshal(map[string]string{"Error": "Internal Server Error, Unable to insert Merchant Records"})
						fmt.Fprintf(w, "%v", bytes.NewBuffer(errorMessage2))

					}
				} else { //duplicated merchant record found
					w.WriteHeader(http.StatusConflict)
					errorMessage3, _ := json.Marshal(map[string]string{"Error": "Merchant Record " + newMerchantData.MerchantName + " exists"})
					fmt.Fprintf(w, "%v", bytes.NewBuffer(errorMessage3))
				}

			} else { //invalid data fields
				w.WriteHeader(http.StatusBadRequest)
				fmt.Fprintf(w, "%v", bytes.NewBuffer(errorMessage1))
			}

		}

	} else if r.Method == http.MethodGet {
		var resBody map[string][]Merchant = map[string][]Merchant{}
		if order_db, err := sql.Open("mysql", "user:password@tcp(127.0.0.1:3306)/order_db"); err == nil {
			merchantList := getMerchants(order_db)
			resBody["Available Merchants"] = merchantList
			output, _ := json.Marshal(resBody)
			w.WriteHeader(http.StatusOK)
			fmt.Fprintf(w, "%v", bytes.NewBuffer(output))
		}
	} else {
		w.WriteHeader(http.StatusMethodNotAllowed)
	}
}
func manageMenuItems(w http.ResponseWriter, r *http.Request) {
	merchantName := r.URL.Query().Get("merchantName")
	var itemList []MenuItem = []MenuItem{}
	if merchantName == "" {
		w.WriteHeader(http.StatusBadRequest)
		output, _ := json.Marshal(map[string]string{"Missing Query String Value": "MerchantName"})
		fmt.Fprintf(w, "%s", bytes.NewBuffer(output))
	} else {
		if r.Method == "POST" { // add new items to menu

			postBody, _ := io.ReadAll(r.Body)
			json.Unmarshal(postBody, &itemList)
			if order_db, err := sql.Open("mysql", "user:password@tcp(127.0.0.1:3306)/order_db"); err == nil {
				if found, merchant := merchantExists(*order_db, 0, merchantName); found {
					for _, item := range itemList {
						if itemExists := itemExists(*order_db, item.ItemDescription); itemExists {
							w.WriteHeader(http.StatusConflict)
							output, _ := json.Marshal(map[string]string{"Error": "Existing Item Entry Found. Please try again"})
							fmt.Fprintf(w, "%v", bytes.NewBuffer(output))
							break

						}
					}
					if success, itemsUpdated := insertItems(*order_db, itemList, merchant.MerchantID); success {
						w.WriteHeader(http.StatusCreated)
						output, _ := json.Marshal(map[string]string{"Success": strconv.Itoa(itemsUpdated) + " items added to menu"})
						fmt.Fprintf(w, "%s", bytes.NewBuffer(output))
					} else {
						w.WriteHeader(http.StatusInternalServerError)
						output, _ := json.Marshal(map[string]string{"Error": "Internal Server Error, unable to add items to merchant menu"})
						fmt.Fprintf(w, "%s", bytes.NewBuffer(output))

					}
				}

			}

		} else if r.Method == "GET" { //get all items sold by merchant
			if order_db, err := sql.Open("mysql", "user:password@tcp(127.0.0.1:3306)/order_db"); err == nil {
				if found, merchant := merchantExists(*order_db, 0, merchantName); found {
					itemList := getMenuItems(*order_db, merchant.MerchantID)
					if len(itemList) > 0 {
						output, _ := json.Marshal(map[string][]MenuItem{"Items": itemList})

						w.WriteHeader(http.StatusOK)
						fmt.Fprintf(w, "%v", bytes.NewBuffer(output))
					} else {
						output, _ := json.Marshal(map[string]string{"Error": "This merchant has no items"})

						w.WriteHeader(http.StatusNoContent)
						fmt.Fprintf(w, "%s", bytes.NewBuffer(output))
					}
				} else { //merchant not found
					w.WriteHeader(http.StatusNotFound)
					output, _ := json.Marshal(map[string]string{"Error": "Merchant Name not found"})
					fmt.Fprintf(w, "%s", bytes.NewBuffer(output))

				}

			}
		} else {
			w.WriteHeader(http.StatusMethodNotAllowed)
		}

	}
}

// this function validates the fields of a new merchant listing
func validateMerchantData(merchantData Merchant) (bool, []byte) {
	var locations []string = []string{"MAKAN PLACE", "FOOD CLUB", "MUNCH"}
	var (
		invalidData  bool
		errorMessage []byte
	)
	if merchantData.MerchantName == "" || merchantData.MerchantLocation == "" {
		invalidData = true
		errorMessage, _ = json.Marshal(map[string]string{"Error": "Merchant Name AND/OR Merchant Location data is missing"})

	}
	for _, location := range locations {
		if strings.Contains(location, strings.ToUpper(merchantData.MerchantLocation)) {
			invalidData = false
			break //exit the loop once valid location entry is found
		} else {
			invalidData = true
			errorMessage, _ = json.Marshal(map[string]string{"Error": "Invalid Merchant Location"})
		}

	}
	return invalidData, errorMessage
}

//database functions

func insertNewMerchant(order_db sql.DB, merchant Merchant) (bool, int) {
	var (
		inserted bool
	)

	results, err := order_db.Exec("INSERT INTO Merchant (MerchantName,HalalStatus,Cuisine,MerchantLocation) VALUES (?,?,?,?)", merchant.MerchantName, merchant.HalalStatus, merchant.Cuisine, merchant.MerchantLocation)
	if err != nil {
		log.Fatalln(err.Error())
	} else {

		newMerchantId, _ := results.LastInsertId()
		inserted = true
		return inserted, int(newMerchantId)
	}
	return inserted, 0
}
func getMerchants(order_db *sql.DB) []Merchant {
	var merchantList []Merchant
	results, err := order_db.Query("SELECT MerchantName, HalalStatus, Cuisine, MerchantLocation FROM Merchant")
	if err != nil {
		log.Fatalln(err.Error())
	}
	for results.Next() {
		var merchant Merchant
		err1 := results.Scan(&merchant.MerchantName, &merchant.HalalStatus, &merchant.Cuisine, &merchant.MerchantLocation)
		if err1 != nil {
			log.Fatalln(err1.Error())
		}
		merchantList = append(merchantList, merchant)
	}
	return merchantList
}
func merchantExists(order_db sql.DB, merchantId int, merchantName string) (bool, Merchant) {
	var (
		merchantFound bool
		merchant      Merchant
		results       *sql.Row
	)
	if merchantId > 0 {
		results = order_db.QueryRow("SELECT * FROM Merchant WHERE MerchantID = ? ", merchantId)

	} else if merchantName != "" {
		results = order_db.QueryRow("SELECT * FROM Merchant WHERE LOWER(MerchantName) LIKE ? ", "%"+strings.ToLower(merchantName)+"%")
	}

	// if results.Err() {

	results.Scan(&merchant.MerchantID, &merchant.MerchantName, &merchant.HalalStatus, &merchant.Cuisine, &merchant.MerchantLocation)
	if merchant.MerchantID > 0 { // merchant record exists
		merchantFound = true
	}
	// } else {
	// 	log.Fatalln(results.Err().Error())
	// }
	return merchantFound, merchant
}
func itemExists(order_db sql.DB, itemName string) bool {
	var (
		itemFound bool
		item      MenuItem
		results   *sql.Row
	)

	results = order_db.QueryRow("SELECT ItemID FROM MenuItem WHERE ItemDescription LIKE ?", "%"+itemName+"%")
	results.Scan(&item.ItemID)
	if item.ItemID > 0 {
		itemFound = true
	}
	return itemFound
}
func getMenuItems(order_db sql.DB, MerchantID int) []MenuItem {
	var (
		itemList []MenuItem = []MenuItem{}
		item     MenuItem
	)

	results, err := order_db.Query("SELECT ItemDescription, Price, UpsizeOption, UpsizePrice FROM MenuItem WHERE MerchantID = ?", MerchantID)
	if err != nil {
		log.Fatalln(err.Error())
	}
	for results.Next() {
		err1 := results.Scan(&item.ItemDescription, &item.Price, &item.UpsizeOption, &item.UpsizePrice)
		if err1 != nil {
			log.Fatalln(err1.Error())
		}
		itemList = append(itemList, item)
	}
	return itemList
}
func insertItems(order_db sql.DB, itemList []MenuItem, merchantId int) (bool, int) {
	var (
		success      bool
		itemsUpdated int
	)
	for _, item := range itemList {
		results, err := order_db.Exec("INSERT INTO MenuItem(ItemDescription,Price,UpsizeOption,UpsizePrice,MerchantID) VALUES(?,?,?,?,?)", item.ItemDescription, item.Price, item.UpsizeOption, item.UpsizePrice, merchantId)
		if err != nil {
			log.Fatalln(err.Error())
		}
		if rows, _ := results.RowsAffected(); rows > 0 {
			success = true
			itemsUpdated += int(rows)
		}
	}
	return success, itemsUpdated
}
