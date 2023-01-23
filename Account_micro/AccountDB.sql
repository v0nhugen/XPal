DROP DATABASE IF EXISTS ETIASG2_Account;
CREATE DATABASE ETIASG2_Account;
USE ETIASG2_Account;
DROP TABLE IF EXISTS Account;
CREATE TABLE Account (
    AccountID varchar(255) NOT NULL,
    FirstName varchar(255) NOT NULL,
    LastName varchar(255),
    Email varchar(255) UNIQUE,
    aPassword varchar(255) NOT NULL,
    PRIMARY KEY (AccountID) 
);
INSERT INTO Account (AccountID, FirstName, LastName, Email, aPassword) values("Admin", "Admin", "", "Admin@Admin.com", "Admin");
INSERT INTO Account (AccountID, FirstName, LastName, Email, aPassword) values("S10202630", "Keane", "Travasso", "s10202630@connect.np.edu.sg", "keane");
INSERT INTO Account (AccountID, FirstName, LastName, Email, aPassword) values("S12345678", "John", "Doe", "s12345678@connect.np.edu.sg", "password");