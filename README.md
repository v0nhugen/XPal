
# Project XPAL 

![image](https://user-images.githubusercontent.com/74162897/216703075-fa0e38ec-8a2c-4c54-8d1e-91842769b629.png)

XPAL is a cutting-edge student-school platform that revolutionizes the way students, teachers, and parents interact and engage with each other. With XPAL, students have the power to manage their school life with ease through centralized access to key features like account management, facility booking, food ordering, timetable and academic score management. With a user-friendly interface and streamlined navigation, XPAL streamlines the process and makes student-self-service a breeze. Say goodbye to clunky systems and join the XPAL revolution for a smarter, more efficient, and connected educational experience.

# A Cloud Native Project brought to you by Team KuberNerds
1. (S10202630G) Keane Dominic Travasso                   
2. (S10204884H) Mahshukurrahman S/O Sulthan Abdul Khader 
3. (S10203389J) Hugo Von Louwen Dorosan                  
4. (S10203389J) Lai Wai Keat                             
5. (S10208460H) Chng Boon Chong                          
6. (S10207469K) Marcus Hon Wei Yang                      

# Agile Framework
- The team adopted agile framework to work on the application by doing our best to satisfy the development requirements before each sprint meeting. Not only that, agile introduces plenty of long-term benefits to the team such as improved visibility of the project and faster deployment. Additionally, agile framework emphasizes the importance of collaboration and continuous feedback between the development team and stakeholders, ensuring that everyone is on the same page and working towards a common goal. It also promotes adaptability and flexibility, allowing our members to respond quickly to changes in the project requirements and to make adjustments as needed. As a result, XPAL can be delivered with higher quality and meets the needs of the end-users more effectively. Overall, the agile framework provides the team with a more structured approach to software development that allows to deliver better results in a timely and efficient manner(for each sprint). 


# Design Considerations 

## Domain-Driven Design (DDD) 

Before commencing the development of this application, the team has done extensive research on the concepts of Domain-Driven Design during Assignment 1. To elaborate, DDD is a software design approach used to prioritize the modelling and understanding of complex busines domains. The implementation of DDD helps to emphasize and focus on creating clear understanding of the existing problem space and align them with the language and concepts of domain experts through the usage of ubiquitous language. 

### Phase 1: Implementation of Strategic Design (Defining Domains, Sub-Domains and Context)

Strategic Design is a DDD approach that helped the team to understand and plan out the design of microservice architecture without going too in-depth on "how" the application would be implemented, such as the technology and language platforms that would be used. This phase is extremely important for the team because it prevents us from straying away from the true business capabiltiies of the software. XPAL is a web application that share similar features to the existing NPAL2 App developed by Ngee Ann Polytechnic. Moreover, a defined domain is important in the planning phase of this assignment because it helps to identify the actual business problems that the team is targeting to solve / assist with XPAL.

Phase 1 of the project started off with the team coming together to implement the Strategic Design phase. The team met to discuss on the abstract features of the domain, subdomains and context of the application. Subdomains are a way to break down the large and complex business domain into smaller manageable parts. After continuous discussion, the team finalized the following: 

- Business Domain: Student Self-Service System 
- Sub-Domain: Authentication & Account Management, Facility Booking, Food Ordering, Timetable Management, Academic Score Management

![image](https://user-images.githubusercontent.com/74162897/217336711-4cc63889-cd2a-4592-9989-f58aa8bfb592.png)


#### Differentiating between the different sub-domains

- Generic Subdomains (common, reusable and generic subdomains that can be applied across multiple systems
  - Authentication and Account Management
- Core Subdomains (central and most important sub-domains that contribute to the core business values of XPAL)
  - Timetable Management 
  - Academic Score Management
- Supporting Subdomain (to complement the core subdomains but are not substantial to maintain core businesss values of XPAL)
  - Food Ordering 
  - Facility Booking

#### Identifying the potential users / Target Audience 

- Admin    
- Students
- Food Merchant


#### Business Functionalities Listed Down based on different types of context: 

In the context of XPAL, a student self-service system, the context can be defined as the area of the problem space that deals with student-school interaction and management. The context of XPAL would include entities such as students, teachers, parents, facilities, food, timings, and fees.

The bounded context of XPAL would encompass the features and functionalities of the system, such as student account management, facility booking, food ordering, timetable management, and fee payment. The context of XPAL would help to manage the complexity of the domain by isolating and focusing on the specific aspect of the problem space that deals with student-school interaction and management.

The context of XPAL would also help to align the system's models and entities with the business goals and objectives of providing a centralized and efficient student self-service system that streamlines the various processes and activities associated with student-school interaction. This would provide a clear and focused design that helps to ensure that the system meets the needs of the students, teachers, and parents, and provides a seamless and convenient experience.

Furthermore, users with the Admin role in XPAL are able to change and configure some of the settings in the different bounded contexts. Whereas the users with a student role would be able to access these features as an end-user. This separation of roles and responsibilities helps to ensure that the system is secure, manageable, and flexible, and that the user experience is optimized for both the Admins and the students. The different bounded contexts within XPAL would each have their own set of rules and requirements, and the context would provide the boundaries that help to manage the complexity of the domain and ensure that the models and entities are aligned with the business goals and objectives.

### Phase 2: Implementation of Tactical Design

The Tactical Design approach allowed the team to come together and make discussions to think about the application from a more technical perspective. For example, such as the ways and technological considerations used to implement the application. The finalized platforms / languages used are: 

#### Languages / Platforms Used
##### Backend Development 
  - GO Language 
  - MySQL Database
##### Frontend Development
  - HTML + Bootstrap  
  - Javascript
##### Cloud Deployment
  - Google Cloud Platform (GCP)
##### Communication 
  - Microsoft Teams 
  - Telegram 
  - Discord
  - GitHub

#### Testing
  - CORS 
  - Live View
  - Console


Research processes on DDD and software engineering concepts such as loose coupling are also included to ensure that the microservices which are being developed are loosely coupled and have minimal dependencies amongst each other. Furthermore, it is understood that in the Bounded Context of each subdomain, there should be specific microservices which help to solve a specifc task flow / business problem, along with their separated databases, and API's. 

#### Finalized Microservices 
1. Account Microservice 
2. Facility Booking Microservice 
3. Food Ordering Microservice
4. Timetable Microservice
5. Results Microservice 
6. Web Interface Microservice

Furthermore, there will be various ways to describe how context works in each of these microservices. For example, The Student and Merchant microservices would contain features that allow the user to create Student and Merchant accounts and manage their food ordering. Because of this, the term "Order" in the Student and Merchant contexts would mean different things. As a Student, they would be able to place food orders and view their order history. However, for Merchants, they would receive food orders automatically, view ongoing orders, and have the option to accept and fulfill them.


Then, each member had is tasked to first develop our microservices separately and test them using our own console interfaces before committing new changes to this repository to ensure that the initially developed REST API endpoints are working properly. 

After that, with those considerations in mind, the team came together to set our data structures, tables and relationships in each of our databases.

# Model Driven Design 
![image](https://user-images.githubusercontent.com/74162897/217336553-a1afb951-c018-4afc-bae0-3313628945c5.png)

# Data Modelling

## Documentation of data strucutres and relationships used by the microservices

- Account Microsvc.
  - Account Database
    - Account Table 
- Facility Booking Microsvc.
  - Facility Booking Database
    - Facility Table 
    - Booking  Table
- Food Ordering Microsvc.
  - Food Ordering Database
    - Orders Table 
    - Restaurant Table 
    - Menu Item Table 
    - Order Item Table
- Timetable Management Microsvc.
  - Timetable Management Database
    - Timetable Table
    - Timeslot Table
- Results Microsvc. 
  - Results Database
    - Module Table 
    - TakenModule Table
    - GPA Table

# Microservice Documentation 

## Account Microservice 🧑‍🎓
  ### Features: 
    - Student
      - Create New Student Account 
      - Reset Password
      - Authentication (Log In / Out)
      - View Student Account Informaton 
      - Edit Student Account Information 
    - Admin 
      - Create New Student Account 
      - Delete Student Accounts
      - Authentication (Log In / Out)
      - View Student Account Informaton 
      - Edit Student Account Information 
      
   ### Endpoints:
   
   - **/api/v1/account (GET)** 
   
    - *allaccount* function is called, returns a map of all the accounts in the database.
    
   - **/api/v1/account/{accountid} (GET, POST, PUT, DELETE, OPTIONS)**
   
    - calls the *account function* users can get, add or update a specific account based on the accountid. 
    - path parameters: accountid
    
   - **/api/v1/password/{accountid}/{password} (GET)**
   
    - calls the *passwordupdate* function, user will enter new username and password to reset the password in the database. 
    - path parameters: accountid, password

  ### Status Codes: 
  
  -**http.StatusAccepted (202)** 
  
    - This status code is used when a new account profile is created or an existing account profile is updated successfully.
    
  -**http.StatusNotFound (404)** 
  
    - This status code is used when the specified account profile is not found in the database, or if an error occurs in the validation process.
    
  -**http.StatusConflict (409)**
  
    - This status code is used when a new account profile is being created with an already existing Account ID.
    
  
##  Facility Booking Microservice 🏢
  ### Features: 
    - Student 
      - Make Booking 
      - View Booking History
      - View Facility
      - Refresh
    - Admin 
      - Create Facility 
      - Edit Facility 
      - View Facility 
      - Delete Facility
      - Refresh
      
  ### Endpoints:
  
  -**/facility (GET)**
  
    - calls the *viewfacility* function which retrieves all the facilities from the database.
    
  -**/facility/{facilityid} (GET, POST, PUT, DELETE, OPTIONS)**
  
    - calls the *facility* function to create, update, edit and delete specific facilities (Admin-feature).
    - path parameters: facilityid 
    
  -**/booking (GET)**
  
    - calls the *viewbooking* function which retrieves all the bookings from the database.
    
  -**/booking/{bookingid}/{studentid}/{facilityid} (POST, DELETE, OPTIONS)**
  
    - calls the *booking* function to allow students to create booking.
    - path parameters: bookingid, studentid, facilityid


  -**/booking/history/{studentid} (GET)**
  
    - calls the *viewbooking* function which retrieves the booking history for a specific student from the database.
    - path parameters: studentid 
    
  -**/update-booking-validity (GET)**
  
    - calls the "updateBookingValidity* function to refresh and update the validity of bookings

  ### Status Codes: 
  -**http.StatusOk (200)**
  
    - This status code is used indicates a successful request.
    
  -**http.StatusAccepted (202)**
  
    - This status code is used when a facility is created, updated, and deleted successfully. Also when a booking is created successfully. 
    
  -**http.StatusForbidden(403)**
  
    - This status code is returned when an admin tries to delete a booking that still has existing bookings that are not completed. It is also returned when a student tries to make a booking to a facility that is already full in capacity. 
  
  -**http.StatusNotFound (404)**
  
    - This status code is returned when the admin tries to update or delete a facility that does not exist in the database. 
  -**http.StatusConflict (409)** 
  
    - This status code is returned when a student tries to make a booking when he already has an existing one that is still in progress. It is also used when a facility ID used on creation is the same as one found in the database.

 -**http.StatusInternalServerError (500)**
 
    - This status code is used when server encounters an unexpected condition that prevented it from fulfilling a request. 
    
 ## Timetable Management Microservice 📅
  ### Features: 
    - Student 
      - Create Tasks 
      - Edit Created Tasks 
      - Delete Created Tasks
    - Admin
      - Add / Edit / Delete Elective Modules 
      - Add / Edit / Delete Time Slots 
      
   ### Endpoints:
   -**/api/v1/timetable (GET)**
    
     - Calls the *timetableFilter* function to retrieve all timeslots from the timetable database
     
   -**/api/v1/timetable/class/{classNum} (GET)**
   
      - calls the *timetableClassNum* function to retrieve the timeslots by a specific class number from the timetable database
      - path parameters: classNum
      
   -**/api/v1/timetable/module/{moduleCode} (GET)**
   
      - calls the *timetableModCode* function to retrieve the timeslots by a specific module code from the timetable database
      - path parameters: moduleCode
      
   -**/api/v1/timetable/{timeslotID} (GET, POST, PUT, DELETE, OPTIONS)**
   
      - calls the *timetableEdit* function that either edits, creates or deletes a specific timeslot. For editing and deleting, the timselotID is needed and must exist within the rows. For creating, the timeslotID is needed and must not exist within the current rows. 
      - path parameters: timeslotID
      
   -**/api/v1/electives (GET)**
   
      - calls the *electivesFilter* function to retrieve all modules from the timetable database
      
   -**/api/v1/electives/student/{userID} (GET)**
   
      - calls the *electivesuserID* function to retrieve the modules by a specific user ID from the timetable database
      - path parameters: userID
      
   -**/api/v1/electives/{ID} (GET, POST, PUT, DELETE, OPTIONS)**
   
      - calls the *electivesEdit* function that either edits, creates or deletes a specific module. For editing and deleting, the ID is needed and must exist within the rows. For creating, the ID is needed and must not exist within the current rows. 
      - path parameters: ID

   ### Status Codes: 
   
  -**http.StatusAccepted (202)**
  
      - This status code is used when a timeslot is successfully created or updated in the timetable, and when an elective module is updated successfully. 
      
  -**http.StatusNotFound (404)**
  
      - This status code is returned when the student tries to update a timeslot or elective that does not exist in the database.
      
      
  -**http.StatusConflict (409)** 
  
      - This status code is returned when the user tries to create a new elective or timeslot that already exists in the database. 


 ## Food Ordering Mircroservice 🍎
  ### Features:
    - Student 
      - Make New Order
      - Add Items to Order
      - View Order History
      - View All Merchants
    - Admin
      - Register New Merchants
      - Add Items to Merchant Menu
    - Merchant
      - View Incoming Orders from Students
      - Update Order Status [PREPARING,READY FOR COLLECTION]
      
    
   ### Endpoints:
   -**/order/merchant  (GET, POST)**
   
    - calls the *manageMerchant* function to create new merchant lsiting for the school, retrieve list of merchants before students make an order.
    
   -**/order/merchant/menu (GET, POST)**
   
    - calls the *manageMenuItems* function to add new items to merchant's menu, retrieve list of menu items for the specific merchant for students to make an order, allows admins to view the menu items.
    
   -**/order/info (GET, POST, PUT)**
   
    - calls the *manageOrder* function to allow students to create a new food order to the merchant with the chosen menu items. Merchants can retrieve incoming list of orders, Students can collect the order and also set the status to "Completed".
    
   -**/order/status (GET, PUT)**
   
    - calls the *manageOrderStatus* function to allow merchants to update status of orders to "preparing" and "ready for collection". 
    
   -**/order/history/{studentId} (GET)**
   
    - calls the *getOrderHistory* function to allow students to retrieve their order history in reverse chronological order. 
    - path parametes: studentId
    

  ### Status Codes: 
  
  -**http.StatusOk (200)** 
    
    - This status code is used when the merchantList is successfully retrieved from the database, when the items sold by merchant are successfully retrieved, when there are incoming orders to the merchant, when an order is completed successfully, and when order history is successfully retrieved for the student. This code is also returned when Menu Items are available for the Merchant. 
  
  -**http.StatusCreated (201)**
  
    - This status code is returned when a new merchant or new menu item is created successfully by the admin, or when new food order is successfully created by the student.
  
  -**http.StatusNoContent (204)**
  
    - This status code is returned when an order status is updated successfully by the merchant. 
  
  -**http.StatusBadRequest (400)**
  
     - This status code is returned when invalid data fields are being input by the Merchant.
  
  
  -**http.StatusNotFound (404)**
  
    - This status code is returned when no merchant is not found in the app, when a merchant's menu items does not exist, when an orderID is not found, and also when order history for student does not exist. 
  
  
  -**http.StatusMethodNotAllowed (405)**
  
    - This status code is returned to indicate when a client sends a request to the server using a method that is not supported by the requested source.
  
  
  -**http.StatusConflict (409)** 
  
    - This status code is returned when a duplicate merchant record is found, or when the merchant tries to add a menu item that already exists.
  
  
  -**http.StatusInternalServerError (500)**
  
    - This status code is used when server encounters an unexpected condition that prevented it from fulfilling a request and also when there is a database processing error.
    

   
 ## Results Microservice 📊
  ### Features:
    - Student 
      - View Current Modules Results
      - View Cumulative GPA
      - View Current GPA
    - Admin 
      - View list of taken Modules from all students
      - Edit Grades for the Modules taken by a Student
    
  ### Endpoints 
  -**/api/v1/Modules (GET)**
 
    - calls the *moduleFunc* function to return all the modules in a list.
    
  -**/api/v1/Results/{accountID} (GET, PUT, OPTIONS)**
  
    - calls the *resultsFunc* function to return the list of student modules taken specifically to the accountID that is entered. Whereas for the admin,  returns a list of taken modules from all students in the TakenModule Table, and enables the admin to update the specified grade field for field for the TakenModule object for a student.
    - path parameters: accountID 
    
  -**/api/v1/GPA/{accountID} (GET)**
  
     - calls the *gpaFunc* function to return a list of GPAs based on the student login (Admin has not rights / functions here)
     - Calculations are done in backend using *updatingGPARecords* function
     - path parameters: accountID

 ### Status Codes: 
 
  -**http.StatusAccepted (202)**
  
    - This status code is used when the list of modules and results for student's taken modules are retrieved successfully for the student. It is also used when the admin is is able to get all taken module results from all student accounts, and when the admin is able to successfully update the grade for a module taken by a student. Not only that, the code is also returned when GPA data is successfully retrieved from the database.
    
  
  -**http.StatusBadRequest (400)**
  
     - This status code is returned when invalid data fields are being input by the user.

# CI / CD (Continuous Integration / Continuous Delivery)

## Continuous Integration
Throughout the course of the assignment, the team used (CI) which is a software development practice where the developers regularly merge their code changes into this single, centralized GitHub repository. Then, this repository is built and tested with every code change to ensure that the integration of new changes doesn't break existing functionality. For instance, when a new admin feature is added to the Facility Booking Microservice, two developers will come together to identify and fix integration issues early in the development process, which will reduce the time and cost of fixing bugs later in the development lifecycle. Version Control is used to track the changs of our code overtime, allowing all the developers to collaborate while maintaining a history of all the changes that are made. Not only that , this allows us to also rollback changes if soemething goes wrong with our code. Furthermore, continuous testing is also done for the microservices and the web interface to ensure that the system is functioning correctly and meets the desired quality standards before moving on to deployment process. To give an example, the integration of API functions are also focused on frequently to ensure that the software is always working across all the microservices.


## Continuous Delivery

Overall, the goal of CD is to automate the build, testing, and deployment processes, making it easier and faster to release new software updates to users. By committing changes to the codebase regularly and moving the software through a well-defined pipeline, our team was able to reduce the time and effort required to release new updates, while also reducing the risk of bugs and downtime. Additionally, by committing changes to the codebase frequently and regularly, it becomes easier and more efficient for the team to keep track of progress, ensure that the codebase remains up-to-date, and allow others to review changes and provide feedback. Not only that, moving the software from a Continuous Integration (CI) environment to a live server for testing is also a step taken to approach the CD process. After the code has been built and tested in the CI environment, it is then deployed to a live server for further testing and validation. This helps ensure that the software works as expected in a production-like environment, and that any issues can be discovered and addressed before the software is released to our end-users.


# Striving Towards: HC, LC (High Cohesion, Low Coupling)

## High Cohesion 

Cohesion is a software engineering concept that refers to the degree or metric of the elements in our microservice belong together. This means that the elements in each of our microservices should be tightly related and are unitied to achieve a single purpose, which is the abiliy to properly represent the behaviors of our end-users. A microservice that has low cohesion is one that contains unrelated elements of features, which is a point where our team would want to completely avoid. So, what are the advantages of having high cohesion? Firstly, it makes the overall design of our application much more readable, followed by the name of our microservices which accurately describe their main purpose. This allows better collaboration between our team members and build intuition and context on what each microservice does at its core by eliminating the element of surprise that one might face when reading code that has unnecessary features / confusion. Having high cohesion also means that our code is more maintainable, and changes and unit tests can be executed more fluently since mistakes can be more forgiving and easy to spot. Overall, having high cohesion allows parts of our project to become more reusabe and reflect a better quality of software design. To strive for highly cohesive application, our team is consistently testing and reviewing the structure and elements that exist in our current microservices and are working on replacing / removing those that are irrelevant. For example, the team had discussions during unit testing sprints to ensure that there are no unnecessary features in-place for the Timetable and Result management Microservices. 

## Low Coupling (Loose Coupling)

Coupling, is understood by the team as the level or extent on how the different microservices are interdependent of each other. And 
one of the questions that we often ask ourselves are: How much do our different microservices depend on each other? We wish to design our microservices as independent as possible, so that changes made to them would not heavily affect the others. By striving towards low coupling, our team can easily make changes to one microservice without worrying about the impact of the change that could happen to other microservices. Low coupling also makes it much easier to design, write, and test code since our modules are independent. We also get the benefit of easy to reuse and compose-able modules. Therefore, problems are also isolated to small, self-contained units of code. Moreover, tightly coupled microservice architecture would be a scenario that we want to completely avoid, to prevent any of our microservices from knowing too much / have too high of a dependency to another. To put this into concept into practice, the accounts microservice is independent of the core functionalities of the facility booking and food orering microservice.

# Cloud Deployment

## Cloud Architecture Diagram 
![ETI XPAL Architecture Diagram](https://user-images.githubusercontent.com/73008987/217346239-d44b7d71-19be-41dd-abb3-1d4b7d3181be.png)

### User to Cloud Storage Buckets 

![image](https://user-images.githubusercontent.com/74162897/217412076-86e957d8-f37d-439d-ba81-f95af4be4253.png)

1. A user makes a request for static files stored in a Google Cloud Storage Bucket. 
2. The request is first directed to the Google Cloud Load Balancer, which is responsible for distributing incoming traffic among multiple instances. 
3. Then, the request is mapped to an IP address by the Cloud DNS, allowing access to the bucket.
4. The request is then routed to the appropriate location through the Google Cloud Router. 
5. Finally, the request reaches the Google Cloud Storage, where the desired static file is opened and served to the user.

### Cloud Storage Bucket to K8 Cluster 

![image](https://user-images.githubusercontent.com/74162897/217412015-728cbf4e-5de4-464c-b3ec-590165d7ddab.png)


- We intend to have the cluster IP Address to be exposed to the internet, then use that public IP to put into the HTML bucket to call our microservices.
- Frontend (Cloud Storage Bucket): The HTML front end documents are stored in the Cloud Storage Bucket.

- Backend (K8 Cluster): The K8 cluster’s worker node will be created with a set of private IP addresses.Within, the worker node, each microservice will be hosted in a kubernetes pod each. These IPs will be distributed to the different pods to allow them to navigate and talk internally. During deployment, a load balancer will be created using the services.yaml file. The load balancer will establish connections for the cluster to talk to the internet with an external IP address. The storage buckets will also communicate with the K8 containers using these IP addresses.

### Endpoint to CloudSQL Database 

![image](https://user-images.githubusercontent.com/74162897/217411938-6a15e320-bc20-4a22-8e28-e19626dae7c0.png)

After the kubernetes pods processed the requests from the front-end, the APIs will route those requests to the CloudSQL databases. We have configured a read replica for every master database instance.  All read-only queries from the APIs, namely the SELECT statements, will be routed to the read replicas, whereas the C-U-D queries will be routed to the MASTER INSTANCE.
 
By adopting this design, requests made to the master instance will be offloaded from the application queries. As there are many read-intensive operations, this DB design improves the performance of our applications.

Should the master instance face downtimes or experience data corruption, the read replica can take over and restore the database performance, making it highly available. 



## Deploying to CloudSQL on GCP 

### High Availability (Enabling Multiple Zones on GCP)
- In Google Cloud SQL, enabling multiple zones means replicating your SQL instance data to multiple zones within our region. This provides high availability for our database in the event of a zone failure, allowing us to continuously read and write data from a secondary instance in another zone. Not only that, having multiple zones can also reduce latency for read-only instances, as we can choose to connect to the instance in the zone closest to our users in Singapore. By doing this, we can also minimize our overall application downtimes in any instance where zone failure occurs.
  - Region: asia-southeast1 (Singapore)
  - Primary zone: asia-southeast1-a
  - Secondary zone: asia-southeast1-b

### Data Redundancy and High performance

- Read Replica Database created behind every master database instance. All Read Queries (API GET requests) will be routed to replica instance. All write queries (API POST,PUT,DELETE requests) will be routed to master instance. 
- Master instance will work with high performance, databases requests are offloaded, increased throughput levels and reduce concurrent connection pools.
**Data Backups**: 
- Daily Automated Backups (window: 10.00PM - 2.00AM), outside business hours to minimise service disruption to application end-user.
- Previous 2 backup snapshots of microservices' database will be retained. Snapshots of data can be rolled back in case of data corruption, denial-of-service, ransomware attacks, disaster recovery circumstances.

### Resilient
- If Master Database instance faces downtimes or data corruptions, the replica database acts as a failover instance to restore application performance.


### Front End Deployment with App Engine on GCP 
- App Engine is a platform for developing and hosting web applications. Since it is a fully managed service, this means that Google manages the underlying infrastructure and tasks such as automatic scaling, resource allocation, and management. Our team plans takes advantage of these features by hosting the front-end microservice on App Engine, allowing us to focus more on developing our microservice rather than managing the underlying infrastructure. Therefore, this can lead to a more efficient development process and faster microservice deployment. Additionally, App Engine's automatic scaling can ensure that the microservice is able to handle varying levels of traffic without the need for manual intervention.


# Containerization 

Containerization is useful for an application like X-PAL because: 
- Scalable to meet the differing demands at different points of a school academic year.
- Isolation. Having separate functions placed in separate environments will allow for better optimization of resources, leading to smooth experience for student-related tasks
- Better maintenance. Schools frequently change their operations may it be academic or administrative.
- Cost-effective. Schools look to find the most cost-efficient deploy their systems.

## Using Google Kubernetes Engine (GKE)

- Published microservice imaeges Google Artifact Registry 
- Ports Exposed: 
      - Account :3042:3042 
      - Facility :5000:5000
      - Food Ordering :5884:5884
      - Results :5460:5460
      - Timetable :1000:1000

      
# Version Release Notes: 
  - Version 1.0.0 : 31/01/2023 - Working Features for Authentication, Account and Facility Booking Feature / Management 
  - Version 1.0.1 : 01/02/2023 - Working Features for Timetable Management 
  - Version 1.0.2 : 05/02/2023 - Working Features for Food Ordering, Results Features 
  - Version BETA : 08/02/2023 - Final Version used for Assignment Submission / Presentation


# Agile Sprint Meeting Summary
- Scrum Master: Mahshuk
- 19-01-2023 : Strategic / Tactical Design Phase, Discussion on the business and sub-domains, context, and business functionalities.
- 29-01-2023 : Individual Microservice Completion Target 
- 04-02-2023 : Creation of New Google Cloud Platform Project, Developed Cloud Architecture Diagram, Updated SQL Scripts for CloudSQL and instance creation.
- 05-02-2023 to 07-02-2023 : Deployment Discussion and Testing

# Looking Into the Future: (Next Steps!)
- Increase Validation, since there could be possible underlying aspects of the code that was not validated in the short time of developing this   application. Our team hopes to tackle these possible errors in the future.
- Improve User Experience for the Front-End by making navigation more simple and funcitons more digestible. The team has plans to implement usability testing in the future for our end-users.
- Better and more professional use of http Status Codes to better reflect the overall status of our service when used in a production environment.
- Look towards better structuring and software architecture / better and more efficient programming practices
- Strive towards high coupling and low cohesion between microservices
- Set up DNS and acquire SSL certifications 

# Try out X-PAL today! 

## Live Deployment (Latest Version)
https://storage.cloud.google.com/xpal-bucket/index.html

## Local Deployment
Local Deployment is Easy thanks to GitHub!
1. Clone the Repository into a Folder.
2. Run the Web_Interface_Micro Folder in Live Server or any Equivalent Tool.
3. Use the Various Features Normally!
