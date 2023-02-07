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
let userModes = ["ADMIN","MERCHANT"]
let currentMode = ""; 
let merchantNameSession = "";
var order_microservice_url = "http://35.186.158.238:5884/order"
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
      currentMode = userModes[1];
        // contentAdmin.innerText = "🔑 XPAL Admin: Account 🔑"
        //listAccounts()
    } else {
      currentMode = ""
      $('#searchForm .input-group').hide()
      $('input#searchBox').show();
      $('.alert-danger').show();
      $('#searchBtn').show();
      $('#uploadItemLink').hide();
      $("#toggleBtn").hide();
        //content.innerHTML = "XPAL Portal: Account"
        //contentAdmin.innerText = ""

        //accountContent.innerHTML = "your html"
    }

  //       accountDetails()
}

//ADMIN FUNCTIONS
function switchToAdminMode(element){
  currentMode = userModes[0];
  $('#newMerchantBtn').show();
  element.innerText = "Switch to Merchant Mode";
  element.className = "btn btn-danger";
  element.setAttribute('onclick','javascript:switchToMerchantMode(this)');
} 
function switchToMerchantMode(element){
  currentMode = userModes[1];
  element.innerText = "Switch to Admin Mode";
  element.className = "btn btn-dark";
  element.setAttribute('onclick','javascript:switchToAdminMode(this)');
  $('#newMerchantBtn').hide();
  $('#addNewItemLink').hide();
  $('uploadItemLink button').hide();
}
function addNewMerchant(){
  let merchantName = document.getElementById("merchantNameInput").value;
  let merchantHalalStatus ='';
  if (document.getElementById("nonHalalInput").checked){
    merchantHalalStatus = false;
  }else if(document.getElementById("halalInput").checked){
    merchantHalalStatus = true;
  }
  let merchantCuisine = document.getElementById("merchantCuisineInput").value !="Not Available"? document.getElementById("merchantCuisineInput").value:"";
  if (merchantCuisine == "Others"){
    merchantCuisine = document.getElementById("merchantCuisineInputOthers").value
  }
  let merchantLocation = document.getElementById("merchantLocationInput").value;
  let jsonBody = {
    "MerchantName": merchantName,
    "HalalStatus":merchantHalalStatus,
    "Cuisine": merchantCuisine,
    "MerchantLocation":merchantLocation
  }
  let request = new XMLHttpRequest();
  request.open("POST",order_microservice_url+"/merchant");
  request.send(JSON.stringify(jsonBody))
  request.onload = function(){
    if (request.status == 201){
      alert("Successfully added merchant:" + merchantName +". Please add menu items.")
    }else if(request.status == 500){
      alert("Error adding Merchant to Database. Please ensure all the fields are entered.")
    }
  }
}
//MERCHANT FUNCTIONS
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
  if(currentMode == userModes[1]){
    $("#addNewItemLink").hide();  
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
        $('#no-order-banner').show();
        $('#merchantBanner .alert-danger').removeClass('d-none');
        document.getElementById("no-order-banner").innerText = `No orders found for ${selectElement.value}. Please wait and refresh the menu :)`
        $("#orderListAccordion").hide();
        
      }
    }
  }
 
  else if (currentMode == userModes[0]){
    merchantNameSession = selectElement.value
    request.open('GET',order_microservice_url+"/merchant/menu?merchantName="+selectElement.value);
    request.send();
    let menuHtml = ""
    request.onload = function(){
      if (request.status == 404){//no items found in menu
        document.getElementById("no-order-banner").innerText = `No menu items found for ${selectElement.value}. Please add some items to the menu :)`
        $('#no-order-banner').show();
        $('#merchantBanner .alert-danger').removeClass('d-none');
      }else if (request.status == 200){
        $('#no-order-banner').hide();
        let menu = JSON.parse(request.response)["Items"]
        console.log(menu);
        for (let i=0;i<menu.length;i++){
          
          let mi = new MenuItem(menu[i]["ItemDescription"],parseFloat(menu[i]['Price']).toFixed(2),menu[i]['UpsizeOption'],parseFloat(menu[i]['UpsizePrice']).toFixed(2))
          menuHtml += mi.UpsizeOption? ` <tr>
          <th scope="row" class="bg-dark">${i+1}</th>
          <td class="bg-primary">${mi.ItemDescription}</td>
          <td class="bg-secondary">$ ${mi.Price}</td>
          <td class="bg-success">Available</td>
          <td class="bg-warning">$ ${mi.UpsizePrice}</td>

          </tr>`: ` <tr>
          <th scope="row" class="bg-dark">${i+1}</th>
          <td class="bg-primary">${mi.ItemDescription}</td>
          <td class="bg-secondary">$ ${mi.Price}</td>
          <td class="bg-danger">Not Available</td>
          <td class="bg-warning">Not Available</td>
          </tr>`;

        }
        let tablehtml = `<table class="table table-borderless" id = "menu">
        <thead class="bg-dark text-center" >
          <tr class="">
            <th class="text-light" scope="col">Item No</th>
            <th class="text-light" scope="col">Item Description</th>
            <th class="text-light" scope="col">Unit Price</th>
            <th class="text-light" scope="col">Upsize Available</th>
            <th class="text-light" scope="col">Upsize Price</th>
          </tr>
        </thead>
        <tbody class="text-center text-light font-weight-bold">
          ${menuHtml}
        </tbody>
      </table>`;
        document.querySelector("#merchantBanner div").innerHTML = tablehtml;
      }
      $("#addNewItemLink").show();
    }
}
}

