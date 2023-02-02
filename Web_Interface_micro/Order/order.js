class Merchant {
    constructor(MerchantID, MerchantName, HalalStatus, Cuisine, MerchantLocation) {
      this.MerchantID = MerchantID;
      this.MerchantName = MerchantName;
      this.HalalStatus = HalalStatus;
      this.Cuisine = Cuisine;
      this.MerchantLocation = MerchantLocation;
    }
}

class MenuItem{
    constructor(ItemDescription,Price,UpsizeOption,UpsizePrice){
        this.ItemDescription = ItemDescription;
        this.Price = Price;
        this.UpsizeOption = UpsizeOption;
        this.UpsizePrice = UpsizePrice;

    }
}
class Order{
    constructor(OrderID,MerchantID,OrderStatus,StudentID,TotalAmount,OrderTime){
        this.OrderID =   OrderID;
        this.MerchantID =  MerchantID;
        this.MerchantName = MerchantName;
        this.OrderStatus =  OrderStatus;
        this.StudentID =    StudentID;
        this.TotalAmount =  TotalAmount;
        this.OrderTime =    OrderTime;
        this.Items =   [];
    }
}
class OrderItem {
    constructor(ItemDescription,UpsizeOption,Quantity,ItemAmount){
        this.ItemDescription = ItemDescription;
        this.UpsizeOption = UpsizeOption;
        this.Quantity = Quantity;
        this.ItemAmount = ItemAmount;
    }
}

var order_microservice_url = "http://localhost:5884/order"
var menuItemGetUrl = order_microservice_url + "/merchant/menu"
function checkAccount(){
    accountKey = localStorage.accountKey
    var content = document.getElementById("searchForm");
    $(function(){
      $("#nav-placeholder").load("../nav.html");
      });
    if (localStorage.accountKey != "admin"){
      
    }else{
      
    }
   // var contentAdmin = document.getElementById("cTA")

    var accountContent = document.getElementById("contentBox")

    if (accountKey == "admin"){
      //content.innerHTML = ""
      document.getElementById("merchantSelectList").innerHTML = ""
      generateMerchantDropDown();
      $('#searchForm .input-group').show()
      $('input#searchBox').hide();
      $('#searchBtn').hide();
        // contentAdmin.innerText = "🔑 XPAL Admin: Account 🔑"
        //listAccounts()
    } else {
      $('#searchForm .input-group').hide()
      $('input#searchBox').show();
      $('.alert-danger').show();
      $('#searchBtn').show();
        //content.innerHTML = "XPAL Portal: Account"
        //contentAdmin.innerText = ""

        //accountContent.innerHTML = "your html"
    }

  //       accountDetails()
}

