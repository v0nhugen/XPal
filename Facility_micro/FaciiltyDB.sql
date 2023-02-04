CREATE DATABASE IF NOT EXISTS facility_db; 

USE facility_db; 

SET SQL_SAFE_UPDATES = 0;

DROP TABLE IF EXISTS booking;
DROP TABLE IF EXISTS facility;


CREATE TABLE booking (
  ID varchar(30) NOT NULL,
  StudentID varchar(20) NOT NULL,
  FacilityID varchar(20) NOT NULL,
  StartTime datetime NOT NULL,
  EndTime datetime NOT NULL,
  BookingValidity enum('pending','completed') NOT NULL,
  PRIMARY KEY (ID),
  UNIQUE KEY FacilityID (FacilityID,StartTime,EndTime)
);

CREATE TABLE facility (
  ID varchar(30) NOT NULL,
  Facility varchar(30) DEFAULT NULL,
  Description varchar(30) DEFAULT NULL,
  Capacity int DEFAULT NULL,
  PRIMARY KEY (ID)
);

INSERT INTO facility (ID, Facility, Description, Capacity) values("F123", "XP Gym", "Gym Your Worries Away!", 30);
INSERT INTO facility (ID, Facility, Description, Capacity) values("F987", "XP Swimming Pool", "Go For a Swim or Drown!", 20);