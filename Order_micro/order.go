package main

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"

	// "os"
	"strconv"
	"strings"
	"time"

	_ "github.com/go-sql-driver/mysql"

	"github.com/gorilla/mux"
	"github.com/joho/godotenv"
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
	ItemDescription string   `json:"ItemDescription"`
	Price           float32  `json:"Price"`
	UpsizeOption    bool     `json:"UpsizeOption"`
	UpsizePrice     *float32 `json:"UpsizePrice"`
}
type Order struct {
	OrderID      int         `json:"OrderID"`
	MerchantID   int         `json:"MerchantID"`
	MerchantName string      `json:"MerchantName"`
	OrderStatus  string      `json:"OrderStatus"`
	StudentID    string      `json:"StudentID"`
	TotalAmount  float32     `json:"TotalAmount"`
	OrderTime    time.Time   `json:"OrderTime"`
	Items        []OrderItem `json:"OrderItem"`
}
type OrderItem struct {
	ItemDescription string  `json:"ItemDescription"`
	UpsizeOption    bool    `json:"UpsizeOption"`
	Quantity        int     `json:"Quantity"`
	ItemAmount      float32 `json:"ItemAmount"`
}

var orderStatus_List = [...]string{"CONFIRMED", "PREPARING", "READY FOR COLLECTION", "COLLECTED"} //constant status array
//db connection string

var dbConnString string


func main() {
	envErr := godotenv.Load("order.env")
	if (envErr != nil){
		log.Fatalln("Could not load .env file")
	}
	dbConnString = fmt.Sprintf(`%s:%s@tcp(%v:%v)/%s?parseTime=true`,os.Getenv("MYSQL_USER"),os.Getenv("MYSQL_PASSWORD"),os.Getenv("MYSQL_HOST"),os.Getenv("MYSQL_PORT"),os.Getenv("MYSQL_DATABASE"))
	fmt.Println("HERE",dbConnString)
	router := mux.NewRouter()
	router.HandleFunc("/test", test).Methods("GET", http.MethodOptions)
	router.HandleFunc("/order/merchant", manageMerchant).Methods("GET", "POST", http.MethodOptions)
	router.HandleFunc("/order/merchant/menu", manageMenuItems).Methods("GET", "POST", "PUT", http.MethodOptions)
	router.HandleFunc("/order/info", manageOrder).Methods("GET", "POST", "PUT", http.MethodOptions)
	router.HandleFunc("/order/status", manageOrderStatus).Methods("GET", "PUT", http.MethodOptions)
	router.HandleFunc("/order/history/{studentId}", getOrderHistory).Methods("GET", http.MethodOptions)
	fmt.Println("Ordering Microservice listening on port 5884...")
	log.Fatal(http.ListenAndServe(":5884", router))
}
func test(w http.ResponseWriter, r *http.Request){
	fmt.Fprintf(w,"%v",bytes.NewBufferString("Hello testing!"))
}
//var dbConnString = fmt.Sprintf(`%s:%s@tcp(%v:%v)/%s?parseTime=true`,"user", "xpal_db", "35.247.143.176", "3306", "order_db")

// API callback functions
// Administrative features

// merchant API function
func manageMerchant(w http.ResponseWriter, r *http.Request) {
	//initialise database variable
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Access-Control-Allow-Origin", "*")
	var newMerchantData Merchant

	if r.Method == http.MethodPost {
		postBody, _ := io.ReadAll(r.Body)
		json.Unmarshal(postBody, &newMerchantData)
		fmt.Println(newMerchantData)
		if order_db, err := sql.Open("mysql", dbConnString); err == nil {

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
			defer order_db.Close()
		}

	} else if r.Method == http.MethodGet {
		fmt.Printf("%T %T",os.Getenv("MYSQL_USER"),
		os.Getenv("MYSQL_PASSWORD"))
		var resBody map[string][]Merchant = map[string][]Merchant{}
		if order_db, err := sql.Open("mysql", dbConnString); err == nil {

			merchantList := getMerchants(order_db)
			if len(merchantList) > 0 {
				resBody["Available Merchants"] = merchantList
				output, _ := json.Marshal(resBody)
				w.WriteHeader(http.StatusOK)
				fmt.Fprintf(w, "%v", bytes.NewBuffer(output))

			} else {
				output, _ := json.Marshal(map[string]string{"Error": "No Merchants Found"})
				w.WriteHeader(http.StatusNotFound)
				fmt.Fprintf(w, "%v", bytes.NewBuffer(output))

			}
			defer order_db.Close()
		}
	} else {
		w.WriteHeader(http.StatusMethodNotAllowed)
	}
}

