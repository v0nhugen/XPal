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
outer:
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
			break outer

		default: // If Any Other Key Was Pressed
			fmt.Println("~~ Invalid Input ~~")
		}
	}
}

func Login() {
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
		fmt.Print("\n\n")

		// Retrive All Account Data
		resp, err := http.Get("http://localhost:3042/api/v1/account")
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
			logInAccount, exists := account_list["Accounts"][inputtedUserID]
			if exists && inputtedPassword == logInAccount.Password {
				// Portal()
			} else if exists && inputtedPassword != logInAccount.Password {
				fmt.Println("Incorrect Password For (" + inputtedUserID + ")! Please Try Again!")
				fmt.Scanln() // Wait for Keypress
				continue
			} else if !exists {
				fmt.Println("Account Does Not Exist! Please Try Again!")
				fmt.Scanln() // Wait for Keypress
				continue
			} else {
				fmt.Println("There was an Error! Please Contact Our Staff.")
				fmt.Scanln() // Wait for Keypress
				continue
			}

		} else {
			fmt.Println("There are Currently No Accounts! Do Create an Account or Contact Support.")
			continue
		}
	}
}

func Create() {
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
				break

			} else {
				fmt.Println("\nError! Your Account Could Not Be Created. Please Try Again.")
				continue
			}
		}
	}
}

// Portal(){

// }
