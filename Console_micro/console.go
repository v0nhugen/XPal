package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"io/ioutil"
	"log"
	"net/http"
	"os"
	"strconv"
	"strings"
	"syscall"

	"golang.org/x/term"
)

type Account struct { //Uppecase to make Struct Public
	FirstName string `json:"FirstName"`
	LastName  string `json:"LastName"`
	Email     string `json:"Email"`
	Password  string `json:"Password"`
}

var (
	accountAPI   = "http://localhost:3042"
	account_list map[string]map[string]Account
)

func main() {
main:
	for {
		// Print Console Options
		fmt.Print("\n")
		fmt.Println(strings.Repeat("=", 10))
		fmt.Println("XPAL - Empowering Student Success")
		fmt.Println(strings.Repeat("=", 10),
			"\n [1] Login\n",
			"[2] Create an Account\n",
			"[3] Reset Password\n",
			"[9] Quit")

		// Read User Input into outerOption
		reader := bufio.NewReader(os.Stdin)
		fmt.Print("\nEnter Selection: ")
		userInput, _ := reader.ReadString('\n')
		outerOption, _ := strconv.Atoi(strings.TrimSpace(userInput))

		// Option Actions
		switch outerOption {
		case 1:
			Login()

		case 2:
			Create()

		case 3:
			ResetPassword()

		case 9:
			break main

		default: // If Any Other Key Was Pressed
			fmt.Println("\n~~ Invalid Input ~~")
		}
	}
}

func Login() {
login:
	for {
		fmt.Print("\n")
		fmt.Println(strings.Repeat("=", 10))
		fmt.Println("XPAL Login")
		fmt.Println(strings.Repeat("=", 10))

		// Prompt User for Login Credentials
		reader := bufio.NewReader(os.Stdin)
		fmt.Print(" Enter UserID: ")
		inputtedUserID, _ := reader.ReadString('\n')
		inputtedUserID = strings.ToUpper(strings.TrimSpace(inputtedUserID))
		fmt.Print(" Enter Password: ")
		hiddenPass, err := term.ReadPassword(int(syscall.Stdin))
		if err != nil {
			os.Exit(1)
		}
		inputtedPassword := string(hiddenPass)
		fmt.Print("\n")

		// Retrive All Account Data
		resp, err := http.Get(accountAPI + "/api/v1/account")
		if err != nil {
			fmt.Println("Error! The Program Was Unable to Retrieve the Account Data. Do Try Again!")
			break login
		}
		body, err := ioutil.ReadAll(resp.Body)
		if err != nil {
			log.Fatalln(err)
		}
		json.Unmarshal([]byte(body), &account_list)

		// Check If Program Retrieved Account List with No Records
		if len(account_list) != 0 {
			logInAccount, exists := account_list["Accounts"][inputtedUserID]
			if exists && inputtedPassword == logInAccount.Password {
				// Enter Portal w/ Details
				fmt.Print("\n")
				Portal(inputtedUserID, logInAccount)
				break login

			} else if exists && inputtedPassword != logInAccount.Password {
				fmt.Println("\nIncorrect Password For (" + inputtedUserID + ")! Press Any Key to Try Again...")
				fmt.Scanln() // Wait for Keypress
				continue

			} else if !exists {
				fmt.Println("\nAccount Does Not Exist! Press Any Key to Try Again...")
				fmt.Scanln() // Wait for Keypress
				continue

			} else {
				fmt.Println("\nThere was an Error! Please Contact Our Staff. Press Any Key to Try Again...")
				fmt.Scanln() // Wait for Keypress
				break login
			}

		} else {
			fmt.Println("\nThere are Currently No Accounts! Do Create an Account or Contact Support.")
			break login
		}
	}
}