function addNewItem(){
  $("#uploadItemLink").show();
  if ($("table#menu").length > 0){//table exists in DOM
    let rowHtml =  `<tr class = "newItemEntry">
      <th scope="row" class="bg-dark">New Item</th>
      <td class="bg-primary"><div class="input-group input-group-sm" id="">
    <input type="text" class="form-control text-center newItemDescriptionInput" aria-label="Small" aria-describedby="inputGroup-sizing-sm" placeholder="e.g. Chicken Chop Rice">
</div></td>
<td class="bg-secondary"><div class="input-group input-group-sm" id="">
    <input type="text" class="form-control text-center newItemPriceInput" onchange="javascript:validateItemInputs()" aria-label="Small" aria-describedby="inputGroup-sizing-sm" placeholder="e.g. 3.50">
</div></td>
<td class="bg-success"><div class="input-group input-group-sm">
<select class="custom-select text-center upsizeSelectListInput" id="" onchange = "javascript:toggleUpsizeOption(this)"placeholder="Upsize Available?">
    <option value="true">Available</option>
    <option value="false" selected>Not Available</option>
  </select></div></td>
<td class="bg-warning"><div class="input-group input-group-sm">
    <input type="text" class="form-control text-center upsizePriceInput" aria-label="Small" id =""  placeholder="e.g. 7.00" aria-describedby="inputGroup-sizing-sm">
</div></td>
    </tr>`
    $("table#menu tbody").append(rowHtml)
  }else{
    let tablehtml = `<table class="table table-borderless" id = "menu">
    <thead class="bg-dark text-center" >
      <tr class="">
        <th class="text-light" scope="col">Item No</th>
        <th class="text-light" scope="col">Item Description</th>
        <th class="text-light" scope="col">Unit Price</th>
        <th class="text-light" scope="col">Upsize Available</th>
        <th class="text-light" scope="col">Upsize Price</th>
      </tr>
    </thead>
    <tbody class="text-center text-light font-weight-bold">
      
    </tbody>
  </table>`;
    document.querySelector("#merchantBanner div").innerHTML = tablehtml;

  }
}
function toggleUpsizeOption(element){
  if(element.value == "false"){
    document.getElementsByClassName("upsizePriceInput").disabled = true;
    document.getElementsByClassName("upsizePriceInput").placeholder ="";
  }else{  
    document.getElementsByClassName("upsizePriceInput").disabled =false;
    document.getElementsByClassName("upsizePriceInput").placeholder ="e.g. 7.00";
  }
}
function validateItemInputs(){

 $("#uploadItemLink .btn").removeAttr('disabled'); 
  
}
function uploadItemEntry(){
  var itemEntryList = [];
  var itemDescriptionList = document.getElementsByClassName("newItemDescriptionInput");
  var itemPriceList = document.getElementsByClassName("newItemPriceInput");
  var itemUpsizeOptionList = document.getElementsByClassName("upsizeSelectListInput");
  var itemUpsizePriceList = document.getElementsByClassName("upsizePriceInput");
  for (let item=0; item < itemDescriptionList.length;item++){
    var menuItem = new MenuItem();
    menuItem.ItemDescription = itemDescriptionList[item].value;
    menuItem.Price =  parseFloat(itemPriceList[item].value);
    if (itemUpsizeOptionList[item].value == "true"){
      menuItem.UpsizeOption = true;
      console.log(parseFloat(itemUpsizePriceList[item].value));
      menuItem.UpsizePrice = parseFloat(itemUpsizePriceList[item].value);
    }else{
      menuItem.UpsizeOption = false;
      menuItem.UpsizePrice = 0.00
    }
    itemEntryList.push(menuItem)
  }
  var request = new XMLHttpRequest();
  request.open('POST',order_microservice_url+"/merchant/menu?merchantName="+merchantNameSession)
  var jsonBody = {
    
  }; 
  var array = []
  for (let item=0; item < itemEntryList.length; item++){
    console.log(itemEntryList[item].Price,itemEntryList[item].UpsizePrice)
    var itemBody = {"ItemDescription": itemEntryList[item].ItemDescription,
    "Price": itemEntryList[item].Price,
    "UpsizeOption": itemEntryList[item].UpsizeOption,
    "UpsizePrice": itemEntryList[item].UpsizePrice}
    array.push(itemBody);
  }
  jsonBody = array;
  console.log(jsonBody)
  request.send(JSON.stringify(jsonBody));
  request.onload = function(){
    if (request.status == 201){
      alert(itemEntryList.length.toString()+" items successfully added to menu.")
    }else if(request.status == 500 || request.status == 409 ){
      alert("Error, please check if all the necessary fields are provided and existing menu items are not provided.")
    } 
  }
  console.log(itemEntryList)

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
            <td class="bg-danger">Not Available</td>
            <td class="bg-warning">Not Available</td>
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