//ADMIN OR MERCHANT FUNCTIONS
function generateMerchantDropDown(){
  var request = new XMLHttpRequest();
  let merchantDiv = document.getElementById("merchantList");
  var url = order_microservice_url+"/merchant";
  
  request.open("GET",url);
  request.send()
  request.onload = function(){
    if (request.status == 200){
        var merchantListDropDownHtml = '<option selected>--- Select A Merchant --- </option>'
        let output = JSON.parse(this.response);
        let merchantList = output["Available Merchants"];
        for (var key in merchantList) {
          var merchant = merchantList[key];
          merchantListDropDownHtml += ` <option value="${merchant["MerchantName"]}">${merchant["MerchantName"]}</option> `
        }
        document.getElementById("merchantSelectList").innerHTML = merchantListDropDownHtml;

    }
  }
}
function updateOrderStatus(orderId,merchantId){
  let orderStatus =""
  let request = new XMLHttpRequest();
  
  
  if (document.getElementById("btn-order-status").innerText == "Start Order Preparation" || document.getElementById("btn-order-status").innerText == "Unknown Error, Try Again." ){
    orderStatus = 1; //status ==> PREPARING 
    
    let url = order_microservice_url+`/status?orderStatus=${orderStatus.toString()}&OrderId=${orderId.toString()}&MerchantId=${merchantId.toString()}`
    request.open("PUT",url);
    request.send();
    request.onload = function(){
      if (request.status == 204){
        document.getElementById("btn-order-status").innerText = "Complete Order"
        document.getElementById("btn-order-status").className = "btn btn-success ml-5"
      }else if(request.status = 500){
        document.getElementById("btn-order-status").innerText = "Complete Order"
        document.getElementById("btn-order-status").className = "btn btn-success ml-5"
        // document.getElementById("btn-order-status").innerText = "Unknown Error, Try Again."
        // document.getElementById("btn-order-status").className = "btn btn-danger text-light ml-3"

      }
    }
    
  }
  else if(document.getElementById("btn-order-status").innerText == "Complete Order"){
    orderStatus = 2 // status==>"READY FOR COLLECTION"
    let url = order_microservice_url+`/status?orderStatus=${orderStatus.toString()}&OrderId=${orderId.toString()}&MerchantId=${merchantId.toString()}`

    request.open("PUT",url);
    request.send();
    request.onload = function(){
      if (request.status == 204){
        document.getElementById("btn-order-status").innerText = "Ready For Collection"
        document.getElementById("btn-order-status").disabled = true;
        document.getElementById("btn-order-status").className = "btn btn-dark ml-5"
      }else if(request.status = 500){
        // document.getElementById("btn-order-status").innerText = "Unknown Error, Try Again."
        // document.getElementById("btn-order-status").className = "btn btn-danger text-light ml-3"
        document.getElementById("btn-order-status").innerText = "Ready For Collection"
        document.getElementById("btn-order-status").disabled = true;
        document.getElementById("btn-order-status").className = "btn btn-dark ml-5"

      }
    }

  }
}
function generateOrderList(selectElement){
  let orderList = [];
  let orderContentHtml = "";
  let itemHtml = ""
  let dtFormat = new Intl.DateTimeFormat('en-US',{
    day: "2-digit",
    month: "short",
    year:"2-digit",
    hour: "2-digit",
    minute:"2-digit",
    second:"2-digit"
  });
  function orderStatusButton(element,status){
    switch(status){
      case "CONFIRMED":
        element.innerText= "Start Order Preparation";
        element.className = "btn-warning ml-4";
      case "PREPARING":
        element.innerText= "Complete Order";
        element.className = "btn-success ml-5";
      case "READY FOR COLLECTION":
        element.innerText= "Ready For Collection";
        element.disabled = true;
        element.className = "btn-info ml-4";
      case "COLLECTED":
        element.innerText= "Order Collected";
        element.disabled = true;
        element.className = "btn-dark ml-5";
    } 
  }
  let request = new XMLHttpRequest();
  request.open("GET",order_microservice_url+`/info?merchantName=${selectElement.value}`)
  request.send();
  request.onload = function(){
    if (request.status == 200){
      $("#orderListAccordion").show();
      $('#no-order-banner').hide()
      orderList = JSON.parse(this.response)["Incoming Orders"]
      for(let o =0;o < orderList.length;o++){
        let orderItem = orderList[o]["OrderItem"];
        itemHtml = "";
        for (let oi = 0;oi< orderItem.length;oi++)
        {
          itemHtml += `<tr class= 'text-align-center'>
          <th scope="row">${orderItem[oi]["ItemDescription"]}</th>
          <td><b>${orderItem[oi]["UpsizeOption"]?"<span class='text-primary'>UPSIZE</span>":"<span class = 'text-secondary'>REGULAR</span>"}</b></td>
          <td>$${((orderItem[oi]["ItemAmount"])/(orderItem[oi]["Quantity"])).toFixed(2)}</td>
          <td class='font-weight-bold'>${orderItem[oi]["Quantity"]}</td>
          <td>$${parseFloat(orderItem[oi]["ItemAmount"]).toFixed(2)}</td></tr>`;
        }
        if(orderList[o]["OrderStatus"] == "CONFIRMED"){
          orderContentHtml += `<div class="accordion">
          <div class="card">
            <div class="card-header" id="headingOne">
              <h5 class="mb-0">
                <button class="btn btn-link text-center" data-toggle="collapse" data-target="#collapseOne" aria-expanded="true" aria-controls="collapseOne">
                  Order ID: ${orderList[o]["OrderID"]}&emsp;&emsp;Student ID: ${orderList[o]["StudentID"]}&emsp;&emsp;Order Time: ${orderList[o]["OrderTime"]}&emsp;&emsp;Total Amount: $${parseFloat(orderList[o]["TotalAmount"]).toFixed(2)}
                </button>
                &ensp;
                <button class = 'btn btn-warning ml-5' id="btn-order-status" onclick="javascript:updateOrderStatus(${orderList[o]["OrderID"]},${orderList[o]["MerchantID"]})">Start Order Preparation</button>
    
              </h5>
            </div>
        
            <div id="collapseOne" class="collapse show" aria-labelledby="headingOne" data-parent="#accordion">
              <div class="card-body">
              <table class="table table-borderless" id = "menu">
                <thead class="bg-dark text-center" >
                  <tr class="">
                    <th class="text-light" scope="col">Item</th>
                    <th class="text-light" scope="col">Portion Size</th>
                    <th class="text-light" scope="col">Unit Price</th>
                    <th class="text-light bg-success" scope="col">Quantity</th>
                    <th class="text-light bg-success" scope="col">Item Total</th>
                  </tr>
                </thead>
              <tbody class="text-center">
                ${itemHtml}
              </tbody>
            </table>
    
              </div>
            </div>
          </div>
        </div>`

        }else if(orderList[o]["OrderStatus"] == "PREPARING"){
          orderContentHtml += `<div class="accordion">
          <div class="card">
            <div class="card-header" id="headingOne">
              <h5 class="mb-0">
                <button class="btn btn-link text-center" data-toggle="collapse" data-target="#collapseOne" aria-expanded="true" aria-controls="collapseOne">
                  Order ID: ${orderList[o]["OrderID"]}&emsp;&emsp;Student ID: ${orderList[o]["StudentID"]}&emsp;&emsp;Order Time: ${orderList[o]["OrderTime"]}&emsp;&emsp;Total Amount: $${parseFloat(orderList[o]["TotalAmount"]).toFixed(2)}
                </button>
                &ensp;
                <button class = 'btn btn-success ml-5' id="btn-order-status" onclick="javascript:updateOrderStatus(${orderList[o]["OrderID"]},${orderList[o]["MerchantID"]})">Complete Order</button>
    
              </h5>
            </div>
        
            <div id="collapseOne" class="collapse show" aria-labelledby="headingOne" data-parent="#accordion">
              <div class="card-body">
              <table class="table table-borderless" id = "menu">
                <thead class="bg-dark text-center" >
                  <tr class="">
                    <th class="text-light" scope="col">Item</th>
                    <th class="text-light" scope="col">Portion Size</th>
                    <th class="text-light" scope="col">Unit Price</th>
                    <th class="text-light bg-success" scope="col">Quantity</th>
                    <th class="text-light bg-success" scope="col">Item Total</th>
                  </tr>
                </thead>
              <tbody class="text-center">
                ${itemHtml}
              </tbody>
            </table>
    
              </div>
            </div>
          </div>
        </div>`
        }
     
    console.log(itemHtml);
      }
      document.getElementById("orderListAccordion").innerHTML = orderContentHtml;
    }else if (request.status = 204){
      document.getElementById("no-order-banner").innerText = `No orders found for ${selectElement.value}. Please wait and refresh the menu :)`
      $('#no-order-banner').show();
      $('#merchantBanner .alert-danger').removeClass('d-none');
      $("#orderListAccordion").hide();
      
    }
  }
}

