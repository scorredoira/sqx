package sqx

import (
	"testing"
)

func TestBasicJoinFunctionality(t *testing.T) {
	sql := "SELECT * FROM users u LEFT JOIN orders o ON u.id = o.user_id"
	
	q, err := Parse(sql)
	if err != nil {
		t.Fatal(err)
	}

	selectQuery, ok := q.(*SelectQuery)
	if !ok {
		t.Fatal("Expected SelectQuery")
	}

	joins := selectQuery.GetJoins()
	if len(joins) != 1 {
		t.Fatalf("Expected 1 join, got %d", len(joins))
	}

	join := joins[0]
	
	// Test basic methods
	if !join.IsTable() {
		t.Error("Should be a table join")
	}
	
	if join.GetTableName() != "orders" {
		t.Errorf("Expected table name 'orders', got '%s'", join.GetTableName())
	}
	
	if join.GetTableAlias() != "o" {
		t.Errorf("Expected alias 'o', got '%s'", join.GetTableAlias())
	}
	
	// Test hasFilterColumn
	if join.HasFilterColumn("user_id") {
		t.Error("Should not have filter on user_id (it's in ON condition, not a filter)")
	}
	
	if join.HasFilterColumn("deleted") {
		t.Error("Should not have filter on deleted")
	}
}