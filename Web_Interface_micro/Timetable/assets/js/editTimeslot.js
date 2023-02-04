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

var header = document.getElementById("header")
header.innerHTML += `${localStorage.getItem("currentTimeslotID")}`

function clearTSID() {
  localStorage.setItem("currentTimeslotID", "")
  window.location.href = './viewTimetable.html';
}

function randomizeSMclassNum() {
  var num1 = Math.floor(Math.random() * 10);
  var num2 = Math.floor(Math.random() * 10);
  var num3 = Math.floor(Math.random() * 10);
  var num4 = Math.floor(Math.random() * 10);
  var string = "SM" + string(num1) + string(num2) + string(num3) + string(num4)
  return string
}

function randomizeTSID() {
  var string = string(Math.floor(Math.random() * 10)) + string(Math.floor(Math.random() * 10))
  return string
}

function submitEdits() {

    var classNum = randomizeSMclassNum()

    var modName = document.getElementById("taskName")
    
    var sd = document.getElementById("day")
    var slotDay = select.options[sd.selectedIndex].value

    var st = document.getElementById("startTime")
    var startTime = select.options[st.selectedIndex].value

    var ed = document.getElementById("endTime")
    var endTime = select.options[ed.selectedIndex].value

    var modCode = localStorage.getItem("accountKey")
    var modType = "Student"
    var tcherName = "Student"
    var tcherSal = "Mr."
    var cbyID = localStorage.getItem("accountID")
    var tsID = localStorage.getItem("currentTimeslotID")

    var request = new XMLHttpRequest();
    request.open("PUT", "http://localhost:1000/api/v1/timetable/" + tsID, true);
    request.setRequestHeader("Content-Type", "application/json");

    var payload = JSON.stringify({
      "Class Number": classNum,
      "Class Teacher Name": tcherName,
      "Course Type": modType,
      "Created By Acocunt ID": cbyID,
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

}


function createNewTask() {

  let timetableData = new Map();
  let electivesData = new Map();

  let classNumbers = [];
  let startTimes = [];
  let endTimes = [];

  url = "http://localhost:1000/api/v1/timetable";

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

    var modName = document.getElementById("taskName");
    
    var sd = document.getElementById("day");
    var slotDay = select.options[sd.selectedIndex].value

    var st = document.getElementById("startTime");
    var startTime = select.options[st.selectedIndex].value

    var ed = document.getElementById("endTime");
    var endTime = select.options[ed.selectedIndex].value

    var modCode = localStorage.getItem("accountKey");
    var modType = "Student";
    var tcherName = "Student";
    var tcherSal = "Mr.";
    var cbyID = localStorage.getItem("accountKey");
    var tsID = localStorage.getItem("currentTimeslotID");

    // Create function to check whether it conflicts with current day and timing
    result = checkIfConflicting()

    if (result == true) {
      alert("Conflicting Timeslot")
    } else if (result == false) {
      
      var request = new XMLHttpRequest();
      request.open("POST", "http://localhost:1000/api/v1/timetable/" + newTSID, true);
      request.setRequestHeader("Content-Type", "application/json");
  
      var payload = JSON.stringify({
        "Class Number": classNum,
        "Class Teacher Name": tcherName,
        "Course Type": modType,
        "Created By Acocunt ID": cbyID,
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

    }
}

function checkIfConflicting(day, startTime, endTime, TimetableData) {

  TimetableData.forEach(function(value) {
    if (value["Slot Day"] != day) {
      var index = TimetableData.indexOf(value);
      TimetableData.splice(index, 1);
    }
  });

  filteredData.forEach(function(value) {
    if (startTime > value["Start Time"] && endTime < value["End Time"]) {
      return true
    } else {
      return false
    }
  })

}


function DeleteTask() {

  var request = new XMLHttpRequest();
  request.open("DELETE", "http://localhost:1000/api/v1/timetable/" + localStorage.getItem("currentTimeslotID"), true);
  request.setRequestHeader("Content-Type", "application/json");
  
  request.onreadystatechange = function() {
  if (request.readyState === XMLHttpRequest.DONE && request.status === 200) {
  console.log("Success:", request.responseText);
  }
  };
  
  request.send();

}

