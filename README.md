# Project XPAL
XPAL is a cutting-edge student-school platform that revolutionizes the way students, teachers, and parents interact and engage with each other. With XPAL, students have the power to manage their school life with ease through centralized access to key features like account management, facility booking, food ordering, timetable and academic score management, and fee payment. With a user-friendly interface and streamlined navigation, XPAL streamlines the process and makes student-self-service a breeze. Say goodbye to clunky systems and join the XPAL revolution for a smarter, more efficient, and connected educational experience.

# A Cloud Native Project brought to you by Team KuberNerds
## Project Members: 
1. (S10202630G) Keane Dominic Travasso                   
2. (S         ) Mahshukurrahman S/O Sulthan Abdul Khader 
3. (S10203389J) Hugo Von Louwen Dorosan                  
4. (S10203389J) Lai Wai Keat                             
5. (S         ) Chng Boon Chong                          
6. (S10207469K) Marcus Hon Wei Yang                      

# Design Considerations 

## Domain-Driven Design (DDD) 

Before commencing the development of this application, the team has done extensive research on the concepts of Domain-Driven Design during Assignment 1. To elaborate, DDD is a software design approach used to prioritize the modelling and understanding of complex busines domains. The implementation of DDD helps to emphasize and focus on creating clear understanding of the existing problem space and align them with the language and concepts of domain experts through the usage of ubiquitous language. 

### Phase 1: Implementation of Strategic Design (Defining Domains, Sub-Domains and Context)

Strategic Design is a DDD approach that helped the team to understand and plan out the design of microservice architecture without going too in-depth on "how" the application would be implemented, such as the technology and language platforms that would be used. This phase is extremely important for the team because it prevents us from straying away from the true business capabiltiies of the software. XPAL is a web application that share similar features to the existing NPAL2 App developed by Ngee Ann Polytechnic. Moreover, a defined domain is important in the planning phase of this assignment because it helps to identify the actual business problems that the team is targeting to solve / assist with XPAL.

Phase 1 of the project started off with the team coming together to implement the Strategic Design phase. The team met on 19 January to discuss on the abstract features of the domain, subdomains and context of the application. Subdomains are a way to break down the large and complex business domain into smaller manageable parts. After continuous discussion, the team finalized the following: 

- Business Domain: Student Self-Service System 
- Sub-Domain: Authentication & Account Management, Facility Booking, Food Ordering, Timetable Management, Academic Score Management, Fee Payment

#### Differentiating between the different sub-domains

- Generic Subdomains (common, reusable and generic subdomains that can be applied across multiple systems
  - Authentication and Account Management
- Core Subdomains (central and most important sub-domains that contribute to the core business values of XPAL)
  - Timetable Management 
  - Academic Score Management
  - Fee Payment
- Supporting Subdomain (to complement the core subdomains but are not substantial to maintain core businesss values of XPAL)
  - Food Ordering 
  - Facility Booking

#### Identifying the potential users / Target Audience and their interactions

- Admin    
- Students


#### Business Functionalities Listed Down based on different types of context: 

In the context of XPAL, a student self-service system, the context can be defined as the area of the problem space that deals with student-school interaction and management. The context of XPAL would include entities such as students, teachers, parents, facilities, food, timings, and fees.

The bounded context of XPAL would encompass the features and functionalities of the system, such as student account management, facility booking, food ordering, timetable management, and fee payment. The context of XPAL would help to manage the complexity of the domain by isolating and focusing on the specific aspect of the problem space that deals with student-school interaction and management.

The context of XPAL would also help to align the system's models and entities with the business goals and objectives of providing a centralized and efficient student self-service system that streamlines the various processes and activities associated with student-school interaction. The context of XPAL would provide a clear and focused design that helps to ensure that the system meets the needs of the students, teachers, and parents, and provides a seamless and convenient experience.

Therefore, users with the Admin role in XPAL are able to change and configure some of the settings in the different bounded contexts. Whereas the users with a student role would be able to access these features as an end-user. This separation of roles and responsibilities helps to ensure that the system is secure, manageable, and flexible, and that the user experience is optimized for both the Admins and the students. The different bounded contexts within XPAL would each have their own set of rules and requirements, and the context would provide the boundaries that help to manage the complexity of the domain and ensure that the models and entities are aligned with the business goals and objectives.

### Phase 2: Implementation of Tactical Design

## Architecture Diagrams
- High level diagrams that illustrate the relationships between microservices and their components

## Data Modelling
# Documentation of data strucutres and relationships used by the microservices

- Account Microsvc.
  - Account Table
- Facility Booking Microsvc.
  - Facility Table 
  - Booking  Table
- Food Ordering Microsvc.
  - Orders Table 
  - Restaurant Table 
  - Menu Item Table 
  - Order Item Table
- Timetable Management Microsvc.
  - Timetable Table
  - Timeslot Table
- Academic Score Management Microsvc. 
  - Module Table 
  - TakenModule Table
  - GPA Table

## Languages / Platforms Used
# Backend Development 
  - GO Language 
  - MySQL Database
# Frontend Development
  - HTML + Bootstrap  
  - Javascript
# Cloud Deployment
  - Google Cloud Platform (GCP)
# Communication 
  - Microsoft Teams 
  - Telegram 
  - Discord
  - GitHub


## Release Notes 

Latest Version: Working Features of Account and Facility Booking Feature (as of 31/01/2023) 


## Deployment Instructions 
