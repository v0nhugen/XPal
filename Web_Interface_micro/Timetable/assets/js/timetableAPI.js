let timetableData = new Map();
let electivesData = new Map();

let day = [];
let modules = [];
let classNumbers = [];
let startTimes = [];
let endTimes = [];
let createdByAccountID = [];
let courseName = [];
let TSID = []

localStorage.setItem("currentTimeslotID", "");
accountID = localStorage.getItem("accountKey");

var accountID = "S10202630";

getAPIinfo("http://localhost:1000/api/v1/timetable", timetableData);
getAPIinfo("http://localhost:1000/api/v1/electives/student" + "/" + accountID, electivesData);


function getAPIinfo(url, mapVar) {
    var request = new XMLHttpRequest()
    request.open("GET", url)

    request.onreadystatechange = function() {
        if (this.readyState === 4 && this.status === 200) {
            var data = JSON.parse(this.response)
            for (let key in data) {
                mapVar.set(key, data[key]);
            }

            if (mapVar === electivesData) {
                electivesData.forEach(value => modules.push(value["Module Code"]));
                electivesData.forEach(value => classNumbers.push(value["Class Number"]));
            }


            for (let i = 0; i < classNumbers.length; i++) {

                timetableData.forEach(function(value) {
                    if (classNumbers[i] === value["Class Number"]) {
                        createdByAccountID.push(value["Created By Account ID"])
                        day.push(value["Slot Day"])
                        startTimes.push(value["Start Time"])
                        endTimes.push(value["End Time"])
                        courseName.push(value["Module Name"])
                        TSID.push(value["ID"])
                    }
                })

                timetableData.forEach(function(value, key) {
                if (classNumbers[i] === value["Class Number"]) {
                    console.log(key)
                    TSID.push(key)
                }
                });
                
            }

            // POPULATE TIMETABLE

            let monday = document.getElementById("MondaySlots")
            for (let i = 0; i < modules.length; i++) {
                if (day[i] == "Mon") {
                    if (createdByAccountID[i] == "Admin") {
                    monday.innerHTML += `
                        <li class="cd-schedule__event">
                            <a data-start="${startTimes[i]}" data-end="${endTimes[i]}" data-content="${modules[i]} ${classNumbers[i]}" data-event="event-2" href="#0">
                                <em class="cd-schedule__name">${modules[i]} - ${courseName[i]} ${classNumbers[i]} ${day[i]}</em>
                            </a>
                        </li>
                    `
                    }
                    else {
                    monday.innerHTML += `
                        <li class="cd-schedule__event" onclick="Edit(${TSID[i]})">
                            <a data-start="${startTimes[i]}" data-end="${endTimes[i]}" data-content="${modules[i]} ${classNumbers[i]}" data-event="event-1" href="#0">
                                <em class="cd-schedule__name">${modules[i]} - ${courseName[i]} ${classNumbers[i]} ${day[i]}</em>
                            </a>
                        </li>
                    `
                    }
                }
            }
            
            let tuesday = document.getElementById("TuesdaySlots")
            for (let i = 0; i < modules.length; i++) {
                if (day[i] == "Tue") {
                    if (createdByAccountID[i] == "Admin") {
                        tuesday.innerHTML += `
                            <li class="cd-schedule__event">
                                <a data-start="${startTimes[i]}" data-end="${endTimes[i]}" data-content="${modules[i]} ${classNumbers[i]}" data-event="event-2" href="#0">
                                <em class="cd-schedule__name">${modules[i]} - ${courseName[i]} ${classNumbers[i]} ${day[i]}</em>
                                </a>
                            </li>
                        `
                    }
                    else {
                        tuesday.innerHTML += `
                        <li class="cd-schedule__event" onclick="Edit(${TSID[i]})">
                            <a data-start="${startTimes[i]}" data-end="${endTimes[i]}" data-content="${modules[i]} ${classNumbers[i]}" data-event="event-1" href="#0">
                                <em class="cd-schedule__name">${modules[i]} - ${courseName[i]} ${classNumbers[i]} ${day[i]}</em>
                            </a>
                        </li>
                    `
                    }
                }
            }

            let wednesday = document.getElementById("WednesdaySlots")
            for (let i = 0; i < modules.length; i++) {
                if (day[i] == "Wed") {
                    if (createdByAccountID[i] == "Admin") {
                        wednesday.innerHTML += `
                            <li class="cd-schedule__event">
                                <a data-start="${startTimes[i]}" data-end="${endTimes[i]}" data-content="${modules[i]} ${classNumbers[i]}" data-event="event-2" href="#0">
                                <em class="cd-schedule__name">${modules[i]} - ${courseName[i]} ${classNumbers[i]} ${day[i]}</em>
                                </a>
                            </li>
                        `
                    }
                    else {
                        wednesday.innerHTML += `
                        <li class="cd-schedule__event" onclick="Edit(${TSID[i]})">
                            <a data-start="${startTimes[i]}" data-end="${endTimes[i]}" data-content="${modules[i]} ${classNumbers[i]}" data-event="event-1" href="#0">
                                <em class="cd-schedule__name">${modules[i]} - ${courseName[i]} ${classNumbers[i]} ${day[i]}</em>
                            </a>
                        </li>
                    `
                    }
                }
            }

            let thursday = document.getElementById("ThursdaySlots")
            for (let i = 0; i < modules.length; i++) {
                if (day[i] == "Thu") {
                    if (createdByAccountID[i] == "Admin") {
                        thursday.innerHTML += `
                            <li class="cd-schedule__event">
                                <a data-start="${startTimes[i]}" data-end="${endTimes[i]}" data-content="${modules[i]} ${classNumbers[i]}" data-event="event-2" href="#0">
                                <em class="cd-schedule__name">${modules[i]} - ${courseName[i]} ${classNumbers[i]} ${day[i]}</em>
                                <input type="hidden" id="TSID" name="TSID">
                                </a>
                            </li>
                        `
                    }
                    else {
                        thursday.innerHTML += `
                        <li class="cd-schedule__event" onclick="Edit(${TSID[i]})">
                            <a data-start="${startTimes[i]}" data-end="${endTimes[i]}" data-content="${modules[i]} ${classNumbers[i]}" data-event="event-1" href="#0">
                                <em class="cd-schedule__name">${modules[i]} - ${courseName[i]} ${classNumbers[i]} ${day[i]}</em>
                            </a>
                        </li>
                    `
                    }
                }
            }

            let friday = document.getElementById("FridaySlots")
            for (let i = 0; i < modules.length; i++) {
                if (day[i] == "Fri") {
                    if (createdByAccountID[i] == "Admin") {
                        friday.innerHTML += `
                            <li class="cd-schedule__event">
                                <a data-start="${startTimes[i]}" data-end="${endTimes[i]}" data-content="${modules[i]} ${classNumbers[i]}" data-event="event-2" href="#0">
                                <em class="cd-schedule__name">${modules[i]} - ${courseName[i]} ${classNumbers[i]} ${day[i]}</em>
                                </a>
                            </li>
                        `
                    }
                    else {
                        friday.innerHTML += `
                        <li class="cd-schedule__event" onclick="Edit(${TSID[i]})">
                            <a data-start="${startTimes[i]}" data-end="${endTimes[i]}" data-content="${modules[i]} ${classNumbers[i]}" data-event="event-1" href="#0">
                                <em class="cd-schedule__name">${modules[i]} - ${courseName[i]} ${classNumbers[i]} ${day[i]}</em>
                            </a>
                        </li>
                    `
                    }
                }
            }

        } else if (this.readyState === 4 && this.status !== 200) {
            console.error("An error occurred while fetching the data: " + this.status);
        }
    }
    request.send();
}

function Edit(ID) {

    localStorage.setItem("currentTimeslotID", ID)

    window.location.href = 'editTimeslot.html'
}

            // <li class="cd-schedule__event">
            //   <a data-start="09:30" data-end="10:30" data-content="event-abs-circuit" data-event="event-1" href="#0">
            //     <em class="cd-schedule__name">Abs Circuit</em>
            //   </a>
            // </li>
  
            // <li class="cd-schedule__event">
            //   <a data-start="11:00" data-end="12:30" data-content="event-rowing-workout" data-event="event-2" href="#0">
            //     <em class="cd-schedule__name">Rowing Workout</em>
            //   </a>
            // </li>
  
            // <li class="cd-schedule__event">
            //   <a data-start="14:00" data-end="15:15"  data-content="event-yoga-1" data-event="event-3" href="#0">
            //     <em class="cd-schedule__name">Yoga Level 1</em>
            //   </a>
            // </li>