
package main

import (
	"context"
	"fmt"
	"log"
	"net/url"
	"os"
	"time"

	"entgo.io/ent/dialect"
	entsql "entgo.io/ent/dialect/sql"
	_ "github.com/lib/pq"

	"library-management-ent/data"
	"library-management-ent/ent"
	"library-management-ent/ent/book"
	"library-management-ent/ent/loan"
	"library-management-ent/queries"
	"library-management-ent/transactions"
)

func main() {
	// Read database configuration from environment variables.
	dbPassword := os.Getenv("DB_PASSWORD")
	if dbPassword == "" {
		log.Fatal("DB_PASSWORD environment variable is not set. Please configure your PostgreSQL password.")
	}

	dbUser := os.Getenv("DB_USER")
	if dbUser == "" {
		dbUser = "postgres"
	}

	dbHost := os.Getenv("DB_HOST")
	if dbHost == "" {
		dbHost = "localhost:5432"
	}

	dbName := os.Getenv("DB_NAME")
	if dbName == "" {
		dbName = "library_management_db"
	}

	// Connect to PostgreSQL.
	connectionURL := url.URL{
		Scheme:   "postgres",
		User:     url.UserPassword(dbUser, dbPassword),
		Host:     dbHost,
		Path:     "/" + dbName,
		RawQuery: "sslmode=disable",
	}

	driver, err := entsql.Open(dialect.Postgres, connectionURL.String())
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer driver.Close()

	// Create Ent client.
	client := ent.NewClient(ent.Driver(driver))
	defer client.Close()

	ctx := context.Background()

	// Create database tables.
	if err := client.Schema.Create(ctx); err != nil {
		log.Fatalf("Failed to create schema: %v", err)
	}

	log.Println("Connected to PostgreSQL successfully!")
	log.Println("Library Management tables created successfully!")

	// Insert sample data only if the database is empty.
	hasAuthors, err := client.Author.Query().Exist(ctx)
	if err != nil {
		log.Fatalf("Failed to check authors: %v", err)
	}

	if !hasAuthors {
		if err := data.Seed(ctx, client); err != nil {
			log.Fatalf("Failed to seed database: %v", err)
		}
		log.Println("Sample data inserted successfully!")
	} else {
		log.Println("Sample data already exists. Skipping seed.")
	}

	// 1. Books by author.
	fmt.Println("\n1. BOOKS BY AUTHOR")
	books, err := queries.BooksByAuthor(ctx, client, "George Orwell")
	if err != nil {
		log.Fatal(err)
	}
	for _, b := range books {
		fmt.Println("-", b.Title)
	}

	// 2. Currently-on-loan books.
	fmt.Println("\n2. CURRENTLY ON LOAN")
	activeLoans, err := queries.CurrentlyOnLoan(ctx, client)
	if err != nil {
		log.Fatal(err)
	}
	for _, l := range activeLoans {
		fmt.Printf("- %s\n", l.Edges.Book.Title)
	}

	// 3. Members with overdue loans.
	fmt.Println("\n3. MEMBERS WITH OVERDUE LOANS")
	overdueMembers, err := queries.MembersWithOverdueLoans(ctx, client)
	if err != nil {
		log.Fatal(err)
	}
	for _, m := range overdueMembers {
		fmt.Println("-", m.Name)
	}

	// 4. Count books per author.
	fmt.Println("\n4. BOOK COUNT PER AUTHOR")
	if err := queries.CountBooksPerAuthor(ctx, client); err != nil {
		log.Fatal(err)
	}

	// 5. Return a loan.
	fmt.Println("\n5. RETURN A LOAN")
	if err := queries.ReturnLoan(ctx, client, 1); err != nil {
		log.Printf("Return loan: %v", err)
	}

	// 6. Create and delete a member without loans.
	fmt.Println("\n6. DELETE MEMBER WITHOUT LOANS")
	tempMember, err := client.Member.Create().
		SetName("Temporary Member").
		SetEmail(fmt.Sprintf("temporary-%d@example.com", time.Now().UnixNano())).
		Save(ctx)
	if err != nil {
		log.Fatal(err)
	}

	if err := queries.DeleteMemberWithoutLoans(ctx, client, tempMember.ID); err != nil {
		log.Fatal(err)
	}

	// 7. Bonus: Borrow a book using a transaction.
	fmt.Println("\n7. TRANSACTION - BORROW BOOK")

	// Find a book that does not currently have an active loan.
	availableBook, err := client.Book.Query().
		Where(
			book.Not(
				book.HasLoansWith(loan.ReturnedAtIsNil()),
			),
		).
		First(ctx)

	if err != nil {
		log.Printf("Could not find an available book: %v", err)
		return
	}

	// Use an existing member.
	member, err := client.Member.Query().First(ctx)
	if err != nil {
		log.Fatal(err)
	}

	if err := transactions.BorrowBook(ctx, client, member.ID, availableBook.ID); err != nil {
		log.Printf("Borrow operation: %v", err)
	} else {
		fmt.Println("First borrowing attempt completed.")
	}

	// 8. Attempt to borrow the same book again.
	fmt.Println("\n8. TEST DUPLICATE BORROWING")
	if err := transactions.BorrowBook(ctx, client, member.ID, availableBook.ID); err != nil {
		fmt.Println("Duplicate borrowing prevented:", err)
	}
}
