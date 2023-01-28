localStorage.setItem("accountID", "S10202630")

var accountID = localStorage.getItem("accountID")

// fetch('http://localhost:1000/api/v1/timetable', { mode: 'no-cors' })
//   .then(response => response.text()).then(console.log)
//   .then(data => {
//     console.log(data);
//     // Do something with the data here
//   })
//   .catch(error => console.error(error));

// url = "localhost:1000/api/v1/timetable";
  
// var request = new XMLHttpRequest()
// request.open("GET", url)
// request.onload = function() {

//     if (request.status == 202) {
//         console.log("getting response")
//     }

//     var data = JSON.parse(this.response)
//     var keys = Object.keys(data)
// 	keys.forEach((key, index) => {
// 		console.log(key + ":" + data[key])
// 	})


// }



// url = "http://localhost:1000/api/v1/timetable";

// let timetableData = new Map();
// let electivesData = new Map();

// var request = new XMLHttpRequest()
// request.open("GET", url, { mode: 'no-cors' })
// request.onreadystatechange = function() {
//     if (this.readyState === 4 && this.status === 200) {
//         var data = JSON.parse(this.response)
//         for (let key in data) {
//             timetableData.set(key, data[key]);
//         }
//     } else if (this.readyState === 4 && this.status !== 200) {
//         console.error("An error occurred while fetching the data: " + this.status);
//     }
// }
// request.send();


let timetableData = new Map();
let electivesData = new Map();

function getDataOnLoad() {
    getAPIinfo("http://localhost:1000/api/v1/timetable", timetableData);
    getAPIinfo("http://localhost:1000/api/v1/timetable/timeslot" + "/" + accountID, electivesData);
}

window.onload = getDataOnLoad;

function getAPIinfo(url, mapVar) {
    var request = new XMLHttpRequest()
    request.open("GET", url)
    request.onreadystatechange = function() {
        if (this.readyState === 4 && this.status === 200) {
            var data = JSON.parse(this.response)
            for (let key in data) {
                mapVar.set(key, data[key]);
            }
        } else if (this.readyState === 4 && this.status !== 200) {
            console.error("An error occurred while fetching the data: " + this.status);
        }
    }
    request.send();
}