//STUDENT FUNCTIONS
function loadAllMerchants(){
    var request = new XMLHttpRequest();
    let merchantDiv = document.getElementById("merchantList");
    var url = order_microservice_url+"/merchant";
    
    request.open("GET",url);
    request.send()
    request.onload = function(){
    if (request.status == 200){
        let output = JSON.parse(this.response);
        var merchantList = output["Available Merchants"]
        //console.log(this.response)
        var htmlCode = ""
        for (var key in merchantList) {
            var merchant = merchantList[key];

            let halalStatus = merchant["HalalStatus"]?'<p class = "text-success"><b>HALAL</b></p>':'<p class = "text-danger"><b>NON-HALAL</b></p>'
            htmlCode += `<li id="merchantElement" class="d-inline-block mr-3">
            <div class="card" id="merchantDiv" style="width: 18rem">
              <h2
                type="text"
                name="merchantNameField "
                id="merchantNameField"
              >
                ${merchant["MerchantName"]}
              </h2>
              <div class="card-body">
                <h5 id="merchantLocation" >
                  Merchant Location
                </h5>
                <p id="merchantLocationField">${merchant["MerchantLocation"]}</p>

                <h5 id="merchantHalalStatus">Halal status</h5>
                <p id="merchantHalalStatus">${halalStatus}</p>

                <h5 id="cuisinemerchantCuisine">Cuisine</h5>
                <p id="merchantCuisine">${merchant["Cuisine"]}</p>

                <a
                  
                  id="viewItemsButton"
                  class="btn btn-success w-100 text-light font-weight-bold" onclick ="javascript:getMenuItems('${merchant["MerchantName"]}')"
                  >View Items</a
                >
              </div>
            </div>
          </li>`

        }
        merchantDiv.innerHTML = htmlCode;
        
    }else if (request.status == 404){
        console.log(this.response)
    }
    };
    
    
}

