package main

// https://codepen.io/Yuvaraj/pen/JVbmaG

// micro service for viewing timetable

import ( 
	“fmt”
	“time”
)


// ====================================[Structs]====================================

type admin struct {
	// tbc w/ keane

}

type student struct {

	// tbc w/ keane
	StudentID string `json:"Student ID"`
	StudentName string `json:"Student Name"`
}

type timeslot struct {
	Subject                string `json:"Subject"`
	Day 				   string `json:"Day"`
	ClassNumber            string `json:"Class Number"`
	ClassTeacherLastName   string `json:"Mobile Number"`
	ClassTeacherSalutation string `json:"Email Address"`
	ClassStartTime time.Time `json:"Start Time"`
	ClassEndTime time.Time `json:"Start Time"`
	CreatedByAccountType string `json:"Created By Account Type"`
	CourseType string `json:"Course Type"` // Academic, Minor Programme, CCA, Student-created
}

type Subject struct {
	SubjectID     string `json:"First Name"`
	SubjectName string `json:"Subject Name"`
}


var timeslots = map[string]map[string]timeslot{} // CourseType, then day
var timeslotAcademic = map[string]map[string]timeslot{} 
var timeslotMinorProg = map[string]map[string]timeslot{} 
var timeslotCCA = map[string]map[string]timeslot{}

func main() {



}