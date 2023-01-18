CREATE USER 'user'@'localhost' IDENTIFIED BY 'password';
GRANT ALL ON *.* TO 'user'@'localhost';

DROP database timetable_db;

CREATE database timetable_db;
USE timetable_db;