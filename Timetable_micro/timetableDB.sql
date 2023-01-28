DROP database if exists timetable_db;
CREATE database timetable_db;
USE timetable_db;

# Creating Tables
# CREATE TABLE Timetable (accountID varchar(10) NOT NULL PRIMARY KEY, studentName varchar(255));
CREATE TABLE Timeslot (ID varchar(3), module_code varchar(10) NOT NULL, PRIMARY KEY(ID, module_code), slotDay varchar(15), classNumber varchar(6), module_name varchar(255), classTeacherName varchar(50), classTeacherSalutation enum("Mr.", "Mrs.", "Ms.", "Mdm.", "Dr."), classStartTime time, classEndTime time, createdbyAccountId varchar(255), moduleType enum("Core", "Elective", "PLP", "Student"));
CREATE TABLE ModulesTaken (ID varchar(3), accountID varchar(10) NOT NULL, module_code varchar(6), PRIMARY KEY(accountID, module_code), module_name varchar(255), classNumber varchar(6));

# Creating Rows for Timeslot
INSERT INTO Timeslot (ID, module_code, slotDay, classNumber, module_name, classTeacherName, classTeacherSalutation, classStartTime, classEndTime, createdbyAccountId, moduleType) VALUES("1", "DUX", "Wed", "D03", "Design User Experience", "Wong", "Mdm.", "10:00:00", "12:00:00", "Admin", "Elective");
INSERT INTO Timeslot (ID, module_code, slotDay, classNumber, module_name, classTeacherName, classTeacherSalutation, classStartTime, classEndTime, createdbyAccountId, moduleType) values("2", "PCG", "Mon", "IT01", "Pastoral Care", "Diaz", "Mr.", "14:00:00", "16:00:00", "Admin", "Core");
INSERT INTO Timeslot (ID, module_code, slotDay, classNumber, module_name, classTeacherName, classTeacherSalutation, classStartTime, classEndTime, createdbyAccountId, moduleType) values("3", "CCL", "Fri", "CCL01", "Connecting with Communities - Local", "Tan", "Ms.", "14:00:00", "16:00:00", "Admin", "PLP");
INSERT INTO Timeslot (ID, module_code, slotDay, classNumber, module_name, classTeacherName, classTeacherSalutation, classStartTime, classEndTime, createdbyAccountId, moduleType) values("4", "SM", "Mon", "SM", "Complete Tutorials", "Keane", "Mr.", "18:00:00", "22:00:00", "S10202630", "Student");

# Creating Rows for ElectivesTaken
INSERT INTO ModulesTaken (ID, accountID, module_code, module_name, classNumber) VALUES("1", "S10202630", "DUX", "Design User Experience", "D03");
INSERT INTO ModulesTaken (ID, accountID, module_code, module_name, classNumber) VALUES("2", "S10202630", "PCG", "Pastoral Care", "IT01");
INSERT INTO ModulesTaken (ID, accountID, module_code, module_name, classNumber) VALUES("3", "S10202630", "CCL", "Connecting with Communities - Local", "CCL01");
INSERT INTO ModulesTaken (ID, accountID, module_code, module_name, classNumber) VALUES("4", "S10202630", "SM", "Complete Tutorials", "IT01");
INSERT INTO ModulesTaken (ID, accountID, module_code, module_name, classNumber) VALUES("5", "S98765432", "CCL", "Connecting with Communities - Local", "CCL01");