
package queries

import (
	"context"
	"fmt"
	"time"

	"library-management-ent/ent"
	"library-management-ent/ent/author"
	"library-management-ent/ent/loan"
	"library-management-ent/ent/member"
)

// 1. Get all books written by a particular author.
func BooksByAuthor(ctx context.Context, client *ent.Client, authorName string) ([]*ent.Book, error) {
	books, err := client.Author.
		Query().
		Where(author.NameEQ(authorName)).
		QueryBooks().
		All(ctx)

	if err != nil {
		return nil, err
	}

	return books, nil
}

// 2. Get books that are currently on loan.
func CurrentlyOnLoan(ctx context.Context, client *ent.Client) ([]*ent.Loan, error) {
	loans, err := client.Loan.
		Query().
		Where(loan.ReturnedAtIsNil()).
		WithBook().
		All(ctx)

	if err != nil {
		return nil, err
	}

	return loans, nil
}

// 3. Get members who have overdue, unreturned loans.
func MembersWithOverdueLoans(ctx context.Context, client *ent.Client) ([]*ent.Member, error) {
	members, err := client.Member.
		Query().
		Where(
			member.HasLoansWith(
				loan.And(
					loan.ReturnedAtIsNil(),
					loan.DueAtLT(time.Now()),
				),
			),
		).
		All(ctx)

	if err != nil {
		return nil, err
	}

	return members, nil
}

// 4. Count the number of books written by each author.
func CountBooksPerAuthor(ctx context.Context, client *ent.Client) error {
	authors, err := client.Author.Query().All(ctx)
	if err != nil {
		return err
	}

	for _, a := range authors {
		count, err := a.QueryBooks().Count(ctx)
		if err != nil {
			return err
		}

		fmt.Printf("%s: %d books\n", a.Name, count)
	}

	return nil
}
