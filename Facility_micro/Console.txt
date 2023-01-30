package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"io/ioutil"
	"os"
	"strings"
	"time"

	"net/http"
)

type Facility struct {
	Facility    string `json:"Facility"`
	Description string `json:"LastName"`
	Capacity    string `json:"Capacity"`
}

type Booking struct {
	StudentId       string `json:"StudentId"`
	FacilityId      string `json:"FacilityId"`
	StartTime       string `json:"StartTime"`
	EndTime         string `json:"EndTime"`
	BookingValidity string `json:"BookingValidity"`
}

type Facilities struct {
	Facilities map[string]Facility `json:"Facilities"`
}

type Bookings struct {
	Bookings map[string]Booking `json:"Bookings"`
}

func main() {

	fmt.Println(time.Now())
outer:
	for {
		fmt.Println("\n")

		fmt.Println(" ==== Welcome to Facility Booking ==== \n",
			"\n",

			"1.  View Facility \n",
			"2.  Create Facility \n",
			"3.  Edit Facility \n",
			"4.  Delete Facility \n",
			"5.  View My Bookings \n",
			"6.  Create New Booking \n",
			"7.  Refresh \n",
		)

		fmt.Print("Please select an option: ")

		var option int
		fmt.Scanf("%d\n", &option)

		switch option {

		case 0:
			break outer
		//Passenger
		case 1:
			viewFac()
		case 2:
			newFac()
		case 3:
			editFac()
		case 4:
			deleteFac()
		case 5:
			history()
		case 6:
			newBook()
		case 7:
			refresh()

		default:
			fmt.Println("Sorry, we didn't catch that.")

		}
	}
}

func viewFac() {

	fmt.Println("\n")
	fmt.Println("=== Admin View ===")

	//connect to client
	client := &http.Client{}

	if req, err := http.NewRequest(http.MethodGet, "http://localhost:5000/facility", nil); err == nil {
		if res, err := client.Do(req); err == nil {
			if body, err := ioutil.ReadAll(res.Body); err == nil {

				var res Facilities

				json.Unmarshal(body, &res)
				fmt.Println("= Facility ID ==== Facility Name ===== Desciption ===== Capacity ===== Availability ")

				for k, v := range res.Facilities {
					fmt.Println("\n")
					fmt.Println("Facility ID : ", k, " ")
					fmt.Println("Name : ", v.Facility)
					fmt.Println("Description : ", v.Description)
					fmt.Println("Capacity : ", v.Capacity)
					fmt.Println("\n")

				}
			} else {
				fmt.Println(err)
			}
		} else {
			fmt.Println(err)
		}
	} else {
		fmt.Println(err)
	}

}

func newFac() {

	reader := bufio.NewReader(os.Stdin)

	var newfac Facility

	fmt.Println("=== Please Enter New Driver Information ===")

	randid := "F" + time.Now().Format("02012006150405")

	fmt.Print("Enter Facility Name: ")
	inputf, _ := reader.ReadString('\n')
	newfac.Facility = strings.TrimSpace(inputf)

	fmt.Print("Enter Description: ")
	inputl, _ := reader.ReadString('\n')
	newfac.Description = strings.TrimSpace(inputl)

	fmt.Print("Enter Capacity: ")
	inputm, _ := reader.ReadString('\n')
	newfac.Capacity = strings.TrimSpace(inputm)

	postBody, _ := json.Marshal(newfac)
	resBody := bytes.NewBuffer(postBody)

	client := &http.Client{}
	if req, err := http.NewRequest(http.MethodPost, "http://localhost:5000/facility/"+randid, resBody); err == nil {
		if res, err := client.Do(req); err == nil {
			if res.StatusCode == 202 {
				fmt.Println("* Facility: ", randid, "created! *")
			} else if res.StatusCode == 409 {
				fmt.Println("* Facility", randid, "already exists! *")
			}
		} else {
			fmt.Println(2, err)
		}
	} else {
		fmt.Println(3, err)
	}

}

func editFac() {
	reader := bufio.NewReader(os.Stdin)

	var updateFac Facility

	fmt.Println("\n")
	fmt.Println("=== Update Information ===")
	fmt.Print("Enter Facility ID to Update :")
	var facid string
	fmt.Scanf("%v\n", &facid)

	fmt.Print("New Name: ")
	inputf, _ := reader.ReadString('\n')
	updateFac.Facility = strings.TrimSpace(inputf)

	fmt.Print("New Description: ")
	inputl, _ := reader.ReadString('\n')
	updateFac.Description = strings.TrimSpace(inputl)

	fmt.Print("New Capacity: ")
	inputm, _ := reader.ReadString('\n')
	updateFac.Capacity = strings.TrimSpace(inputm)

	postBody, _ := json.Marshal(updateFac)

	client := &http.Client{}
	if req, err := http.NewRequest(http.MethodPut, "http://localhost:5000/facility/"+facid, bytes.NewBuffer(postBody)); err == nil {
		if res, err := client.Do(req); err == nil {
			if res.StatusCode == 202 {
				fmt.Println("* Driver", facid, "updated successfully! *")
			} else if res.StatusCode == 404 {
				fmt.Println("* Error - Driver", facid, "does not exist! *")
			}
		} else {
			fmt.Println(2, err)
		}
	} else {
		fmt.Println(3, err)
	}

}