func Portal(aId string, a Account) {
portal:
	for {
		fmt.Println(strings.Repeat("=", 10))
		fmt.Println("XPAL Portal")
		fmt.Println(strings.Repeat("=", 10))
		// Hidden ADMIN Options
		if aId == "ADMIN" {
			fmt.Println(" [0] Admin Features")
		}
		fmt.Println(" [1] Account Details")
		fmt.Println(" [2] Make Payment")
		fmt.Println(" [3] Facility Booking")
		fmt.Println(" [4] Order Food")
		fmt.Println(" [5] Academic Profile")
		fmt.Println(" [6] View Timetable")
		fmt.Println(" [9] Logout")
		// Read User Input into outerOption
		reader := bufio.NewReader(os.Stdin)
		fmt.Print("\nEnter Selection: ")
		userInput, _ := reader.ReadString('\n')
		portalOption, _ := strconv.Atoi(strings.TrimSpace(userInput))

		// Option Actions
		switch portalOption {
		case 0:
			if aId != "ADMIN" {
				fmt.Println("~~ Invalid Input ~~")
			} else {
				AdminFeatures()
			}

		case 1:
			AccountFeatures(aId, a)

		case 2:
			PaymentFeatures(aId, a)

		case 3:
			FacilityFeatures(aId, a)

		case 4:
			OrderingFeatures(aId, a)

		case 5:
			AcademicFeatures(aId, a)

		case 6:
			AcademicFeatures(aId, a)

		case 9:
			break portal

		default: // If Any Other Key Was Pressed
			fmt.Println("~~ Invalid Input ~~")
		}
	}
}

// Keane
func AccountFeatures(aId string, a Account) {
account:
	for {
		fmt.Print("\n")
		fmt.Println(strings.Repeat("=", 10))
		fmt.Println("XPAL Portal - Account Features")
		fmt.Println(strings.Repeat("=", 10))
		fmt.Println(" [1] View Account Details")
		fmt.Println(" [2] Edit Account Details")
		fmt.Println(" [9] Back")
		// Read User Input
		reader := bufio.NewReader(os.Stdin)
		fmt.Print("\nEnter Selection: ")
		userInput, _ := reader.ReadString('\n')
		accountOption, _ := strconv.Atoi(strings.TrimSpace(userInput))
		fmt.Print("\n")

		// Option Actions
		switch accountOption {
		case 1:
			fmt.Print("\n")
			fmt.Println(strings.Repeat("=", 10))
			fmt.Println("XPAL Portal - View Account Details")
			fmt.Println(strings.Repeat("=", 10))

			fmt.Print("\nAccount ID: " + aId)
			fmt.Print("\nFirst Name: " + a.FirstName)
			fmt.Print("\nLast Name: " + a.LastName)
			fmt.Print("\nEmail: " + a.Email)

			// Wait for Keypress
			fmt.Println("\n\nPress Any Key to Continue...")
			fmt.Scanln()

		case 2:
		edit:
			for {
				fmt.Println(strings.Repeat("=", 10))
				fmt.Println("XPAL Portal - Edit Account Details")
				fmt.Println(strings.Repeat("=", 10))

				// Account First Name
				fmt.Print(" Enter New First Name: ")
				inputString, _ := reader.ReadString('\n')
				a.FirstName = strings.TrimSpace(inputString)

				// Account Last Name
				fmt.Print(" Enter New Last Name: ")
				inputString, _ = reader.ReadString('\n')
				a.LastName = strings.TrimSpace(inputString)

				// Account Email
				fmt.Print(" Enter New Email: ")
				inputString, _ = reader.ReadString('\n')
				a.Email = strings.TrimSpace(inputString)

				// Convert the Account Details into JSON
				jsonBody, _ := json.Marshal(a)

				client := &http.Client{}
				if req, err := http.NewRequest("PUT", accountAPI+"/api/v1/account/"+aId, bytes.NewBuffer(jsonBody)); err == nil {
					if _, err := client.Do(req); err == nil {
						fmt.Print("\n[Account ", a.FirstName+" "+a.LastName, " Updated Successfully!]\n")
						break edit
					} else {
						fmt.Println("\nError! Your Account Details Could Not Be Changed. Please Try Again.")
						break edit
					}
				}
			}

		case 9:
			break account

		default: // If Any Other Key Was Pressed
			fmt.Print("\n~~ Invalid Input ~~\n")

		}
	}
}

