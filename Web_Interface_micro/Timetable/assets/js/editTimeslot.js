/*
to be selecteed from student
- slot day (Mon to Fri)
- module name (enter task)
- classStartTime (student to select from drop down)
- classEndTime (student to select from drop down)

obtained from api GET or local storage or system initiated
- module code (accountID)
- moduleType (Student)
- classTeacherName (student)
- classTeacherSal (Mr.)
- class number (SM + Random Number)
- createdbyaccountID (obtain from localstorage)

*/

function clearTSID() {
  localStorage.setItem("currentTimeslotID", "")
  localStorage.setItem("currentClassNumber", "")
  window.location.href = './viewTimetable.html';
}

function randomizeSMclassNum() {
  var num1 = Math.floor(Math.random() * 10);
  var num2 = Math.floor(Math.random() * 10);
  var num3 = Math.floor(Math.random() * 10);
  var num4 = Math.floor(Math.random() * 10);
  var string = "SM" + String(num1) + String(num2) + String(num3) + String(num4)
  return string
}

function randomizeTSID() {
  var string = String(Math.floor(Math.random() * 10)) + String(Math.floor(Math.random() * 10))
  return string
}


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

let eid = [];


function submitEdits() {

    var classNum = localStorage.getItem("currentClassNumber");
    var modName = document.getElementById("taskName").value;
    var sd = document.getElementById("day")
    var slotDay = sd.options[sd.selectedIndex].value;
    var startTime = (document.getElementById("startTime").value).slice(0, 2) + ":" + "00" + ":" + "00";
    var endTime = (document.getElementById("endTime").value).slice(0, 2) + ":" + "00" + ":" + "00";
    var modCode = localStorage.getItem("accountKey");
    var modType = "Student";
    var tcherName = "Student";
    var tcherSal = "Mr.";
    var cbyID = localStorage.getItem("accountKey");
    var tsID = localStorage.getItem("currentTimeslotID");
    result = checkIfConflicting(day, startTime, endTime);

    if (result == true) {
      alert("This task is conflicting with other timeslots")
    } else if (result == false) {
      var request = new XMLHttpRequest();
      request.open("PUT", "http://35.186.158.238:1000/api/v1/timetable/" + tsID, true);
      request.setRequestHeader("Content-Type", "application/json");

      var payload = JSON.stringify({
        "Class Number": classNum,
        "Class Teacher Name": tcherName,
        "Course Type": modType,
        "Created By Account ID": modCode,
        "End Time": endTime,
        "Module Code": modCode,
        "Module Name": modName,
        "Salutation": tcherSal,
        "Slot Day": slotDay,
        "Start Time": startTime
      });

      request.onreadystatechange = function() {
      if (request.readyState === XMLHttpRequest.DONE && request.status === 200) {
          console.log("Success:", request.responseText);
      }
      };

      request.send(payload);

      updateElecs(classNum, modName);

      alert("Task " + tsID + " has been successfully edited!")

      window.location.href = './viewTimetable.html';

    }
}

function updateElecs(classNum, modName, modCode) {

      electivesData.forEach(function(value, key) {
        if (classNum === value["Class Number"]) {
            eid.push(key)
        }
      });

      var request = new XMLHttpRequest();
      request.open("PUT", "http://35.186.158.238:1000/api/v1/electives/" + eid[0], true);
      request.setRequestHeader("Content-Type", "application/json");

      var payload = JSON.stringify({
        "Class Number": classNum,
        "First Name": modCode,
        "Module Code": classNum,
        "Module Name": modName,
      });

      request.onreadystatechange = function() {
      if (request.readyState === XMLHttpRequest.DONE && request.status === 200) {
          console.log("Success:", request.responseText);
      }
      };

      request.send(payload);
      
  
}



