
package queries

import (
	"context"
	"fmt"
	"time"

	"library-management-ent/ent"
)

// ReturnLoan marks a loan as returned.
func ReturnLoan(ctx context.Context, client *ent.Client, loanID int) error {
	_, err := client.Loan.
		UpdateOneID(loanID).
		SetReturnedAt(time.Now()).
		Save(ctx)

	if err != nil {
		return fmt.Errorf("failed to return loan: %w", err)
	}

	fmt.Printf("Loan %d returned successfully.\n", loanID)
	return nil
}

// DeleteMemberWithoutLoans deletes a member only if no loan records exist.
func DeleteMemberWithoutLoans(ctx context.Context, client *ent.Client, memberID int) error {
	member, err := client.Member.Get(ctx, memberID)
	if err != nil {
		return err
	}

	count, err := member.QueryLoans().Count(ctx)
	if err != nil {
		return err
	}

	if count > 0 {
		return fmt.Errorf(
			"member %d cannot be deleted because loan records exist",
			memberID,
		)
	}

	if err := client.Member.DeleteOneID(memberID).Exec(ctx); err != nil {
		return err
	}

	fmt.Printf("Member %d deleted successfully.\n", memberID)
	return nil
}
