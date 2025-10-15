package sqx

import (
	"strings"
	"testing"
)

func TestSelectQueryGetJoins(t *testing.T) {
	tests := []struct {
		name     string
		sql      string
		expected int
	}{
		{
			name:     "No joins",
			sql:      "SELECT * FROM users",
			expected: 0,
		},
		{
			name:     "Single join",
			sql:      "SELECT * FROM users u LEFT JOIN orders o ON u.id = o.user_id",
			expected: 1,
		},
		{
			name:     "Multiple joins",
			sql:      "SELECT * FROM users u LEFT JOIN orders o ON u.id = o.user_id INNER JOIN products p ON o.product_id = p.id",
			expected: 2,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			q, err := Parse(tt.sql)
			if err != nil {
				t.Fatal(err)
			}

			selectQuery, ok := q.(*SelectQuery)
			if !ok {
				t.Fatal("Expected SelectQuery")
			}

			joins := selectQuery.GetJoins()
			if len(joins) != tt.expected {
				t.Errorf("Expected %d joins, got %d", tt.expected, len(joins))
			}
		})
	}
}

func TestJoinHasCondition(t *testing.T) {
	sql := "SELECT * FROM users u LEFT JOIN orders o ON u.id = o.user_id AND o.status = 'active'"
	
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

	join := joins[0].Join

	// Test existing condition
	if !join.HasCondition("o.status = 'active'") {
		t.Error("Should find existing condition")
	}

	// Test non-existing condition
	if join.HasCondition("o.deleted = false") {
		t.Error("Should not find non-existing condition")
	}
}

func TestJoinAnd(t *testing.T) {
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

	join := joins[0].Join

	// Add condition
	err = join.And("o.deleted = false")
	if err != nil {
		t.Fatal(err)
	}

	// Verify condition was added
	if !join.HasCondition("o.deleted = false") {
		t.Error("Condition should have been added")
	}

	// Generate SQL to verify
	s, _, err := toSQL(false, selectQuery, "", "")
	if err != nil {
		t.Fatal(err)
	}

	expected := "SELECT * FROM users u LEFT JOIN orders o ON u.id = o.user_id AND o.deleted = false"
	// Allow for "AS" in aliases
	if !compareQuery(expected, s) && !compareQuery("SELECT * FROM users AS u LEFT JOIN orders AS o ON u.id = o.user_id AND o.deleted = false", s) {
		t.Errorf("Expected: %s\nGot: %s", expected, s)
	}
}

func TestJoinAndMultipleConditions(t *testing.T) {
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

	join := joins[0].Join

	// Add first condition
	err = join.And("o.deleted = false")
	if err != nil {
		t.Fatal(err)
	}

	// Add second condition
	err = join.And("o.status = 'active'")
	if err != nil {
		t.Fatal(err)
	}

	// Verify both conditions exist
	if !join.HasCondition("o.deleted = false") {
		t.Error("First condition should exist")
	}
	if !join.HasCondition("o.status = 'active'") {
		t.Error("Second condition should exist")
	}

	// Generate SQL to verify
	s, _, err := toSQL(false, selectQuery, "", "")
	if err != nil {
		t.Fatal(err)
	}

	// Should contain both conditions
	if !strings.Contains(s, "o.deleted = false") {
		t.Error("Should contain first condition")
	}
	if !strings.Contains(s, "o.status = \"active\"") {
		t.Error("Should contain second condition")
	}
}

func TestJoinInfoFromComplexQuery(t *testing.T) {
	sql := `SELECT u.name, o.total, p.title 
            FROM users u 
            LEFT JOIN orders o ON u.id = o.user_id 
            INNER JOIN products p ON o.product_id = p.id`
	
	q, err := Parse(sql)
	if err != nil {
		t.Fatal(err)
	}

	selectQuery, ok := q.(*SelectQuery)
	if !ok {
		t.Fatal("Expected SelectQuery")
	}

	joins := selectQuery.GetJoins()
	if len(joins) != 2 {
		t.Fatalf("Expected 2 joins, got %d", len(joins))
	}

	// Test that we can add conditions to both joins
	for i, joinInfo := range joins {
		alias := ""
		if i == 0 {
			alias = "o"
		} else {
			alias = "p"
		}
		
		condition := alias + ".deleted = false"
		err = joinInfo.Join.And(condition)
		if err != nil {
			t.Fatal(err)
		}

		if !joinInfo.Join.HasCondition(condition) {
			t.Errorf("Join %d should have condition %s", i, condition)
		}
	}

	// Generate final SQL
	s, _, err := toSQL(false, selectQuery, "", "")
	if err != nil {
		t.Fatal(err)
	}

	// Should contain both deleted conditions
	if !strings.Contains(s, "o.deleted = false") {
		t.Error("Should contain orders deleted condition")
	}
	if !strings.Contains(s, "p.deleted = false") {
		t.Error("Should contain products deleted condition")
	}
}