function createNewTask() {

  let timetableData = new Map();
  let electivesData = new Map();

  let classNumbers = [];
  let startTimes = [];
  let endTimes = [];

  url = "http://35.186.158.238:1000/api/v1/timetable";

    var request = new XMLHttpRequest()
    request.open("GET", url)

    request.onreadystatechange = function() {
        if (this.readyState === 4 && this.status === 200) {
            var data = JSON.parse(this.response)
            for (let key in data) {
                timetableData.set(key, data[key]);
            }

            if (timetableData === electivesData) {
                electivesData.forEach(value => modules.push(value["Module Code"]));
                electivesData.forEach(value => classNumbers.push(value["Class Number"]));
            }

            for (let i = 0; i < classNumbers.length; i++) {

              timetableData.forEach(function(value) {
                  if (classNumbers[i] === value["Class Number"]) {
                      startTimes.push(value["Start Time"])
                      endTimes.push(value["End Time"])
                  }
              })
              
        }
        } else if (this.readyState === 4 && this.status !== 200) {
            console.error("An error occurred while fetching the data: " + this.status);
        }
    }
    request.send();

    // GET ALL THE FORM VALUES

    var newTSID = randomizeTSID();
    var classNum = randomizeSMclassNum();
    var modName = document.getElementById("taskName").value;
    var sd = document.getElementById("day");
    var slotDay = sd.options[sd.selectedIndex].value;
    var startTime = (document.getElementById("startTime").value).slice(0, 2) + ":" + "00" + ":" + "00";
    var endTime = (document.getElementById("endTime").value).slice(0, 2) + ":" + "00" + ":" + "00";
    var modCode = localStorage.getItem("accountKey");
    var modType = "Student";
    var tcherName = "Student";
    var tcherSal = "Mr."; 
    var cbyID = localStorage.getItem("accountKey");
    result = checkIfConflicting(slotDay, startTime, endTime);

    if (result == true) {
      alert("Conflicting Timeslot")
    } else if (result == false) {
      
      var request = new XMLHttpRequest();
      request.open("POST", "http://35.186.158.238:1000/api/v1/timetable/" + newTSID, true);
      request.setRequestHeader("Content-Type", "application/json");
  
      var payload = JSON.stringify({
        "Class Number": classNum,
        "Class Teacher Name": tcherName,
        "Course Type": modType,
        "Created By Account ID": cbyID,
        "End Time": endTime,
        "Module Code": modCode,
        "Module Name": modName,
        "Salutation": tcherSal,
        "Slot Day": slotDay,
        "Start Time": startTime
      });
  
      request.onreadystatechange = function() {
      if (request.readyState === XMLHttpRequest.DONE && request.status === 200) {
          console.log("Success:", request.responseText);
      }
      };

      request.send(payload);
      addNewElec(classNum, modCode, modName);

      alert("Task " + tsID + " has been successfully created!")

      window.location.href = './viewTimetable.html';

    }
}

function addNewElec(classNum, modCode, modName) {

  var num1 = Math.floor(Math.random() * 10);
  var num2 = Math.floor(Math.random() * 10);
  var num3 = Math.floor(Math.random() * 10);
  var eID = String(num1) + String(num2) + String(num3)

  var request = new XMLHttpRequest();
  request.open("POST", "http://35.186.158.238:1000/api/v1/electives/" + eID, true);
  request.setRequestHeader("Content-Type", "application/json");

  var payload = JSON.stringify({
    "Class Number": classNum,
    "First Name": localStorage.getItem("accountKey"),
    "Module Code": modCode,
    "Module Name": modName,
  });

  request.onreadystatechange = function() {
  if (request.readyState === XMLHttpRequest.DONE && request.status === 200) {
      console.log("Success:", request.responseText);
  }
  };

  request.send(payload);

}

function checkIfConflicting(day, startTime, endTime) {

  let filteredData = [];
  for (let i = 0; i < timetableData.length; i++) {
    if (timetableData[i]["Slot Day"] === day) {
      filteredData.push(timetableData[i]);
    }
  }

  for (let i = 0; i < filteredData.length; i++) {
    if (startTime > filteredData[i]["Start Time"] && endTime < filteredData[i]["End Time"]) {
      return true;
    }
  }

  return false;
}

function DeleteTask() {

  var request = new XMLHttpRequest();
  console.log(localStorage.getItem("currentTimeslotID"))
  request.open("DELETE", "http://35.186.158.238:1000/api/v1/timetable/" + String(localStorage.getItem("currentTimeslotID")), true);
  request.setRequestHeader("Content-Type", "application/json");
  
  request.onreadystatechange = function() {
    if (request.readyState === XMLHttpRequest.DONE && request.status === 200) {
      console.log("Success:", request.responseText);
    }
  };
  
  request.send();

  alert("Task " + String(localStorage.getItem("currentTimeslotID")) + " has been successfully deleted!");
  window.location.href = './viewTimetable.html';

}

