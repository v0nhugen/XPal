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

function randomizeSMclassNum() {

  var num1 = Math.floor(Math.random() * 10);
  var num2 = Math.floor(Math.random() * 10);
  var num3 = Math.floor(Math.random() * 10);
  var num4 = Math.floor(Math.random() * 10);
  var string = "SM" + string(num1) + string(num2) + string(num3) + string(num4)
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

    var modCode = localStorage.getItem("accountID")
    var modType = "Student"
    var tcherName = "Student"
    var tcherSal = "Mr."
    var cbyID = localStorage.getItem("accountID")
    var tsID = localStorage.getItem("currentTimeslotID")

    var request = new XMLHttpRequest();
    request.open("PUT", "http://localhost:1000/api/v1/timetable/{timeslotID}", true);
    request.setRequestHeader("Content-Type", "application/json");

    var payload = JSON.stringify({
    // add data you want to send to the server
    });

    request.onreadystatechange = function() {
    if (request.readyState === XMLHttpRequest.DONE && request.status === 200) {
        console.log("Success:", request.responseText);
    }
    };

    request.send(payload);

}