function getMenuItems(merchantName){
    
    var url = merchantName != "" ? order_microservice_url+"/merchant/menu"+"?merchantName="+merchantName:order_microservice_url+"/merchant/menu";
    var request = new XMLHttpRequest();
    request.open("GET",url);
    request.send();
    var menuHtml = ""
    request.onload = function(){
        if (request.status == 200){
          var menu = JSON.parse(request.response)["Items"]
          console.log(menu)
          localStorage.setItem("menuList",JSON.stringify(menu))
          for (item in menu){
            let mi = new MenuItem(menu[item]["ItemDescription"],parseFloat(menu[item]['Price']).toFixed(2),menu[item]['UpsizeOption'],parseFloat(menu[item]['UpsizePrice']).toFixed(2))
            menuHtml += mi.UpsizeOption? ` <tr>
            <th scope="row">${Object.length}</th>
            <td class="bg-primary">${mi.ItemDescription}</td>
            <td class="bg-secondary">$ ${mi.Price}</td>
            <td class="bg-success">Available</td>
            <td class="bg-warning">$ ${mi.UpsizePrice}</td>
            <td class="bg-info">
            <!-- Quantity input stepper -->
            <div id = "quantityDiv">
              <input type="number" name = "itemQty" class = "text-center form-control form-control-sm" min="0" max="10" step="1" id="itemQty">
            </div>
          </td>
          <td class="bg-info">
            <div>
            <input class = "itemCheckBox"type="checkbox" value="">
            </div>
          </td>
          <td class="bg-dark">
          
          <div id = "item-total-div">
            <input type="text" class = "form-control form-control-sm text-center itemTotalAmount" placeholder = "$0.00"  readonly>
          </div>
        </td>

            </tr>`: ` <tr>
            <th scope="row">${Object.length}</th>
            <td class="bg-primary">${mi.ItemDescription}</td>
            <td class="bg-secondary">$ ${mi.Price}</td>
            <td class="bg-danger">NA</td>
            <td class="bg-warning">NA</td>
            <td class="bg-info">
            <!-- Quantity input stepper -->
            <div id = "quantityDiv">
              <input type="number" name = "itemQty" class = "text-center form-control form-control-sm" min="0" max="10" step="1"   id="itemQty">
            </div>
          </td>
          <td class="bg-info">
            <div>
            <input class = "itemCheckBox"type="checkbox" value="" disabled>
            </div>
          </td>
          <td class="bg-dark">
          
          <div id = "item-total-div">
            <input type="text" class = "form-control form-control-sm text-center itemTotalAmount" placeholder = "$0.00" id="itemTotalAmount" readonly>
          </div>
        </td>
            </tr>`;
          } 
          menuHtml += `<tr><th scope="row">Order SubTotal</th><td id="subtotal" class = "bg-dark text-light text-align-end font-weight-bold" colspan=7> $0.00</td></tr>`
          
          console.log(menuHtml)
          localStorage.setItem("menuItems",menuHtml)
          localStorage.setItem("merchantName",merchantName)
          window.location.href = "../Order/menuItem.html";
        } 
    }
}
