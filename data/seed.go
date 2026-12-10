
package data

import (
	"context"
	"time"

	"library-management-ent/ent"
	"library-management-ent/ent/author"
	"library-management-ent/ent/book"
	"library-management-ent/ent/category"
	"library-management-ent/ent/member"
)

// Seed inserts sample data into the database.
func Seed(ctx context.Context, client *ent.Client) error {

	// Create 3 authors.
	author1, err := client.Author.Create().
		SetName("George Orwell").
		SetEmail("george@example.com").
		Save(ctx)
	if err != nil {
		return err
	}

	author2, err := client.Author.Create().
		SetName("J.K. Rowling").
		SetEmail("jkrowling@example.com").
		Save(ctx)
	if err != nil {
		return err
	}

	author3, err := client.Author.Create().
		SetName("Paulo Coelho").
		SetEmail("paulo@example.com").
		Save(ctx)
	if err != nil {
		return err
	}

	// Create 3 categories.
	fiction, err := client.Category.Create().
		SetName("Fiction").
		Save(ctx)
	if err != nil {
		return err
	}

	fantasy, err := client.Category.Create().
		SetName("Fantasy").
		Save(ctx)
	if err != nil {
		return err
	}

	classic, err := client.Category.Create().
		SetName("Classic").
		Save(ctx)
	if err != nil {
		return err
	}

	// Create 6 books.
	book1, err := client.Book.Create().
		SetTitle("1984").
		SetIsbn("ISBN-1001").
		SetPublishedYear(1949).
		SetAuthor(author1).
		AddCategories(fiction, classic).
		Save(ctx)
	if err != nil {
		return err
	}

	book2, err := client.Book.Create().
		SetTitle("Animal Farm").
		SetIsbn("ISBN-1002").
		SetPublishedYear(1945).
		SetAuthor(author1).
		AddCategories(fiction, classic).
		Save(ctx)
	if err != nil {
		return err
	}

	book3, err := client.Book.Create().
		SetTitle("Harry Potter and the Philosopher's Stone").
		SetIsbn("ISBN-1003").
		SetPublishedYear(1997).
		SetAuthor(author2).
		AddCategories(fantasy, fiction).
		Save(ctx)
	if err != nil {
		return err
	}

	book4, err := client.Book.Create().
		SetTitle("Harry Potter and the Chamber of Secrets").
		SetIsbn("ISBN-1004").
		SetPublishedYear(1998).
		SetAuthor(author2).
		AddCategories(fantasy).
		Save(ctx)
	if err != nil {
		return err
	}

	book5, err := client.Book.Create().
		SetTitle("The Alchemist").
		SetIsbn("ISBN-1005").
		SetPublishedYear(1988).
		SetAuthor(author3).
		AddCategories(fiction).
		Save(ctx)
	if err != nil {
		return err
	}

	book6, err := client.Book.Create().
		SetTitle("Brida").
		SetIsbn("ISBN-1006").
		SetPublishedYear(1990).
		SetAuthor(author3).
		AddCategories(fiction).
		Save(ctx)
	if err != nil {
		return err
	}

	// Create 3 members.
	member1, err := client.Member.Create().
		SetName("Anu").
		SetEmail("anu@example.com").
		SetJoinedAt(time.Now().AddDate(0, -3, 0)).
		Save(ctx)
	if err != nil {
		return err
	}

	member2, err := client.Member.Create().
		SetName("Rahul").
		SetEmail("rahul@example.com").
		SetJoinedAt(time.Now().AddDate(0, -2, 0)).
		Save(ctx)
	if err != nil {
		return err
	}

	member3, err := client.Member.Create().
		SetName("Meera").
		SetEmail("meera@example.com").
		SetJoinedAt(time.Now().AddDate(0, -1, 0)).
		Save(ctx)
	if err != nil {
		return err
	}

	// Create 5 loans.
	now := time.Now()

	_, err = client.Loan.Create().
		SetMember(member1).
		SetBook(book1).
		SetBorrowedAt(now.AddDate(0, 0, -20)).
		SetDueAt(now.AddDate(0, 0, -10)).
		Save(ctx)
	if err != nil {
		return err
	}

	_, err = client.Loan.Create().
		SetMember(member1).
		SetBook(book2).
		SetBorrowedAt(now.AddDate(0, 0, -5)).
		SetDueAt(now.AddDate(0, 0, 10)).
		Save(ctx)
	if err != nil {
		return err
	}

	_, err = client.Loan.Create().
		SetMember(member2).
		SetBook(book3).
		SetBorrowedAt(now.AddDate(0, 0, -15)).
		SetDueAt(now.AddDate(0, 0, -5)).
		Save(ctx)
	if err != nil {
		return err
	}

	_, err = client.Loan.Create().
		SetMember(member2).
		SetBook(book4).
		SetBorrowedAt(now.AddDate(0, 0, -25)).
		SetDueAt(now.AddDate(0, 0, -15)).
		SetReturnedAt(now.AddDate(0, 0, -12)).
		Save(ctx)
	if err != nil {
		return err
	}

	_, err = client.Loan.Create().
		SetMember(member3).
		SetBook(book5).
		SetBorrowedAt(now.AddDate(0, 0, -2)).
		SetDueAt(now.AddDate(0, 0, 12)).
		Save(ctx)
	if err != nil {
		return err
	}

	// Keep imports used for generated Ent predicates.
	_, _, _, _ = author.NameEQ, book.TitleEQ, category.NameEQ, member.NameEQ

	_, _, _, _, _ = book6, member3, member2, member1, author3

	return nil
}
