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

getAPIinfo("http://35.186.158.238:1000/api/v1/timetable", timetableData);
getAPIinfo("http://35.186.158.238:1000/api/v1/electives/student" + "/" + accountID, electivesData);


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
                    }
                })

                timetableData.forEach(function(value, key) {
                if (classNumbers[i] === value["Class Number"]) {
                    TSID.push(key)
                }
                });
                
            }

            // POPULATE TIMETABLE

        } else if (this.readyState === 4 && this.status !== 200) {
            console.error("An error occurred while fetching the data: " + this.status);
        }
    }
    request.send();
}

function Edit(ID, CN) {

    localStorage.setItem("currentTimeslotID", ID)
    localStorage.setItem("currentClassNumber", CN)
    window.location.href = './editTimeslot.html'
    
}