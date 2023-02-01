var studentId = localStorage.accountKey;
studentId = 'S10206567D'
var orderUrl = `http://localhost:5884/order/history/${studentId}`
let request = new XMLHttpRequest()
var orderList = []
function getAllOrders(){
    let errorHtml = `  <div class="row justify-content-center mt-2">
    <div class="alert alert-dark" role="alert">
        <span class="font-weight-bold text-align-center"> <h5>Oops! No Orders found! Hurry up order something now!</h5> </span>
    </div>
</div>`
    var tableHtml = ``
    request.open("GET",orderUrl);
    request.send();
    request.onload = function(){
        if (this.status == 200){
            orderList = JSON.parse(this.response)["Order History"]
            console.log(orderList)

        }
        if (orderList.length == 0){
            console.log("lol")
            document.getElementById("order-history-container").innerHTML = errorHtml
        }else{
            let dtFormat = new Intl.DateTimeFormat('en-US',{
                day: "2-digit",
                month: "short",
                year:"2-digit",
                hour: "2-digit",
                minute:"2-digit",
                second:"2-digit"
            })
            for (let o=0;o<orderList.length;o++){
                let fontColor = ""
                switch(orderList[o]["OrderStatus"]){
                    case ("CONFIRMED"):
                        fontColor = 'text-primary';
                        break;
                    case("PREPARING"):
                        fontColor = 'text-danger';
                        break;
                    case("READY FOR COLLECTION"):
                        fontColor = 'text-warning';
                        break;
                    case("COLLECTED"):
                        fontColor = 'text-success';
                        break;
                }
                orderDate = new Date(orderList[o]["OrderTime"])
                tableHtml +=  `<tr class= 'text-align-center'>
                <th scope="row">${orderList[o]["OrderID"]}</th>
                <td>${orderList[o]["MerchantName"]}</td>
                <td class='${fontColor} font-weight-bold'>${orderList[o]["OrderStatus"]}</td>
                <td>${dtFormat.format(orderDate)}</td>
                <td>$${parseFloat(orderList[o]["TotalAmount"]).toFixed(2)}</td> </tr>`
            }
            
            document.getElementById("orderHistoryTableBody").innerHTML = tableHtml
        }
    
    }
}
function checkAccount(){
    accountKey = localStorage.accountKey
    var content = document.getElementById("cT")
    var contentAdmin = document.getElementById("cTA")

    var accountContent = document.getElementById("contentBox")

    if (accountKey == "admin"){
        //content.innerHTML = ""
        // contentAdmin.innerText = "🔑 XPAL Admin: Account 🔑"
        listAccounts()
    } else {
        //content.innerHTML = "XPAL Portal: Account"
        //contentAdmin.innerText = ""

        //accountContent.innerHTML = "your html"
    }

  //       accountDetails()
}