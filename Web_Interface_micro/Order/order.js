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

   // var contentAdmin = document.getElementById("cTA")

    var accountContent = document.getElementById("contentBox")

    if (accountKey == "admin"){
      //content.innerHTML = ""
      document.getElementById("merchantSelectList").innerHTML = ""
      generateMerchantDropDown();
      
        // contentAdmin.innerText = "🔑 XPAL Admin: Account 🔑"
        //listAccounts()
    } else {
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

function generateOrderList(selectElement){
  let request = new XMLHttpRequest();
  request.open("GET",order_microservice_url+`/info?merchantName=${selectElement.value}`)
  request.send();
  request.onload = function(){
    if (request.status == 200){
      console.log(this.response)
    }else if (request.status = 204){
      document.querySelector("#merchantBanner div").innerHTML = `<div class = "alert alert-danger" role = "alert"> ${this.response}</div>`
    }
  }
}

//STUDENT FUNCTIONS
function loadAllMerchants(){
    var request = new XMLHttpRequest();
    let merchantDiv = document.getElementById("merchantList");
    var url = order_microservice_url+"/order/merchant";
    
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
    
    var url = merchantName != "" ? order_microservice_url+"/order/merchant/menu"+"?merchantName="+merchantName:order_microservice_url+"/order/merchant/menu";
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
