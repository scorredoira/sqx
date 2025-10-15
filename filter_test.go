package sqx

import (
	"strings"
	"testing"
)

func TestJoinHasFilterColumn(t *testing.T) {
	// Test with a join that has a filter condition
	sql := "SELECT * FROM users u LEFT JOIN orders o ON u.id = o.user_id AND o.deleted = false"
	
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
		t.Fatal("Expected 1 join")
	}

	join := joins[0]
	
	// Test hasFilterColumn
	if !join.HasFilterColumn("deleted") {
		t.Error("Should have filter on 'deleted' column")
	}
	
	if join.HasFilterColumn("status") {
		t.Error("Should not have filter on 'status' column")
	}
}

func TestJoinAddCondition(t *testing.T) {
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
		t.Fatal("Expected 1 join")
	}

	join := joins[0]
	
	// Initially should not have deleted filter
	if join.HasFilterColumn("deleted") {
		t.Error("Should not initially have deleted filter")
	}
	
	// Add condition using the generic method
	identifier := join.GetTableIdentifier()
	err = join.Join.And(identifier + ".deleted = false")
	if err != nil {
		t.Fatal(err)
	}
	
	// Now should have the filter
	if !join.HasFilterColumn("deleted") {
		t.Error("Should now have deleted filter")
	}
	
	// Generate SQL to verify
	s, _, err := toSQL(false, selectQuery, "", "")
	if err != nil {
		t.Fatal(err)
	}
	
	if !strings.Contains(s, "o.deleted = false") {
		t.Errorf("Generated SQL should contain deleted condition: %s", s)
	}
}

func TestGenericUsagePattern(t *testing.T) {
	sql := `SELECT u.name, o.total, p.title 
            FROM users u 
            LEFT JOIN orders o ON u.id = o.user_id 
            LEFT JOIN products p ON o.product_id = p.id`
	
	q, err := Parse(sql)
	if err != nil {
		t.Fatal(err)
	}

	selectQuery, ok := q.(*SelectQuery)
	if !ok {
		t.Fatal("Expected SelectQuery")
	}

	// Simulate the pattern you mentioned
	joins := selectQuery.GetJoins()
	
	for _, joinInfo := range joins {
		if !joinInfo.IsTable() {
			continue // Skip non-table joins
		}
		
		identifier := joinInfo.GetTableIdentifier()
		
		// Simulate model.bin check and column filter check
		modelBin := true // Simulate your model.bin
		
		if modelBin && !joinInfo.HasFilterColumn("deleted") {
			// Add the condition using the generic pattern
			err := joinInfo.Join.And(identifier + ".deleted = false")
			if err != nil {
				t.Fatal(err)
			}
		}
	}
	
	// Generate SQL to verify both joins got the condition
	s, _, err := toSQL(false, selectQuery, "", "")
	if err != nil {
		t.Fatal(err)
	}
	
	if !strings.Contains(s, "o.deleted = false") {
		t.Error("Should contain orders deleted condition")
	}
	if !strings.Contains(s, "p.deleted = false") {
		t.Error("Should contain products deleted condition")
	}
}