func newBook() {

	reader := bufio.NewReader(os.Stdin)

	var newbooking Booking

	fmt.Println("=== Create New Booking ===")

	var endTime time.Time

	randid := "B" + time.Now().Format("02012006150405")

	fmt.Print("Please Choose a Facility: ")
	var facid string
	fmt.Scanf("%v\n", &facid)
	newbooking.FacilityId = strings.TrimSpace(facid)

	newbooking.BookingValidity = "Pending"

	fmt.Print("Please Enter your Booking Start Time like so (YYYY-MM-DD 16:00): ")
	inputl, _ := reader.ReadString('\n')
	startTime, err := time.Parse("2006-01-02 15:04", strings.TrimSpace(inputl))
	if err != nil {
		fmt.Println("Error parsing start time:", err)
		return
	}

	//if startTime.Hour() < 8 || startTime.Hour() >= 16 {
	//fmt.Println("Error: Start time must be between 8:00 AM and 4:00 PM.")
	//return
	//}

	formattedStartTime := startTime.Format("2006-01-02 15:04")

	newbooking.StartTime = formattedStartTime

	fmt.Print("How long would you like to book this facility? : ")

outer:
	for {
		fmt.Println("\n")

		fmt.Println(" === Booking Duration === \n",
			"\n",
			"1.  1 hour(s) \n",
			"2.  2 hour(s) \n")

		fmt.Print("Please select an option: ")

		var option int
		fmt.Scanf("%d\n", &option)

		switch option {
		case 0:
			break outer

		case 1:

			endTime = startTime.Add(time.Minute)
			formattedEndTime := endTime.Format("2006-01-02 15:04")
			newbooking.EndTime = formattedEndTime
			break outer

		case 2:

			endTime := startTime.Add(time.Minute * 2)
			formattedEndTime := endTime.Format("2006-01-02 15:04")
			newbooking.EndTime = formattedEndTime
			break outer

		default:
			fmt.Println("Sorry, we didn't catch that.")

		}
	}

	postBody, _ := json.Marshal(newbooking)
	fmt.Println(newbooking)
	resBody := bytes.NewBuffer(postBody)

	client := &http.Client{}
	if req, err := http.NewRequest(http.MethodPost, "http://localhost:5000/booking/"+randid+"/"+"1"+"/"+facid, resBody); err == nil {
		if res, err := client.Do(req); err == nil {
			if res.StatusCode == 202 {
				fmt.Println("Booking ", randid, " successfully created.")
			} else if res.StatusCode == 409 {
				fmt.Println("* You already have an ongoing booking! *")
			} else if res.StatusCode == 403 {
				fmt.Println(" Facility is currently full. ")
			}
		} else {
			fmt.Println(2, err)
		}
	} else {
		fmt.Println(3, err)
	}

}

func refresh() {

	fmt.Println("Refreshing . . .")
	resp, err := http.Get("http://localhost:5000/update-booking-validity")
	if err != nil {
		fmt.Println(err)
		return
	}
	defer resp.Body.Close()

	fmt.Println("Booking validity and facility capacity updated")
}

func history() {

	var studentid string
	fmt.Print("Please enter Student ID to view: ")
	fmt.Scanf("%v\n", &studentid)

	client := &http.Client{}

	if req, err := http.NewRequest(http.MethodGet, "http://localhost:5000/booking/history/"+studentid, nil); err == nil {
		if res, err := client.Do(req); err == nil {
			if body, err := ioutil.ReadAll(res.Body); err == nil {

				var res map[string]map[string]Booking

				json.Unmarshal(body, &res)

				if len(res["Booking History"]) == 0 {
					fmt.Println("* No Trips Available! *")
				} else {

					fmt.Println("=== Trip Info ===")
					for k, v := range res["Booking History"] {

						fmt.Println("Booking ID : ", k, " ")
						fmt.Println("Pickup Code : ", v.StudentId)
						fmt.Println("Dropoff Code : ", v.FacilityId)
						fmt.Println("Trip Status : ", v.StartTime)
						fmt.Println("Trip Date : ", v.EndTime, "\n ")

					}
				}
			}
		}
	}

}

func deleteFac() {

	var facid string
	fmt.Print("Please enter Facility ID to delete: ")
	fmt.Scanf("%v\n", &facid)
	//to be updated

	client := &http.Client{}
	if req, err := http.NewRequest(http.MethodDelete, "http://localhost:5000/facility/"+facid, nil); err == nil {
		if res, err := client.Do(req); err == nil {
			if res.StatusCode == 202 {
				fmt.Println("* Facility", facid, "deleted successfully! *")
			} else if res.StatusCode == 404 {
				fmt.Println("* Facility", facid, "does not exist! *")
			}
		} else {
			fmt.Println(2, err)
		}
	} else {
		fmt.Println(3, err)
	}

}