// MenuItems API function
func manageMenuItems(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Access-Control-Allow-Origin", "*")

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
			if order_db, err := sql.Open("mysql", dbConnString); err == nil {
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
				defer order_db.Close()
			}

		} else if r.Method == "GET" { //get all items sold by merchant
			fmt.Println(dbConnString)

			if order_db, err := sql.Open("mysql", dbConnString); err == nil {
				if found, merchant := merchantExists(*order_db, 0, merchantName); found {
					itemList := getMenuItems(*order_db, merchant.MerchantID)
					if len(itemList) > 0 {
						output, _ := json.Marshal(map[string][]MenuItem{"Items": itemList})

						w.WriteHeader(http.StatusOK)
						fmt.Fprintf(w, "%v", bytes.NewBuffer(output))
					} else {
						output, _ := json.Marshal(map[string]string{"Error": "This merchant has no items"})

						w.WriteHeader(http.StatusNotFound)
						fmt.Fprintf(w, "%v", bytes.NewBuffer(output))
					}
				} else { //merchant not found
					w.WriteHeader(http.StatusNotFound)
					output, _ := json.Marshal(map[string]string{"Error": "Merchant Name not found"})
					fmt.Fprintf(w, "%s", bytes.NewBuffer(output))

				}
				defer order_db.Close()
			}
		} else {
			w.WriteHeader(http.StatusMethodNotAllowed)
		}

	}
}

// Order API function

func manageOrder(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Access-Control-Allow-Origin", "*")

	queryString := r.URL.Query()
	merchantName := queryString.Get("merchantName")
	studentID := queryString.Get("studentId")

	if r.Method == http.MethodPost { // create new order
		var newOrderList map[string]map[string][]OrderItem

		reqBody, _ := io.ReadAll(r.Body)
		json.Unmarshal(reqBody, &newOrderList)

		orderTime := time.Now() //log time of request as the Time of order

		itemList := newOrderList["New Order"]["Items"]
		newOrder := Order{MerchantName: merchantName, StudentID: studentID, OrderStatus: orderStatus_List[0], OrderTime: orderTime, TotalAmount: computeOrderTotal(itemList)} // orderStatus_List[0] refers to CONFIRMED status
		if order_db, err := sql.Open("mysql", dbConnString); err == nil {
			if success, orderID := generateNewOrder(*order_db, newOrder, itemList); success {
				resBody := map[string]int{"New Order ID": orderID}
				output, _ := json.Marshal(resBody)
				w.WriteHeader(http.StatusCreated)
				fmt.Fprintf(w, "%v", bytes.NewBuffer(output))
			} else {
				w.WriteHeader(http.StatusInternalServerError)
			}
			defer order_db.Close()
		}
	} else if r.Method == http.MethodGet { // 1. merchant can receive latest orders
		if order_db, err := sql.Open("mysql", dbConnString); err == nil {

			//Merchant
			orderList := getOrderInfo(*order_db, merchantName, "", "LATEST_FOR_MERCHANT")
			switch len(orderList) {
			case 0:
				w.WriteHeader(http.StatusNoContent)
				fmt.Fprintf(w, "%s", bytes.NewBufferString("No Incoming Orders. Please wait"))
			default:
				resBody := map[string][]Order{"Incoming Orders": orderList}
				out, _ := json.Marshal(resBody)
				w.WriteHeader(http.StatusOK)
				fmt.Fprintf(w, "%v", bytes.NewBuffer(out))
			}
			defer order_db.Close()
		}
	} else if r.Method == http.MethodPut || r.Method == http.MethodOptions {
		orderID, _ := strconv.Atoi(queryString.Get("orderId"))

		orderStatusId, _ := strconv.Atoi(queryString.Get("orderStatus"))
		if order_db, err := sql.Open("mysql", dbConnString); err == nil && orderExists(order_db, orderID) {
			orderCompleted := completeOrder(*order_db, orderID, studentID)

			if orderCompleted {
				w.WriteHeader(http.StatusOK)
				output, _ := json.Marshal(map[string]map[int]string{"Order Status": {orderID: orderStatus_List[orderStatusId]}})
				fmt.Fprintf(w, "%v", bytes.NewBuffer(output))
			} else {
				w.WriteHeader(http.StatusInternalServerError)
				output, _ := json.Marshal(map[string]string{"Error": "Unable to complete Order ID: " + fmt.Sprint(orderID) + ",please provide a valid StudentID or orderStatus value."})
				fmt.Fprintf(w, "%v", bytes.NewBuffer(output))
			}
			defer order_db.Close()
		} else {
			w.WriteHeader(http.StatusNotFound)
			output, _ := json.Marshal(map[string]string{"Error": "Order Not Found, please provide a valid orderId"})
			fmt.Fprintf(w, "%v", bytes.NewBuffer(output))

		}
	} else {
		w.WriteHeader(http.StatusMethodNotAllowed)
	}
}
func manageOrderStatus(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Access-Control-Allow-Origin", "*")

	if r.Method == http.MethodPut || r.Method == http.MethodOptions { // prepare order OR complete order | indexes: 1==> 'PREPARING', 2==>'READY FOR COLLECTION' 3 ==> 'COLLECTED'

		queryString := r.URL.Query()
		orderStatusId, _ := strconv.Atoi(queryString.Get("orderStatus"))
		orderID, _ := strconv.Atoi(queryString.Get("OrderId"))
		merchantID, _ := strconv.Atoi(queryString.Get("MerchantId"))
		if order_db, err := sql.Open("mysql", dbConnString); err == nil && orderExists(order_db, orderID) {

			if updateSuccessful := updateOrderStatus(*order_db, orderID, merchantID, orderStatus_List[orderStatusId]); updateSuccessful && orderStatusId < 3 { //check orderStatusId index within range of recognised status in array
				w.WriteHeader(http.StatusNoContent)

				output, _ := json.Marshal(map[string]string{"Order Status": orderStatus_List[orderStatusId]})
				fmt.Fprintf(w, "%v", bytes.NewBuffer(output))

			} else { //invalid query string parameters
				w.WriteHeader(http.StatusInternalServerError)
				output, _ := json.Marshal(map[string]string{"Error": "Internal Processing Error. Please input a valid order status, OrderID or a MerchantID"})
				fmt.Fprintf(w, "%v", bytes.NewBuffer(output))
			}

			defer order_db.Close()
		} else if !orderExists(order_db, orderID) { //invalid order ID
			w.WriteHeader(http.StatusNotFound)
			output, _ := json.Marshal(map[string]string{"Error": "Order ID " + queryString.Get("OrderId") + " Not Found"})
			fmt.Fprintf(w, "%v", bytes.NewBuffer(output))

		}

		//}else if(r.Method == http.MethodGet){}
	} else {
		w.WriteHeader(http.StatusMethodNotAllowed)
	}
}

