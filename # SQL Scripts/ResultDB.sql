/* 
==============================================
STEP 0: PREREQUISTE
==============================================
This step may be required if this is the first time setting up the local db.

*/
CREATE USER 'user'@'localhost' IDENTIFIED BY 'password';
GRANT ALL ON *.* TO 'user'@'localhost'

/* 
==============================================
STEP 1: CREATING DATABASE
==============================================
When connected to the localdb, please run 'create database results_db' first
before running 'use results_db'

*/
create database results_db

use results_db

/* 
==============================================
STEP 2: CREATING MODULE TABLE
==============================================
*/
CREATE TABLE Module(
	mod_code varchar(255) NOT NULL,
	mod_name varchar(255) NOT NULL,
    mod_units DECIMAL(4, 2) NOT NULL,
    mod_type ENUM ('Core', 'Elective') NOT NULL,
    PRIMARY KEY (mod_code)
)

INSERT INTO Module (mod_code, mod_name, mod_units, mod_type)
VALUES ("ETI", "Emerging Trends in IT", 4.00, "Elective");

INSERT INTO Module (mod_code, mod_name, mod_units, mod_type)
VALUES ("ANWT", "Advanced Networking", 2.00, "Core");

INSERT INTO Module (mod_code, mod_name, mod_units, mod_type)
VALUES ("DUX", "Designing User Expreience", 4.00, "Core");

INSERT INTO Module (mod_code, mod_name, mod_units, mod_type)
VALUES ("EFS", "Engineering Fundamentals", 4.00, "Core");

INSERT INTO Module (mod_code, mod_name, mod_units, mod_type)
VALUES ("DF", "Digital Forensics", 2.00, "Elective");

INSERT INTO Module (mod_code, mod_name, mod_units, mod_type)
VALUES ("SE", "Software Engineering", 4.00, "Core");

INSERT INTO Module (mod_code, mod_name, mod_units, mod_type)
VALUES ("PROID", "Professional Indie Development", 3.00, "Elective");

SELECT * FROM Module


/* 
==============================================
STEP 3: CREATING TAKENMODULE TABLE
==============================================
*/
CREATE TABLE TakenModule(
	takenModID int NOT NULL AUTO_INCREMENT,
	accountID varchar(255) NOT NULL,
    acadYear int NOT NULL,
    acadSemester int NOT NULL,
    mod_code varchar(255) NOT NULL,
    grade varchar(2) NOT NULL,
    gradepoints DECIMAL(4, 2) NOT NULL,
    PRIMARY KEY (takenModID),
    FOREIGN KEY (mod_code) REFERENCES Module(mod_code)
)

INSERT INTO TakenModule (accountID, acadYear, acadSemester, mod_code, grade, gradepoints)
VALUES ("S10202630", 1, 1, "ETI", "A", 16.00);

INSERT INTO TakenModule (accountID, acadYear, acadSemester, mod_code, grade, gradepoints)
VALUES ("S10202630", 1, 1, "DUX", "C", 8.00);

INSERT INTO TakenModule (accountID, acadYear, acadSemester, mod_code, grade, gradepoints)
VALUES ("S10202630", 1, 1, "DF", "B-", 5.40);

INSERT INTO TakenModule (accountID, acadYear, acadSemester, mod_code, grade, gradepoints)
VALUES ("S10202630", 1, 2, "ANWT", "B", 6.00);

INSERT INTO TakenModule (accountID, acadYear, acadSemester, mod_code, grade, gradepoints)
VALUES ("S10202630", 1, 2, "EFS", "A+", 16.00);

INSERT INTO TakenModule (accountID, acadYear, acadSemester, mod_code, grade, gradepoints)
VALUES ("S12345678", 1, 1, "SE", "A", 16.00);

INSERT INTO TakenModule (accountID, acadYear, acadSemester, mod_code, grade, gradepoints)
VALUES ("S12345678", 1, 1, "PROID", "B+", 9.90);

INSERT INTO TakenModule (accountID, acadYear, acadSemester, mod_code, grade, gradepoints)
VALUES ("S12345678", 1, 1, "DUX", "D+", 5.20);

INSERT INTO TakenModule (accountID, acadYear, acadSemester, mod_code, grade, gradepoints)
VALUES ("S29364234", 1, 1, "DUX", "A", 16.00);

INSERT INTO TakenModule (accountID, acadYear, acadSemester, mod_code, grade, gradepoints)
VALUES ("S29364234", 1, 1, "DF", "B-", 5.40);

INSERT INTO TakenModule (accountID, acadYear, acadSemester, mod_code, grade, gradepoints)
VALUES ("S29364234", 1, 1, "ETI", "C", 8.00);

INSERT INTO TakenModule (accountID, acadYear, acadSemester, mod_code, grade, gradepoints)
VALUES ("S29364234", 1, 2, "ANWT", "C-", 3.40);

INSERT INTO TakenModule (accountID, acadYear, acadSemester, mod_code, grade, gradepoints)
VALUES ("S29364234", 1, 2, "EFS", "B", 12.00);

INSERT INTO TakenModule (accountID, acadYear, acadSemester, mod_code, grade, gradepoints)
VALUES ("S07834503", 1, 1, "DUX", "A+", 17.20);

INSERT INTO TakenModule (accountID, acadYear, acadSemester, mod_code, grade, gradepoints)
VALUES ("S07834503", 1, 1, "DF", "C", 4.00);

