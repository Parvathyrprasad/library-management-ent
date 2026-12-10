
package schema

import (
	"time"

	"entgo.io/ent"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/edge"
)

type Loan struct {
	ent.Schema
}

func (Loan) Fields() []ent.Field {
	return []ent.Field{
		field.Time("borrowed_at").
			Default(time.Now),

		field.Time("due_at"),

		field.Time("returned_at").
			Optional().
			Nillable(),
	}
}

func (Loan) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("member", Member.Type).
			Ref("loans").
			Unique(),

		edge.From("book", Book.Type).
			Ref("loans").
			Unique(),
	}
}
