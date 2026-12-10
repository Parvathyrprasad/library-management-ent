\# Library Management System – Go and Ent ORM



\## Project Overview

A Library Management System developed using Go, Ent ORM, and PostgreSQL. The application manages authors, books, members, categories, and loans.



\## Technology Stack

\- Go

\- Ent ORM

\- PostgreSQL

\- Docker



\## Project Structure

\- `main.go` – Application entry point and database connection.

\- `data/seed.go` – Inserts sample data.

\- `ent/schema/` – Defines database entities and relationships.

\- `queries/queries.go` – Contains the required database queries.

\- `queries/loan\_operations.go` – Handles loan returns and member deletion.

\- `transactions/borrow.go` – Implements transactional book borrowing.

\- `ent/` – Generated Ent ORM code.



\## Database Entities

\- Author: name, unique email.

\- Book: title, unique ISBN, published year.

\- Member: name, unique email, joined date.

\- Loan: borrowed date, due date, optional returned date.

\- Category: category name.



\## Relationships

\- One Author can have many Books.

\- One Member can have many Loans.

\- One Book can have many Loans.

\- Books and Categories have a many-to-many relationship.



\## Implemented Features

1\. Database schema creation using Ent ORM.

2\. Sample data insertion.

3\. Retrieve books by author.

4\. Retrieve currently borrowed books.

5\. Find members with overdue loans.

6\. Count books per author.

7\. Return a loan.

8\. Delete a member only if no loan records exist.

9\. Borrow a book using a database transaction.

10\. Prevent borrowing a book that already has an active loan.



\## Sample Data

\- 3 Authors

\- 6 Books

\- 3 Members

\- 5 Loans



\## Database Configuration

The application connects to PostgreSQL using the database name `library\_management\_db`.



Update the PostgreSQL connection string in `main.go` with your own database credentials before running the application. Do not commit database passwords or other secrets to GitHub.


## How to Run

### Prerequisites
- Go installed
- Docker Desktop installed
- PostgreSQL running

### 1. Start PostgreSQL
Start your PostgreSQL Docker container.

### 2. Create the Database
Create a database named `library_management_db`.

### 3. Configure Database Connection

Set your PostgreSQL credentials using environment variables in Windows CMD:

```cmd
set DB_USER=postgres
set DB_PASSWORD=your_postgres_password
set DB_HOST=localhost:5432
set DB_NAME=library_management_db
```

Replace `your_postgres_password` with your own PostgreSQL password.

### 4. Download Dependencies

```cmd
go mod tidy
```

### 5. Run the Application

```cmd
go run .
```

The application automatically creates the required tables and inserts sample data when the database is empty.

## Build

To build the project, run:

```cmd
go build ./...
```

\## Testing

The application demonstrates the required queries, loan operations, and transaction-based borrowing, including duplicate borrowing prevention.




## ER Diagram

```mermaid
erDiagram
    AUTHOR ||--o{ BOOK : writes
    MEMBER ||--o{ LOAN : borrows
    BOOK ||--o{ LOAN : involved_in
    BOOK }o--o{ CATEGORY : belongs_to

    AUTHOR {
        int id PK
        string name
        string email UK
    }

    BOOK {
        int id PK
        string title
        string isbn UK
        int published_year
        int author_id FK
    }

    MEMBER {
        int id PK
        string name
        string email UK
        datetime joined_at
    }

    LOAN {
        int id PK
        datetime borrowed_at
        datetime due_at
        datetime returned_at
        int member_id FK
        int book_id FK
    }

    CATEGORY {
        int id PK
        string name UK
    }
```
