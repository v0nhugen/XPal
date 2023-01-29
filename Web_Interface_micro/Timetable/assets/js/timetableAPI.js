var accountID = "S10202630";

let timetableData = new Map();
let electivesData = new Map();

let day = [];
let modules = [];
let classNumbers = [];
let startTimes = [];
let endTimes = [];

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

            timetableData.forEach(function(value) {
                for (x in classNumbers) {
                    if (value["Class Number"] === classNumbers[x]) {
                        startTimes.push(value["Start Time"]);
                        endTimes.push(value["End Time"]);
                        day.push(value["Slot Day"]);
                    }
                }
            })

            let monday = document.getElementById("MondaySlots")

            for (let i = 0; i < modules.length; i++) {
                if (day[i] == "Mon") {
                monday.innerHTML += `
                    <li class="cd-schedule__event">
                        <a data-start="${startTimes[i]}" data-end="${endTimes[i]}" data-content="${modules[i]} ${classNumbers[i]}" data-event="event-${i}" href="#0">
                            <em class="cd-schedule__name">${modules[i]} ${classNumbers[i]}</em>
                        </a>
                    </li>
                `
                }
            }

        } else if (this.readyState === 4 && this.status !== 200) {
            console.error("An error occurred while fetching the data: " + this.status);
        }
    }
    request.send();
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