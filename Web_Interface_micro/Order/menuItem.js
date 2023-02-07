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
$(function(){
  $("#nav-placeholder").load("../nav.html");
});

let studentId ="" 
if (localStorage.accountKey !="admin"){
  studentId = localStorage.accountKey;
}
let merchantName = localStorage.getItem("merchantName");
let sendOrderBtn = document.getElementById("sendOrderBtn");
sendOrderBtn.disabled = true;
document.getElementById("merchant-name-header").innerHTML = `<h3 class = 'text-align-center'> Menu for ${merchantName} </h3>`;
var orderItemList = []
let menuHtml = localStorage.getItem("menuItems")
let url = "http://35.186.158.238:5884/order" 
      function checkAccount(){
          accountKey = localStorage.accountKey
          var content = document.getElementById("cT")
          var contentAdmin = document.getElementById("cTA")

          var accountContent = document.getElementById("contentBox")

          if (accountKey == "admin"){
              //content.innerHTML = ""
              // contentAdmin.innerText = "🔑 XPAL Admin: Account 🔑"
              
          } else {
              //content.innerHTML = "XPAL Portal: Account"
              //contentAdmin.innerText = ""

              //accountContent.innerHTML = "your html"
          }
      }
      //accountDetails()
      
      
  function loadMenuItems(){
  
  var menuTable = document.querySelector("#menuItem table#menu tbody")
  menuTable.innerHTML = menuHtml;
  }
  function sendNewOrder(){
    
    let totalOrderAmount = document.getElementById("subtotal").innerText.slice(1);
    if (parseFloat(totalOrderAmount) == 0.00){
      alert("Please select at least one item")
    }else{
        var jsonInfo = { //empty json body
            "New Order": {
            "Items":[

            ]
                }
            }
        
        let postUrl = url + "/info"+"?merchantName="+merchantName+"&studentId="+studentId;
        let request = new XMLHttpRequest();
        request.open("POST",postUrl);
        
        console.log(orderItemList)
        for (oi=0;oi<orderItemList.length;oi++){
            
            let currentItem = {
                "ItemDescription":orderItemList[oi].ItemDescription,
                "UpsizeOption":orderItemList[oi].UpsizeOption,
                "Quantity":orderItemList[oi].Quantity,
                "ItemAmount":orderItemList[oi].ItemAmount
            };
            
            jsonInfo["New Order"]["Items"].push(currentItem);
        }
        
        console.log(jsonInfo)
        request.send(JSON.stringify(jsonInfo));
        request.onload = function(){
            if (request.status == 201){
              console.log("hi")
              document.getElementById("sendOrderBtn").innerText = "Order Sent Successfully!";
                $("#calculateTotal").hide();
                document.getElementById("sendOrderBtn").disabled = true;
                window.location.href = "../Order/orderHistory.html";
            }
        }
    }
  }
  function calculateOrderTotal(){
    orderItemList = [] //reset the array whenever user add/remove items to avoid repetition of items
    let menuList =JSON.parse(localStorage.getItem("menuList"));
  
    var order_subTotal = 0;
    let quantityInputs = document.getElementsByName("itemQty");
    let itemTotalList = document.getElementsByClassName("itemTotalAmount");
    let itemCheckBoxInputs = document.getElementsByClassName("itemCheckBox");

    for( var i = 0; i < quantityInputs.length;i++){
    
      var currentItemTotal = 0.00
      if(!menuList[i]["UpsizeOption"]){ //non-upsize items
        console.log(quantityInputs[i].value)
        currentItemTotal = menuList[i]["Price"]* parseFloat(quantityInputs[i].value)
        itemTotalList[i].value = currentItemTotal
      }
      else{
        if (itemCheckBoxInputs[i].checked){
          currentItemTotal = menuList[i]["UpsizePrice"]* parseFloat(quantityInputs[i].value);
          itemTotalList[i].value = currentItemTotal;
          menuList[i]["UpsizeOption"] = true;
        }
        else{
          currentItemTotal = menuList[i]["Price"]* parseFloat(quantityInputs[i].value);
          itemTotalList[i].value = currentItemTotal;
          menuList[i]["UpsizeOption"] = false;
        }
        
      }
      if (quantityInputs[i].value == ""){ // set blank quantity inputs to zero
        quantityInputs[i].value = 0
    }else{//item is selected
        oi = new OrderItem(menuList[i]["ItemDescription"],Boolean(menuList[i]["UpsizeOption"]),parseInt(quantityInputs[i].value),currentItemTotal);
        orderItemList.push(oi)
    }
      order_subTotal += parseFloat(itemTotalList[i].value)
    }
  
    document.getElementById("subtotal").innerText = "$" + (order_subTotal).toFixed(2).toString()
    if (orderItemList.length > 0){
      sendOrderBtn.disabled = false;
    }
  }   
