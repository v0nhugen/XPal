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
	account_list map[string]map[string]Account
)

func main() {
main:
	for {
		// Print Console Options
		fmt.Println(strings.Repeat("=", 10))
		fmt.Println("XPAL - Empowering Student Success")
		fmt.Println(strings.Repeat("=", 10),
			"\n [1] Login\n",
			"[2] Create an Account\n",
			"[9] Quit")

		// Read User Input into outerOption
		reader := bufio.NewReader(os.Stdin)
		fmt.Print("\nEnter an option: ")
		userInput, _ := reader.ReadString('\n')
		outerOption, _ := strconv.Atoi(strings.TrimSpace(userInput))
		fmt.Print("\n")

		// Option Actions
		switch outerOption {
		case 1:
			Login()

		case 2:
			Create()

		case 9:
			break main

		default: // If Any Other Key Was Pressed
			fmt.Println("~~ Invalid Input ~~")
		}
	}
}

func Login() {
login:
	for {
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
		resp, err := http.Get("http://localhost:3042/api/v1/account")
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

func Create() {
create:
	for {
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

		// Convert the Passenger Details into JSON
		jsonBody, _ := json.Marshal(newAccount)

		// Post Passenger Data to passengers.go API to create new Passenger in the Database
		client := &http.Client{}
		if req, err := http.NewRequest("POST", "http://localhost:3042/api/v1/account/"+inputtedUserID, bytes.NewBuffer(jsonBody)); err == nil {
			if _, err := client.Do(req); err == nil {
				fmt.Print("\n[Account ", newAccount.FirstName+" "+newAccount.LastName, " Created Successfully!]\n\n")

				fmt.Print("Would you like to login as " + inputtedUserID + "? (Y/n): ")
				inputString, _ = reader.ReadString('\n')
				inputString = strings.ToUpper(strings.TrimSpace(inputString))

				if inputString == "Y" || inputString == "YES" {
					// Enter Portal w/ Details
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

func Portal(aId string, a Account) {
portal:
	for {
		fmt.Print("\n")
		fmt.Println(strings.Repeat("=", 10))
		fmt.Println("XPAL Portal")
		fmt.Println(strings.Repeat("=", 10),
			"\n [1] Account Details\n",
			"[2] x\n",
			"[9] Logout")

		// Read User Input into outerOption
		reader := bufio.NewReader(os.Stdin)
		fmt.Print("\nEnter an option: ")
		userInput, _ := reader.ReadString('\n')
		portalOption, _ := strconv.Atoi(strings.TrimSpace(userInput))
		fmt.Print("\n")

		// Option Actions
		switch portalOption {
		case 1:
			AccountDetails(aId, a)
		case 2:

		case 9:
			break portal

		default: // If Any Other Key Was Pressed
			fmt.Println("~~ Invalid Input ~~")
		}
	}
}

func AccountDetails(aId string, a Account) {
	fmt.Println(strings.Repeat("=", 10))
	fmt.Println("XPAL Portal - Account Details")
	fmt.Println(strings.Repeat("=", 10))

	fmt.Print("\nAccount ID: " + aId)
	fmt.Print("\nFirst Name: " + a.FirstName)
	fmt.Print("\nLast Name: " + a.LastName)
	fmt.Print("\nEmail: " + a.Email)

	// Wait for Keypress
	fmt.Println("\n\nPress Any Key to Continue...")
	fmt.Scanln()
}
