CREATE USER 'user'@'localhost' IDENTIFIED BY 'password';
GRANT ALL ON *.* TO 'user'@'localhost';

DROP database timetable_db;

CREATE database timetable_db;
USE timetable_db;

CREATE TABLE Timetable (accountID varchar(10) NOT NULL PRIMARY KEY, studentName VARCHAR(50), moduleType enum('Core', 'Elective'));

CREATE TABLE Timeslot (module_code varchar(10) NOT NULL PRIMARY KEY, slotDay varchar(15), classNumber varchar(4), classTeacherName varchar(50), classTeacherSalutation enum("Mr.", "Mrs.", "Ms.", "Dr."), classStartTime datetime, classEndTime datetime, createdbyAccountId varchar(255), moduleType enum("Core", "Elective"));
