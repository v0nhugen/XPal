DROP DATABASE IF EXISTS ETIASG2_Account;
CREATE DATABASE ETIASG2_Account;
USE ETIASG2_Account;
DROP TABLE IF EXISTS Account;
CREATE TABLE Account (
    AccountID varchar(255) NOT NULL UNIQUE,
    FirstName varchar(255) NOT NULL,
    LastName varchar(255),
    Email varchar(255),
    Password varchar(255) NOT NULL,
    PRIMARY KEY (AccountID) 
);
INSERT INTO Account (AccountID, FirstName, LastName, Email, Password) values("admin", "Admin", "-", "Admin@support-connect.np.edu.sg", "admin");
INSERT INTO Account (AccountID, FirstName, LastName, Email, Password) values("S10202630", "Keane", "Travasso", "s10202630@connect.np.edu.sg", "keane");
INSERT INTO Account (AccountID, FirstName, LastName, Email, Password) values("S12345678", "John", "Doe", "s12345678@connect.np.edu.sg", "password");
INSERT INTO Account (AccountID, FirstName, LastName, Email, Password) values("S29364234", "Tess", "Ting", "S29364234@connect.np.edu.sg", "password");
INSERT INTO Account (AccountID, FirstName, LastName, Email, Password) values("S07834503", "Jane", "Doe", "S07834503@connect.np.edu.sg", "password");