func getOrderHistory(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Access-Control-Allow-Origin", "*")

	if r.Method == http.MethodGet {
		studentId := mux.Vars(r)["studentId"]

		if order_db, err := sql.Open("mysql", dbConnString); err == nil {

			if orderList := getOrderInfo(*order_db, "", studentId, "HISTORY_FOR_STUDENT"); len(orderList) > 0 {
				resBody, _ := json.Marshal(map[string][]Order{"Order History": orderList})
				w.WriteHeader(http.StatusOK)
				fmt.Fprintf(w, "%v", bytes.NewBuffer(resBody))
			} else {
				resBody, _ := json.Marshal(map[string]string{"Error": "No orders found"})
				w.WriteHeader(http.StatusNotFound)
				fmt.Fprintf(w, "%v", bytes.NewBuffer(resBody))
			}
			defer order_db.Close()
		}
	} else {
		w.WriteHeader(http.StatusMethodNotAllowed)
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

func computeOrderTotal(itemList []OrderItem) float32 { //total order computation is done at server-side to prevent fraudulent payment exploitation
	var totalAmount float32
	for _, item := range itemList {
		totalAmount += item.ItemAmount
	}
	return totalAmount
}

//database functions

func insertNewMerchant(order_db sql.DB, merchant Merchant) (bool, int) {
	var (
		inserted bool
	)
	order_db.Exec("USE order_db;")
	results, err := order_db.Exec("INSERT INTO Merchant (MerchantName,HalalStatus,Cuisine,MerchantLocation) VALUES (?,?,?,?)", merchant.MerchantName, merchant.HalalStatus, merchant.Cuisine, merchant.MerchantLocation)
	if err != nil {
		log.Fatalf("Database Error: %v", err.Error())
	} else {

		newMerchantId, _ := results.LastInsertId()
		inserted = true
		return inserted, int(newMerchantId)
	}
	return inserted, 0
}
func getMerchants(order_db *sql.DB) []Merchant {
	var merchantList []Merchant
	order_db.Exec("USE order_db;")
	results, err := order_db.Query("SELECT MerchantName, HalalStatus, Cuisine, MerchantLocation FROM Merchant")
	if err != nil {
		log.Fatalf("Database Error: %v", err.Error())
	}
	for results.Next() {
		var merchant Merchant
		err1 := results.Scan(&merchant.MerchantName, &merchant.HalalStatus, &merchant.Cuisine, &merchant.MerchantLocation)
		if err1 != nil {
			log.Fatalf("Database Error: %v", err1.Error())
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
	order_db.Exec("USE order_db;")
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
	order_db.Exec("USE order_db;")
	results = order_db.QueryRow("SELECT ItemDescription FROM MenuItem WHERE ItemDescription LIKE ?", "%"+itemName+"%")
	results.Scan(&item.ItemDescription)
	if item.ItemDescription != "" {
		itemFound = true
	}
	return itemFound
}
func orderExists(order_db *sql.DB, orderID int) bool {
	var (
		orderFound bool
		id         int
	)
	order_db.Exec("USE order_db;")
	results := order_db.QueryRow("SELECT OrderID FROM Orders WHERE OrderID = ?", orderID)
	results.Scan(&id)
	if id == orderID { //confirm order was found
		orderFound = true
	}
	return orderFound
}
func getMenuItems(order_db sql.DB, MerchantID int) []MenuItem {
	var (
		itemList []MenuItem = []MenuItem{}
		item     MenuItem
	)
	order_db.Exec("USE order_db;")
	results, err := order_db.Query("SELECT ItemDescription, Price, UpsizeOption, UpsizePrice FROM MenuItem WHERE MerchantID = ?", MerchantID)
	if err != nil {
		log.Fatalf("Database Error: %v", err.Error())
	}
	for results.Next() {
		err1 := results.Scan(&item.ItemDescription, &item.Price, &item.UpsizeOption, &item.UpsizePrice)
		if err1 != nil {
			log.Fatalf("Database Error: %v", err1.Error())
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
	order_db.Exec("USE order_db;")
	for _, item := range itemList {
		results, err := order_db.Exec("INSERT INTO MenuItem(ItemDescription,Price,UpsizeOption,UpsizePrice,MerchantID) VALUES(?,?,?,?,?)", item.ItemDescription, item.Price, item.UpsizeOption, item.UpsizePrice, merchantId)
		if err != nil {
			log.Fatalf("Database Error: %v", err.Error())
		}
		if rows, _ := results.RowsAffected(); rows > 0 {
			success = true
			itemsUpdated += int(rows)
		}
	}
	return success, itemsUpdated
}

func generateNewOrder(order_db sql.DB, newOrder Order, itemList []OrderItem) (bool, int) {
	var (
		success bool
	)
	order_db.Exec("USE order_db;")
	result, err := order_db.Exec("INSERT INTO Orders(OrderStatus, MerchantID, OrderTime, TotalAmount, StudentId) VALUES(?,(SELECT MerchantID FROM Merchant WHERE MerchantName LIKE ?),?,?,?)", newOrder.OrderStatus, "%"+newOrder.MerchantName+"%", newOrder.OrderTime, newOrder.TotalAmount, newOrder.StudentID)
	if err != nil {
		log.Fatalf("Database Error: %v", err.Error())
	}
	orderId, _ := result.LastInsertId()
	for n, item := range itemList {

		_, err2 := order_db.Exec("INSERT INTO OrderItem(ItemID, OrderID, Quantity, ItemAmount, UpsizeOption) VALUES((SELECT DISTINCT ItemID FROM MenuItem WHERE UPPER(ItemDescription) LIKE ?),?,?,?,?)", "%"+strings.ToUpper(item.ItemDescription)+"%", int(orderId), item.Quantity, item.ItemAmount, item.UpsizeOption)
		if err2 != nil {
			log.Fatalf("Database Error: %v", err2.Error())
		} else if err2 == nil && n == len(itemList)-1 { //check all items are added to order database
			success = true

		}

	}

	return success, int(orderId)
}

func getOrderInfo(order_db sql.DB, merchantName string, studentID string, searchType string) []Order {
	var (
		currentOrder Order
		orderList    []Order
		rawTime_     []uint8 //variable will convert raw byte reprsentation of datetime into Time.time
		query        string
	)
	order_db.Exec("USE order_db;")
	if strings.Contains(searchType, "LATEST_FOR_MERCHANT") {
		query = fmt.Sprintf("SELECT o.OrderID,o.OrderStatus,o.OrderTime, o.TotalAmount,o.StudentId, o.MerchantID,m.ItemDescription,oi.Quantity,oi.ItemAmount,oi.UpsizeOption FROM Orders o INNER JOIN OrderItem oi ON o.OrderID=oi.OrderID INNER JOIN MenuItem m ON oi.ItemID=m.ItemID WHERE UPPER(o.OrderStatus) IN ('CONFIRMED','PREPARING') AND o.MerchantID = (SELECT MerchantID FROM Merchant WHERE UPPER(MerchantName) LIKE '%v') ORDER BY o.OrderTime ASC", "%"+strings.ToUpper(merchantName)+"%")

	} else if strings.Contains(searchType, "HISTORY_FOR_STUDENT") {
		query = fmt.Sprintf("SELECT o.OrderID,o.OrderStatus,o.OrderTime, o.TotalAmount,o.StudentId, mr.MerchantName, m.ItemDescription,oi.Quantity,oi.ItemAmount,oi.UpsizeOption FROM Orders o INNER JOIN OrderItem oi ON o.OrderID=oi.OrderID INNER JOIN MenuItem m ON oi.ItemID=m.ItemID INNER JOIN Merchant mr ON mr.MerchantID = o.MerchantID WHERE UPPER(StudentId) LIKE '%v' ORDER BY o.OrderTime DESC", "%"+strings.ToUpper(studentID)+"%")
	}
	results, dbErr := order_db.Query(query)

	if dbErr != nil {
		log.Fatalf("Database Error: %v", dbErr.Error())
	}
	for results.Next() {
		var (
			o       Order
			oi      OrderItem
			scanErr error
		)
		if strings.Contains(searchType, "LATEST_FOR_MERCHANT") {
			scanErr = results.Scan(&o.OrderID, &o.OrderStatus, &rawTime_, &o.TotalAmount, &o.StudentID, &o.MerchantID, &oi.ItemDescription, &oi.Quantity, &oi.ItemAmount, &oi.UpsizeOption)
		} else if strings.Contains(searchType, "HISTORY_FOR_STUDENT") {
			scanErr = results.Scan(&o.OrderID, &o.OrderStatus, &rawTime_, &o.TotalAmount, &o.StudentID, &o.MerchantName, &oi.ItemDescription, &oi.Quantity, &oi.ItemAmount, &oi.UpsizeOption)

		}
		orderTime, timeErr := time.Parse("2006-01-02 15:04:05", string(rawTime_))
		o.OrderTime = orderTime

		if scanErr != nil {
			log.Fatalf("Database Error: %v", scanErr.Error())
		} else if timeErr != nil {
			log.Fatalf("Database Error: %v", timeErr.Error())
		}

		if o.OrderID == currentOrder.OrderID { // validate the current orderItem belongs to same order as previous orderItem
			orderList[len(orderList)-1].Items = append(orderList[len(orderList)-1].Items, oi)
		} else { // for next orderID
			o.Items = append(o.Items, oi)
			orderList = append(orderList, o)

			currentOrder = orderList[len(orderList)-1] //update the orderList to latest order
		}
	}

	return orderList
}
func updateOrderStatus(order_db sql.DB, orderID int, merchantID int, orderStatus string) bool {
	var updateSuccessful bool
	order_db.Exec("USE order_db;")
	results, err := order_db.Exec("UPDATE Orders SET OrderStatus=? WHERE OrderID = ? AND MerchantID = ?", orderStatus, orderID, merchantID)
	if err != nil {
		log.Fatalf("Database Error: %v", err.Error())
	}
	if rowsUpdated, _ := results.RowsAffected(); rowsUpdated > 0 {
		updateSuccessful = true
	}
	return updateSuccessful
}

func completeOrder(order_db sql.DB, orderID int, studentID string) bool {
	
	order_db.Exec("USE order_db;")
	var orderCompleted bool
	results, err := order_db.Exec("UPDATE Orders SET OrderStatus= 'COLLECTED' WHERE OrderID=? AND UPPER(StudentId) LIKE ?", orderID, "%"+strings.ToUpper(studentID)+"%") //studentID comparison to verify student is the only one to perform this action
	if err != nil {
		log.Fatalf("Database Error: %v", err.Error())
	}
	if rowsUpdated, _ := results.RowsAffected(); rowsUpdated > 0 {
		orderCompleted = true
	}
	return orderCompleted
}
