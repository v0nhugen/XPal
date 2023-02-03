DROP DATABASE IF EXISTS order_db;
CREATE DATABASE order_db;
USE order_db; 
-- Tables: Merchant, MenuItem, Order,OrderItem
-- cuisine category and upsizeOption for each MenuItem maybe optional 
DROP TABLE IF EXISTS Merchant;
CREATE TABLE Merchant (
MerchantID INT NOT NULL AUTO_INCREMENT UNIQUE,
MerchantName VARCHAR(30) NOT NULL,
-- true represents HALAL, false represents NON-HALAL
HalalStatus BOOL NOT NULL,
Cuisine VARCHAR(10) default null, 
MerchantLocation VARCHAR(15) NOT NULL,
PRIMARY KEY (MerchantID),
CONSTRAINT CHECK (MerchantLocation IN ('Makan Place','Food Club','Munch'))
);

DROP TABLE IF EXISTS MenuItem;
CREATE TABLE MenuItem(
ItemID INT UNIQUE AUTO_INCREMENT, 
ItemDescription VARCHAR(50) NOT NULL unique,
Price FLOAT NOT NULL,
UpsizeOption BOOL,
UpsizePrice FLOAT NULL,
MerchantID INT NULL,
PRIMARY KEY (ItemID),
FOREIGN KEY (MerchantID) REFERENCES Merchant(MerchantID),
CONSTRAINT CHECK (Price BETWEEN 0.00 and 100.00),
CONSTRAINT CHECK (UpsizePrice BETWEEN 0.00 and 100.00)
);

DROP TABLE IF EXISTS Orders;
CREATE TABLE Orders (
OrderID INT UNIQUE auto_increment NOT NULL,
OrderStatus VARCHAR(20) NOT NULL,
MerchantID INT NULL,
OrderTime datetime NOT NULL,
TotalAmount FLOAT NULL,
StudentId VARCHAR(10) NOT NULL,
PRIMARY KEY (OrderID),
FOREIGN KEY (MerchantID) REFERENCES Merchant(MerchantID),
CHECK (OrderStatus IN ('CONFIRMED','PREPARING','READY FOR COLLECTION','COLLECTED')),
CHECK(YEAR(OrderTime)>2020 AND YEAR(OrderTime)<2099),
CHECK(TotalAmount > 0.00)
);

-- OrderID,ItemID form a composite key 
-- ItemAmount is the total for that item

DROP TABLE IF EXISTS OrderItem;
CREATE TABLE OrderItem(
ItemID INT NOT NULL, 
OrderID INT NOT NULL,
Quantity INT NOT NULL,
ItemAmount FLOAT NOT NULL,
UpsizeOption BOOL NOT NULL,
PRIMARY KEY (OrderID,ItemID), 
FOREIGN KEY (OrderID) REFERENCES Orders(OrderID),
FOREIGN KEY (ItemID) REFERENCES MenuItem(ItemID),
CHECK (Quantity >0),
CHECK (ItemAmount > 0.00) 
);

INSERT INTO MERCHANT(MerchantName, HalalStatus, Cuisine, MerchantLocation) VALUES('Chicken Rice', '1', 'Asian', 'Makan Place');
INSERT INTO MERCHANT(MerchantName, HalalStatus, Cuisine, MerchantLocation) VALUES('Mala Hotpot', '0', 'Chinese', 'Munch');
INSERT INTO MERCHANT(MerchantName, HalalStatus, Cuisine, MerchantLocation) VALUES('Creamy duck', '1', 'Desserts', 'Food Club');

INSERT INTO MenuItem(ItemDescription, Price, UpsizeOption, UpsizePrice, MerchantID) VALUES ('Plain Waffle', 1.3, 0, 0, 3);
INSERT INTO MenuItem(ItemDescription, Price, UpsizeOption, UpsizePrice, MerchantID) VALUES ('Choco Waffle', 1.6, 0, 0, 3);
INSERT INTO MenuItem(ItemDescription, Price, UpsizeOption, UpsizePrice, MerchantID) VALUES ('Corn Cup', 2.5, 1, 4, 3);
INSERT INTO MenuItem(ItemDescription, Price, UpsizeOption, UpsizePrice, MerchantID) VALUES ('Roasted chicken rice', 2.8, 1, 4.5, 1);
INSERT INTO MenuItem(ItemDescription, Price, UpsizeOption, UpsizePrice, MerchantID) VALUES ('Lemon chicken rice', 3.50, 1, 5.00, 1);
INSERT INTO MenuItem(ItemDescription, Price, UpsizeOption, UpsizePrice, MerchantID) VALUES ('chicken hotpot set', 7.50, 1, 9.60, 2);
INSERT INTO MenuItem(ItemDescription, Price, UpsizeOption, UpsizePrice, MerchantID) VALUES ('beef hotpot set', 6.50,1, 8.90, 2);

INSERT INTO Orders (OrderStatus, MerchantID, OrderTime, TotalAmount, StudentId) VALUES('COLLECTED', 3, '2023-01-27 17:26:49', 9.00, 'S10206567D');
INSERT INTO Orders (OrderStatus, MerchantID, OrderTime, TotalAmount, StudentId) VALUES('CONFIRMED', 1, '2023-01-29 12:09:34', 15.60, 'S10206567D');
INSERT INTO OrderItem (ItemID, OrderID, Quantity, ItemAmount, UpsizeOption) VALUES (1, 1, 2, 2.60, 0);
INSERT INTO OrderItem (ItemID, OrderID, Quantity, ItemAmount, UpsizeOption) VALUES (2, 1, 4, 6.40, 0);
INSERT INTO OrderItem (ItemID, OrderID, Quantity, ItemAmount, UpsizeOption) VALUES (5, 2, 2, 5.60, 0);
INSERT INTO OrderItem (ItemID, OrderID, Quantity, ItemAmount, UpsizeOption) VALUES (6, 2, 2, 10, 1);
USE order_db; 
SELECT * FROM Merchant;
SELECT * FROM MenuItem;
SELECT * FROM Orders;
SELECT * FROM OrderItem;

