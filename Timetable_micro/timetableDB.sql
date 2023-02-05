DROP database if exists timetable_db;
CREATE database timetable_db;
USE timetable_db;

# Creating Tables
# CREATE TABLE Timetable (accountID varchar(10) NOT NULL PRIMARY KEY, studentName varchar(255));
CREATE TABLE Timeslot (ID varchar(3), module_code varchar(10) NOT NULL, PRIMARY KEY(ID, module_code), slotDay varchar(15), classNumber varchar(6), module_name varchar(255), classTeacherName varchar(50), classTeacherSalutation enum("Mr.", "Mrs.", "Ms.", "Mdm.", "Dr."), classStartTime time, classEndTime time, createdbyAccountId varchar(255), moduleType enum("Core", "Elective", "PLP", "Student"));
CREATE TABLE ModulesTaken (ID varchar(3), accountID varchar(10) NOT NULL, module_code varchar(10), PRIMARY KEY(accountID, module_code), module_name varchar(255), classNumber varchar(6));

#===============================[Creating Rows for Timeslot]===============================#
# Admin Initiated
INSERT INTO Timeslot (ID, module_code, slotDay, classNumber, module_name, classTeacherName, classTeacherSalutation, classStartTime, classEndTime, createdbyAccountId, moduleType) VALUES("1", "DUX", "Wed", "D03", "Design User Experience", "Wong", "Mdm.", "10:00:00", "12:00:00", "Admin", "Elective");
INSERT INTO Timeslot (ID, module_code, slotDay, classNumber, module_name, classTeacherName, classTeacherSalutation, classStartTime, classEndTime, createdbyAccountId, moduleType) VALUES("2", "DUX", "Wed", "D02", "Design User Experience", "Lim", "Mr.", "08:00:00", "10:00:00", "Admin", "Elective");
INSERT INTO Timeslot (ID, module_code, slotDay, classNumber, module_name, classTeacherName, classTeacherSalutation, classStartTime, classEndTime, createdbyAccountId, moduleType) VALUES("3", "DUX", "Wed", "D01", "Design User Experience", "Timothy", "Dr.", "14:00:00", "16:00:00", "Admin", "Elective");
INSERT INTO Timeslot (ID, module_code, slotDay, classNumber, module_name, classTeacherName, classTeacherSalutation, classStartTime, classEndTime, createdbyAccountId, moduleType) VALUES("4", "DST", "Thu", "DST01", "Data Science Techniques", "Teo", "Dr.", "14:00:00", "16:00:00", "Admin", "Elective");
INSERT INTO Timeslot (ID, module_code, slotDay, classNumber, module_name, classTeacherName, classTeacherSalutation, classStartTime, classEndTime, createdbyAccountId, moduleType) VALUES("5", "DST", "Thu", "DST02", "Data Science Techniques", "Teo", "Dr.", "10:00:00", "12:00:00", "Admin", "Elective");
INSERT INTO Timeslot (ID, module_code, slotDay, classNumber, module_name, classTeacherName, classTeacherSalutation, classStartTime, classEndTime, createdbyAccountId, moduleType) VALUES("6", "DST", "Tue", "DST03", "Data Science Techniques", "Teo", "Dr.", "10:00:00", "12:00:00", "Admin", "Elective");
INSERT INTO Timeslot (ID, module_code, slotDay, classNumber, module_name, classTeacherName, classTeacherSalutation, classStartTime, classEndTime, createdbyAccountId, moduleType) values("7", "PCG", "Mon", "IT01", "Pastoral Care", "Diaz", "Mr.", "14:00:00", "16:00:00", "Admin", "Core");
INSERT INTO Timeslot (ID, module_code, slotDay, classNumber, module_name, classTeacherName, classTeacherSalutation, classStartTime, classEndTime, createdbyAccountId, moduleType) values("8", "CCL", "Fri", "CCL01", "Connecting with Communities - Local", "Tan", "Ms.", "14:00:00", "16:00:00", "Admin", "PLP");

# Student Initiated
INSERT INTO Timeslot (ID, module_code, slotDay, classNumber, module_name, classTeacherName, classTeacherSalutation, classStartTime, classEndTime, createdbyAccountId, moduleType) values("10", "S10202630", "Mon", "SM0001", "Complete Tutorials", "Keane", "Mr.", "18:00:00", "22:00:00", "S10202630", "Student");
INSERT INTO Timeslot (ID, module_code, slotDay, classNumber, module_name, classTeacherName, classTeacherSalutation, classStartTime, classEndTime, createdbyAccountId, moduleType) values("11", "S98765432", "Thu", "SM0002", "Computer Club EXCO Meeting", "Donut", "Mr.", "17:30:00", "19:30:00", "S98765432", "Student");


#===============================[Creating Rows for ElectivesTaken]===============================#
# S10202630
INSERT INTO ModulesTaken (ID, accountID, module_code, module_name, classNumber) VALUES("1", "S10202630", "DUX", "Design User Experience", "D03"); # Wed
INSERT INTO ModulesTaken (ID, accountID, module_code, module_name, classNumber) VALUES("2", "S10202630", "PCG", "Pastoral Care", "IT01"); # Mon
INSERT INTO ModulesTaken (ID, accountID, module_code, module_name, classNumber) VALUES("3", "S10202630", "CCL", "Connecting with Communities - Local", "CCL01"); # Fri
INSERT INTO ModulesTaken (ID, accountID, module_code, module_name, classNumber) VALUES("4", "S10202630", "S10202630", "Complete Tutorials", "SM0001"); # Mon
INSERT INTO ModulesTaken (ID, accountID, module_code, module_name, classNumber) VALUES("6", "S10202630", "DST", "Design Science Techniques", "DST03"); # Tue

# S98765432
INSERT INTO ModulesTaken (ID, accountID, module_code, module_name, classNumber) VALUES("7", "S98765432", "DUX", "Design User Experience", "D01");
INSERT INTO ModulesTaken (ID, accountID, module_code, module_name, classNumber) VALUES("8", "S98765432", "CCL", "Connecting with Communities - Local", "CCL01");
INSERT INTO ModulesTaken (ID, accountID, module_code, module_name, classNumber) VALUES("9", "S98765432", "DST", "Design Science Techniques", "DST03");