INSERT INTO TakenModule (accountID, acadYear, acadSemester, mod_code, grade, gradepoints)
VALUES ("S07834503", 1, 2, "ETI", "C", 8.00);

INSERT INTO TakenModule (accountID, acadYear, acadSemester, mod_code, grade, gradepoints)
VALUES ("S07834503", 1, 2, "ANWT", "B", 6.00);

INSERT INTO TakenModule (accountID, acadYear, acadSemester, mod_code, grade, gradepoints)
VALUES ("S07834503", 2, 3, "EFS", "C-", 6.80);

INSERT INTO TakenModule (accountID, acadYear, acadSemester, mod_code, grade, gradepoints)
VALUES ("S07834503", 2, 3, "EFS", "A", 16.00);


SELECT * FROM TakenModule

DROP TABLE TakenModule


/* 
==============================================
STEP 4: CREATING GPA TABLE
==============================================
*/
CREATE TABLE GPA(
	gpaID int NOT NULL AUTO_INCREMENT,
	accountID varchar(255) NOT NULL,
    acadYear int NOT NULL,
    acadSemester int NOT NULL,
    currentGpa DECIMAL(4, 2) NOT NULL,
    cumulativeGpa DECIMAL(4, 2) NOT NULL,
    PRIMARY KEY (gpaID)
)

INSERT INTO GPA (accountID, acadYear, acadSemester, currentGpa, cumulativeGpa)
VALUES ("S10202630", 1, 1, 0.00, 0.00);

INSERT INTO GPA (accountID, acadYear, acadSemester, currentGpa, cumulativeGpa)
VALUES ("S10202630", 1, 2, 0.00, 0.00);

INSERT INTO GPA (accountID, acadYear, acadSemester, currentGpa, cumulativeGpa)
VALUES ("S10202630", 2, 3, 0.00, 0.00);

INSERT INTO GPA (accountID, acadYear, acadSemester, currentGpa, cumulativeGpa)
VALUES ("S10202630", 2, 4, 0.00, 0.00);

INSERT INTO GPA (accountID, acadYear, acadSemester, currentGpa, cumulativeGpa)
VALUES ("S10202630", 3, 5, 0.00, 0.00);

INSERT INTO GPA (accountID, acadYear, acadSemester, currentGpa, cumulativeGpa)
VALUES ("S10202630", 3, 6, 0.00, 0.00);

INSERT INTO GPA (accountID, acadYear, acadSemester, currentGpa, cumulativeGpa)
VALUES ("S12345678", 1, 1, 0.00, 0.00);

INSERT INTO GPA (accountID, acadYear, acadSemester, currentGpa, cumulativeGpa)
VALUES ("S12345678", 1, 2, 0.00, 0.00);

INSERT INTO GPA (accountID, acadYear, acadSemester, currentGpa, cumulativeGpa)
VALUES ("S12345678", 2, 3, 0.00, 0.00);

INSERT INTO GPA (accountID, acadYear, acadSemester, currentGpa, cumulativeGpa)
VALUES ("S12345678", 2, 4, 0.00, 0.00);

INSERT INTO GPA (accountID, acadYear, acadSemester, currentGpa, cumulativeGpa)
VALUES ("S12345678", 3, 5, 0.00, 0.00);

INSERT INTO GPA (accountID, acadYear, acadSemester, currentGpa, cumulativeGpa)
VALUES ("S12345678", 3, 6, 0.00, 0.00);

INSERT INTO GPA (accountID, acadYear, acadSemester, currentGpa, cumulativeGpa)
VALUES ("S29364234", 1, 1, 0.00, 0.00);

INSERT INTO GPA (accountID, acadYear, acadSemester, currentGpa, cumulativeGpa)
VALUES ("S29364234", 1, 2, 0.00, 0.00);

INSERT INTO GPA (accountID, acadYear, acadSemester, currentGpa, cumulativeGpa)
VALUES ("S29364234", 2, 3, 0.00, 0.00);

INSERT INTO GPA (accountID, acadYear, acadSemester, currentGpa, cumulativeGpa)
VALUES ("S29364234", 2, 4, 0.00, 0.00);

INSERT INTO GPA (accountID, acadYear, acadSemester, currentGpa, cumulativeGpa)
VALUES ("S29364234", 3, 5, 0.00, 0.00);

INSERT INTO GPA (accountID, acadYear, acadSemester, currentGpa, cumulativeGpa)
VALUES ("S29364234", 3, 6, 0.00, 0.00);

INSERT INTO GPA (accountID, acadYear, acadSemester, currentGpa, cumulativeGpa)
VALUES ("S07834503", 1, 1, 0.00, 0.00);

INSERT INTO GPA (accountID, acadYear, acadSemester, currentGpa, cumulativeGpa)
VALUES ("S07834503", 1, 2, 0.00, 0.00);

INSERT INTO GPA (accountID, acadYear, acadSemester, currentGpa, cumulativeGpa)
VALUES ("S07834503", 2, 3, 0.00, 0.00);

INSERT INTO GPA (accountID, acadYear, acadSemester, currentGpa, cumulativeGpa)
VALUES ("S07834503", 2, 4, 0.00, 0.00);

INSERT INTO GPA (accountID, acadYear, acadSemester, currentGpa, cumulativeGpa)
VALUES ("S07834503", 3, 5, 0.00, 0.00);

INSERT INTO GPA (accountID, acadYear, acadSemester, currentGpa, cumulativeGpa)
VALUES ("S07834503", 3, 6, 0.00, 0.00);

SELECT * FROM GPA