// Wai Keat
func PaymentFeatures(aId string, a Account) {
payment:
	for {
		fmt.Print("\n")
		fmt.Println(strings.Repeat("=", 10))
		fmt.Println("XPAL Portal - Payment Features")
		fmt.Println(strings.Repeat("=", 10))
		fmt.Println(" [1] x")
		fmt.Println(" [2] x")
		fmt.Println(" [9] Back")

		// Read User Input
		reader := bufio.NewReader(os.Stdin)
		fmt.Print("\nEnter Selection: ")
		userInput, _ := reader.ReadString('\n')
		paymentOption, _ := strconv.Atoi(strings.TrimSpace(userInput))
		fmt.Print("\n")

		// Option Actions
		switch paymentOption {
		case 1:

		case 2:

		case 9:
			break payment

		default: // If Any Other Key Was Pressed
			fmt.Print("\n~~ Invalid Input ~~\n")

		}
	}
}

// Marcus
func FacilityFeatures(aId string, a Account) {
facility:
	for {
		fmt.Print("\n")
		fmt.Println(strings.Repeat("=", 10))
		fmt.Println("XPAL Portal - Facility Features")
		fmt.Println(strings.Repeat("=", 10))
		fmt.Println(" [1] x")
		fmt.Println(" [2] x")
		fmt.Println(" [9] Back")

		// Read User Input
		reader := bufio.NewReader(os.Stdin)
		fmt.Print("\nEnter Selection: ")
		userInput, _ := reader.ReadString('\n')
		facilityOption, _ := strconv.Atoi(strings.TrimSpace(userInput))
		fmt.Print("\n")

		// Option Actions
		switch facilityOption {
		case 1:

		case 2:

		case 9:
			break facility

		default: // If Any Other Key Was Pressed
			fmt.Print("\n~~ Invalid Input ~~\n")

		}
	}
}

// Mahshuk
func OrderingFeatures(aId string, a Account) {
order:
	for {
		fmt.Print("\n")
		fmt.Println(strings.Repeat("=", 10))
		fmt.Println("XPAL Portal - Ordering Features")
		fmt.Println(strings.Repeat("=", 10))
		fmt.Println(" [1] x")
		fmt.Println(" [2] x")
		fmt.Println(" [9] Back")

		// Read User Input
		reader := bufio.NewReader(os.Stdin)
		fmt.Print("\nEnter Selection: ")
		userInput, _ := reader.ReadString('\n')
		orderingOption, _ := strconv.Atoi(strings.TrimSpace(userInput))
		fmt.Print("\n")

		// Option Actions
		switch orderingOption {
		case 1:

		case 2:

		case 9:
			break order

		default: // If Any Other Key Was Pressed
			fmt.Print("\n~~ Invalid Input ~~\n")

		}
	}
}

// Boon Chong
func AcademicFeatures(aId string, a Account) {
academic:
	for {
		fmt.Print("\n")
		fmt.Println(strings.Repeat("=", 10))
		fmt.Println("XPAL Portal - Academic Features")
		fmt.Println(strings.Repeat("=", 10))
		fmt.Println(" [1] x")
		fmt.Println(" [2] x")
		fmt.Println(" [9] Back")

		// Read User Input
		reader := bufio.NewReader(os.Stdin)
		fmt.Print("\nEnter Selection: ")
		userInput, _ := reader.ReadString('\n')
		academicOption, _ := strconv.Atoi(strings.TrimSpace(userInput))
		fmt.Print("\n")

		// Option Actions
		switch academicOption {
		case 1:

		case 2:

		case 9:
			break academic

		default: // If Any Other Key Was Pressed
			fmt.Print("\n~~ Invalid Input ~~\n")

		}
	}
}

// Louwen
func TimetableFeatures(aId string, a Account) {
timetable:
	for {
		fmt.Print("\n")
		fmt.Println(strings.Repeat("=", 10))
		fmt.Println("XPAL Portal - Timetable Features")
		fmt.Println(strings.Repeat("=", 10))
		fmt.Println(" [1] x")
		fmt.Println(" [2] x")
		fmt.Println(" [9] Back")

		// Read User Input
		reader := bufio.NewReader(os.Stdin)
		fmt.Print("\nEnter Selection: ")
		userInput, _ := reader.ReadString('\n')
		timetableOption, _ := strconv.Atoi(strings.TrimSpace(userInput))
		fmt.Print("\n")

		// Option Actions
		switch timetableOption {
		case 1:

		case 2:

		case 9:
			break timetable

		default: // If Any Other Key Was Pressed
			fmt.Print("\n~~ Invalid Input ~~\n")
		}
	}
}

