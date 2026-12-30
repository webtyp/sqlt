package tests

import (
	"strings"
	"testing"

	"webtyp.com/sqlt"
	"webtyp.com/storage"
)

func TestTranslateAggregateSelect(t *testing.T) {
	c := sqlt.NewCompiler()
	plan, err := c.Compile(storage.Query{
		Action:     storage.ActionReadAll,
		Table:      "reservation",
		Columns:    []string{"status"},
		Aggregates: []storage.Aggregate{storage.CountAll(), storage.Sum("price_snapshot")},
		Conditions: []storage.Condition{storage.Eq("tenant_id", "t1")},
		GroupBy:    []string{"status"},
	}, nil)
	if err != nil {
		t.Fatalf("Compile: %v", err)
	}
	want := "SELECT status, COUNT(*), COALESCE(SUM(price_snapshot), 0) FROM reservation WHERE tenant_id = ? GROUP BY status"
	if plan.Query != want {
		t.Fatalf("SQL =\n  %s\nwant:\n  %s", plan.Query, want)
	}
	if len(plan.Args) != 1 || plan.Args[0] != "t1" {
		t.Fatalf("Args = %v, want [t1]", plan.Args)
	}

	planCount, err := c.Compile(storage.Query{
		Action:     storage.ActionReadOne,
		Table:      "reservation",
		Aggregates: []storage.Aggregate{storage.CountAll()},
	}, nil)
	if err != nil {
		t.Fatalf("Compile count: %v", err)
	}
	if !strings.HasPrefix(planCount.Query, "SELECT COUNT(*) FROM reservation") {
		t.Fatalf("unexpected count SQL: %s", planCount.Query)
	}
}
