

package transactions

import (
	"context"
	"fmt"
	"time"

	"library-management-ent/ent"
	"library-management-ent/ent/book"
	"library-management-ent/ent/loan"
)

func BorrowBook(ctx context.Context, client *ent.Client, memberID, bookID int) error {
	tx, err := client.Tx(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	// Check whether this specific book has an active loan.
	exists, err := tx.Loan.Query().
		Where(
			loan.HasBookWith(book.IDEQ(bookID)),
			loan.ReturnedAtIsNil(),
		).
		Exist(ctx)
	if err != nil {
		return err
	}

	if exists {
		return fmt.Errorf("book %d is already on loan", bookID)
	}

	// Verify that the member exists.
	if _, err := tx.Member.Get(ctx, memberID); err != nil {
		return err
	}

	// Create a new loan.
	now := time.Now()

	_, err = tx.Loan.Create().
		SetMemberID(memberID).
		SetBookID(bookID).
		SetBorrowedAt(now).
		SetDueAt(now.AddDate(0, 0, 14)).
		Save(ctx)
	if err != nil {
		return err
	}

	// Commit transaction.
	if err := tx.Commit(); err != nil {
		return err
	}

	fmt.Printf("Book %d borrowed successfully by member %d.\n", bookID, memberID)
	return nil
}