func AdminFeatures() {
admin:
	for {
		fmt.Print("\n")
		fmt.Println(strings.Repeat("=", 10))
		fmt.Println("XPAL Portal - Admin Features")
		fmt.Println(strings.Repeat("=", 10))
		fmt.Println(" [1] Delete Account")
		fmt.Println(" [2] x")
		fmt.Println(" [9] Back")
		// Read User Input
		reader := bufio.NewReader(os.Stdin)
		fmt.Print("\nEnter Selection: ")
		userInput, _ := reader.ReadString('\n')
		adminOption, _ := strconv.Atoi(strings.TrimSpace(userInput))
		fmt.Print("\n")

		// Option Actions
		switch adminOption {
		case 1:
			// Retrive All Account Data
			resp, err := http.Get(accountAPI + "/api/v1/account")
			if err != nil {
				fmt.Println("Error! The Program Was Unable to Retrieve the Account Data. Do Try Again!")
				continue
			}
			body, err := ioutil.ReadAll(resp.Body)
			if err != nil {
				log.Fatalln(err)
			}
			json.Unmarshal([]byte(body), &account_list)

			// Check If Program Retrieved Account List with No Records
			if len(account_list) != 0 {
				// Prompt Admin for Account Selection
				fmt.Println(strings.Repeat("=", 10))
				fmt.Println("Which Account Would You Like to Delete?")
				fmt.Println(strings.Repeat("=", 10))
				// Create Numeric ID Map
				idMap := map[string]string{}
				count := 1

				// Print Account Options
				for key, element := range account_list["Accounts"] {
					if key != "ADMIN" {
						countString := strconv.Itoa(count)
						idMap[countString] = key
						fmt.Println(" [" + countString + "] " + element.FirstName + " " + element.LastName + " [" + key + "]")
						count += 1
					}
				}
				countString := strconv.Itoa(count)
				fmt.Println(" [" + countString + "] Back")

				// Read User Input & Retrieve Account Details
				reader := bufio.NewReader(os.Stdin)
				fmt.Print("\nEnter Selection: ")
				userNumber, _ := reader.ReadString('\n')
				userNumber = strings.TrimSpace(userNumber)
				userID := idMap[userNumber]

				// Check if Account is in DB
				selectedAccount, exists := account_list["Accounts"][userID]
				if userNumber == countString {
					continue
				} else if !exists {
					fmt.Println("\nSorry, the Account Does Not Exist. Press Any Key to Try Again...")
					fmt.Scanln() // Wait for Keypress
					continue

				} else {
					client := &http.Client{}
					if req, err := http.NewRequest("DELETE", accountAPI+"/api/v1/account/"+userID, nil); err == nil {
						if _, err := client.Do(req); err == nil {
							fmt.Print("\n[Account ", selectedAccount.FirstName+" "+selectedAccount.LastName, " Deleted Successfully!]\n")
							continue
						}
					}
				}

			} else { // If Map is Empty (Should Not Happen)
				fmt.Println("\nThere was an Error! Please Contact Our Staff. Press Any Key to Try Again...")
				fmt.Scanln() // Wait for Keypress
				continue
			}

		case 2:

		case 9:
			break admin

		default: // If Any Other Key Was Pressed
			fmt.Println("~~ Invalid Input ~~")
		}
	}
}

func Create() {
create:
	for {
		fmt.Print("\n")
		fmt.Println(strings.Repeat("=", 10))
		fmt.Println("XPAL Signup")
		fmt.Println(strings.Repeat("=", 10))

		newAccount := Account{}

		// Account ID
		reader := bufio.NewReader(os.Stdin)
		fmt.Print(" Enter UserID: ")
		inputtedUserID, _ := reader.ReadString('\n')
		inputtedUserID = strings.ToUpper(strings.TrimSpace(inputtedUserID))

		// Account Password
		fmt.Print(" Enter Password: ")
		hiddenPass, err := term.ReadPassword(int(syscall.Stdin))
		if err != nil {
			os.Exit(1)
		}
		newAccount.Password = string(hiddenPass)
		fmt.Print("\n\n")

		// Account First Name
		fmt.Print(" Enter First Name: ")
		inputString, _ := reader.ReadString('\n')
		newAccount.FirstName = strings.TrimSpace(inputString)

		// Account Last Name
		fmt.Print(" Enter Last Name: ")
		inputString, _ = reader.ReadString('\n')
		newAccount.LastName = strings.TrimSpace(inputString)

		// Account Email
		fmt.Print(" Enter Email: ")
		inputString, _ = reader.ReadString('\n')
		newAccount.Email = strings.TrimSpace(inputString)

		// Convert the Account Details into JSON
		jsonBody, _ := json.Marshal(newAccount)

		// Post Account Data to Accounts.go API to create new Account in the Database
		client := &http.Client{}
		if req, err := http.NewRequest("POST", accountAPI+"/api/v1/account/"+inputtedUserID, bytes.NewBuffer(jsonBody)); err == nil {
			if _, err := client.Do(req); err == nil {
				fmt.Print("\n[Account ", newAccount.FirstName+" "+newAccount.LastName, " Created Successfully!]\n\n")

				fmt.Print("Would you like to login as " + inputtedUserID + "? (Y/n): ")
				inputString, _ = reader.ReadString('\n')
				inputString = strings.ToUpper(strings.TrimSpace(inputString))

				if inputString == "Y" || inputString == "YES" {
					// Enter Portal w/ Details
					fmt.Print("\n")
					Portal(inputtedUserID, newAccount)
					break create
				} else {
					break create
				}

			} else {
				fmt.Println("\nError! Your Account Could Not Be Created. Please Try Again.")
				continue
			}
		}
	}
}

func ResetPassword() {
reset:
	for {
		fmt.Print("\n")
		fmt.Println(strings.Repeat("=", 10))
		fmt.Println("XPAL Reset Password")
		fmt.Println(strings.Repeat("=", 10))

		// Prompt User for Login Credentials
		reader := bufio.NewReader(os.Stdin)
		fmt.Print(" Enter Account Email: ")
		inputtedEmail, _ := reader.ReadString('\n')
		inputtedEmail = strings.TrimSpace(inputtedEmail)
		fmt.Print(" Enter New Password: ")
		hiddenPass, err := term.ReadPassword(int(syscall.Stdin))
		if err != nil {
			os.Exit(1)
		}
		inputtedPassword := string(hiddenPass)
		fmt.Print("\n")

		// Retrive All Account Data
		resp, err := http.Get(accountAPI + "/api/v1/account")
		if err != nil {
			fmt.Println("Error! The Program Was Unable to Retrieve the Account Data. Do Try Again!")
			break reset
		}
		body, err := ioutil.ReadAll(resp.Body)
		if err != nil {
			log.Fatalln(err)
		}
		json.Unmarshal([]byte(body), &account_list)

		// Check If Program Retrieved Account List with No Records
		if len(account_list) != 0 {
			emailExistsFlag := false
			updateAccount := Account{}
			for key, element := range account_list["Accounts"] {
				if element.Email == inputtedEmail && key != "ADMIN" {
					emailExistsFlag = true
					updateAccount = element
					updateAccount.Password = inputtedPassword

					// Convert the Account Details into JSON
					jsonBody, _ := json.Marshal(updateAccount)

					// Post Account Data to Account.go API to create new Account in the Database
					client := &http.Client{}
					if req, err := http.NewRequest("PUT", accountAPI+"/api/v1/account/"+key, bytes.NewBuffer(jsonBody)); err == nil {
						if _, err := client.Do(req); err == nil {
							fmt.Print("\n[Account ", updateAccount.FirstName+" "+updateAccount.LastName, "'s Password Updated Successfully!]\n")
							break reset
						} else {
							fmt.Println("\nError! Your Password Could Not Be Changed. Please Try Again.")
							break reset
						}
					}
				}
			}

			if !emailExistsFlag {
				fmt.Println("\nThe Email Does Not Exist. Please Try Again...")
				fmt.Scanln()
				break reset
			}

		} else {
			fmt.Println("\nThere are Currently No Accounts! Do Create an Account or Contact Support.")
			break reset
		}
	}
}
