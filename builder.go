package sqx

import (
	"fmt"
	"strconv"
	"strings"
)

func GetQueries(q Query) []Query {
	var queries []Query

	switch t := q.(type) {
	case *SelectQuery:
		queries = getSelectQueries(t)
	case *InsertQuery:
		queries = append(queries, t)
		if t.Select != nil {
			queries = append(queries, t.Select)
		}
	case *UpdateQuery:
		queries = getUpdateQueries(t)
	case *DeleteQuery:
		queries = getDeleteQueries(t)
	default:
		panic(fmt.Sprintf("Invalid type of query to perform this operation %T", t))
	}

	return queries
}

func getSelectQueries(q *SelectQuery) []Query {
	var queries []Query

	if len(q.From) > 0 {
		queries = append(queries, q)
	}

	for _, col := range q.Columns {
		queries = append(queries, expressionQueries(col)...)
	}

	for _, f := range q.From {
		queries = append(queries, sqlFromQueries(f)...)
	}

	if q.WherePart != nil {
		queries = append(queries, expressionQueries(q.WherePart.Expr)...)
	}

	for _, l := range q.GroupByPart {
		queries = append(queries, expressionQueries(l)...)
	}

	if q.HavingPart != nil {
		queries = append(queries, expressionQueries(q.HavingPart.Expr)...)
	}

	for _, l := range q.OrderByPart {
		queries = append(queries, expressionQueries(l.Expr)...)
	}

	for _, l := range q.UnionPart {
		queries = append(queries, getSelectQueries(l.Expr)...)
	}

	return queries
}

func getUpdateQueries(q *UpdateQuery) []Query {
	var queries = []Query{q}

	for _, j := range q.Table.Joins {
		queries = append(queries, expressionQueries(j.On)...)
	}

	if q.WherePart != nil {
		queries = append(queries, expressionQueries(q.WherePart.Expr)...)
	}

	return queries
}

func getDeleteQueries(q *DeleteQuery) []Query {
	var queries = []Query{q}

	for _, j := range q.Table.Joins {
		queries = append(queries, expressionQueries(j.On)...)
	}

	if q.WherePart != nil {
		queries = append(queries, expressionQueries(q.WherePart.Expr)...)
	}

	return queries
}

func sqlFromQueries(f SqlFrom) []Query {
	var queries []Query

	switch t := f.(type) {
	case *ParenExpr:
		queries = append(queries, expressionQueries(t.X)...)
	case *FromExpr:
		queries = append(queries, expressionQueries(t.From.X)...)
		for _, join := range t.Joins {
			queries = append(queries, sqlFromQueries(join.TableExpr)...)
		}
	}

	return queries
}

func expressionQueries(e Expr) []Query {
	var queries []Query

	switch t := e.(type) {
	case *SelectQuery:
		queries = append(queries, getSelectQueries(t)...)
	case *UnaryExpr:
		queries = append(queries, expressionQueries(t.Operand)...)
	case *BinaryExpr:
		queries = append(queries, expressionQueries(t.Left)...)
		queries = append(queries, expressionQueries(t.Right)...)
	case *CallExpr:
		for _, l := range t.Args {
			queries = append(queries, expressionQueries(l)...)
		}
	case *InExpr:
		for _, l := range t.Values {
			queries = append(queries, expressionQueries(l)...)
		}
	case *ParenExpr:
		queries = append(queries, expressionQueries(t.X)...)
	case *GroupConcatExpr:
		for _, l := range t.Expressions {
			queries = append(queries, expressionQueries(l)...)
		}
	case *SelectExpr:
		queries = append(queries, expressionQueries(t.Expr)...)
	case *CountExpr:
		for _, expr := range t.Expressions {
			queries = append(queries, expressionQueries(expr)...)
		}
	}

	return queries
}

func GetMainTable(q Query) *Table {
	switch t := q.(type) {
	case *SelectQuery:
		for _, from := range t.From {
			switch t := from.(type) {
			case *Table:
				return t
			}
		}
	case *InsertQuery:
		return &Table{Name: t.Table.Name, Database: t.Table.Database}
	case *UpdateQuery:
		return t.Table
	case *DeleteQuery:
		return t.Table
	}
	return nil
}

func HasFilterColumn(q Query, column string) bool {
	table := GetMainTable(q)

	switch t := q.(type) {
	case *SelectQuery:
		if t.WherePart != nil && hasFilterColumn(t.WherePart.Expr, table.Alias, column) {
			return true
		}
		if t.HavingPart != nil && hasFilterColumn(t.HavingPart.Expr, table.Alias, column) {
			return true
		}
		return false
	case *UpdateQuery:
		if t.WherePart == nil {
			return false
		}
		return hasFilterColumn(t.WherePart.Expr, table.Alias, column)
	case *DeleteQuery:
		if t.WherePart == nil {
			return false
		}
		return hasFilterColumn(t.WherePart.Expr, table.Alias, column)
	default:
		panic(fmt.Sprintf("Invalid type of query to perform this operation %T", t))
	}
}

func hasFilterColumn(e Expr, alias, column string) bool {
	switch t := e.(type) {
	case *ColumnNameExpr:
		return t.Table == alias && t.Name == column
	case *ParenExpr:
		return hasFilterColumn(t.X, alias, column)
	case *BinaryExpr:
		if hasFilterColumn(t.Left, alias, column) {
			return true
		}
		switch t.Operator {
		case AND, OR:
			if hasFilterColumn(t.Right, alias, column) {
				return true
			}
		}
	}

	return false
}

// func getFilterColumns(e Expr) []*ColumnNameExpr {
// 	var c []*ColumnNameExpr

// 	switch t := e.(type) {
// 	case *BinaryExpr:
// 		c = append(c, NameExprColumns(t.Left)...)
// 		c = append(c, NameExprColumns(t.Right)...)
// 	case *InExpr:
// 		for _, l := range t.Values {
// 			c = append(c, NameExprColumns(l)...)
// 		}
// 	}

// 	return c
// }

// // ExprColumns returns the column names in an expression.
// func NameExprColumns(e Expr) []*ColumnNameExpr {
// 	var c []*ColumnNameExpr

// 	switch t := e.(type) {
// 	case *ColumnNameExpr:
// 		c = append(c, t)
// 	case *SelectQuery:
// 		c = append(c, selectColumnNames(t)...)
// 	case *BinaryExpr:
// 		c = append(c, NameExprColumns(t.Left)...)
// 		c = append(c, NameExprColumns(t.Right)...)
// 	case *CallExpr:
// 		for _, l := range t.Args {
// 			c = append(c, NameExprColumns(l)...)
// 		}
// 	case *InExpr:
// 		for _, l := range t.Values {
// 			c = append(c, NameExprColumns(l)...)
// 		}
// 	}

// 	return c
// }

// // selectColumnNames returns the columnNames in an expression
// func selectColumnNames(s *SelectQuery) []*ColumnNameExpr {
// 	var c []*ColumnNameExpr

// 	for _, l := range s.Columns {
// 		c = append(c, NameExprColumns(l)...)
// 	}

// 	for _, f := range s.From {
// 		switch k := f.(type) {
// 		case *Table:
// 			for _, l := range k.Joins {
// 				c = append(c, NameExprColumns(l.On)...)
// 			}
// 		case *ParenExpr:
// 			c = append(c, NameExprColumns(k.X)...)
// 		}
// 	}

// 	if s.WherePart != nil {
// 		c = append(c, NameExprColumns(s.WherePart.Expr)...)
// 	}

// 	for _, l := range s.GroupByPart {
// 		c = append(c, NameExprColumns(l)...)
// 	}

// 	if s.HavingPart != nil {
// 		c = append(c, NameExprColumns(s.HavingPart.Expr)...)
// 	}

// 	for _, l := range s.OrderByPart {
// 		c = append(c, NameExprColumns(l.Expr)...)
// 	}
// 	for _, l := range s.UnionPart {
// 		c = append(c, selectColumnNames(l)...)
// 	}

// 	return c
// }

func (q *SelectQuery) SetColumns(code string) error {
	q.Columns = nil
	return q.AddColumns(code)
}

func (q *SelectQuery) AddColumns(code string) error {
	p := NewStrParser(code)
	if err := p.lexer.run(); err != nil {
		return err
	}

	t := p.peek()
	if t.Type == DISTINCT {
		q.Distinct = true
		p.next()
	}

	exps, err := p.parseSelectColumns()
	if err != nil {
		return err
	}

	q.Columns = append(q.Columns, exps...)
	return nil
}

func (q *SelectQuery) SetFrom(code string, params ...interface{}) error {
	p := NewStrParser(code)
	if err := p.lexer.run(); err != nil {
		return err
	}

	p.SetParams(params)

	froms, err := p.parseFrom()
	if err != nil {
		return err
	}

	if err := p.AssertParamsSet(); err != nil {
		return err
	}

	q.From = froms

	return nil
}

func (q *SelectQuery) Join(code string, params ...interface{}) error {
	p := NewStrParser(code)
	if err := p.lexer.run(); err != nil {
		return err
	}

	if len(q.From) == 0 {
		return fmt.Errorf("can't add a join to this query (empty FROM)")
	}

	switch p.peek().Type {
	case LEFT, RIGHT, OUTER, JOIN:
	default:
		// if no join type is specified, set a default join
		k := &Token{Type: JOIN}
		p.lexer.Tokens = append([]*Token{k}, p.lexer.Tokens...)
	}

	p.SetParams(params)

	js, err := p.parseJoins()
	if err != nil {
		return err
	}

	if err := p.AssertParamsSet(); err != nil {
		return err
	}

	switch p.peek().Type {
	case LEFT, RIGHT, OUTER, JOIN:
	default:
		// if no join type is specified, set a default join
		k := &Token{Type: JOIN}
		p.lexer.Tokens = append([]*Token{k}, p.lexer.Tokens...)
	}

	switch t := q.From[0].(type) {
	case *Table:
		t.Joins = append(t.Joins, js...)
	case *FromExpr:
		t.Joins = append(t.Joins, js...)
	default:
		return fmt.Errorf("can't add a join to this query. From must be a table")
	}

	return nil
}

func (q *SelectQuery) GroupBy(code string) error {
	p := NewStrParser(code)
	if err := p.lexer.run(); err != nil {
		return err
	}

	// insert the "GROUP BY" part
	k := []*Token{{Type: GROUP}, {Type: BY}}
	p.lexer.Tokens = append(k, p.lexer.Tokens...)

	g, err := p.parseGroupBy()
	if err != nil {
		return err
	}

	q.GroupByPart = append(q.GroupByPart, g...)
	return nil
}

func (q *SelectQuery) Where(code string, params ...interface{}) error {
	return q.And(code, params...)
}

func (q *SelectQuery) And(code string, params ...interface{}) error {
	p := NewStrParser(code)

	if err := p.lexer.run(); err != nil {
		return err
	}

	p.SetParams(params)

	exp, err := p.parseBooleanExpr()
	if err != nil {
		return err
	}

	if err := p.AssertParamsSet(); err != nil {
		return err
	}

	if q.WherePart != nil {
		q.WherePart.Expr = &BinaryExpr{Left: q.WherePart.Expr, Right: exp, Operator: AND}
		return nil
	}

	q.WherePart = &WherePart{Pos: exp.Position(), Expr: exp}

	if err := parseAfterFilter(q, p); err != nil {
		return err
	}

	return nil
}

func parseAfterFilter(q *SelectQuery, p *Parser) error {
	o, err := p.parseOrderBy()
	if err == nil {
		q.OrderByPart = append(q.OrderByPart, o...)
	}

	g, err := p.parseGroupBy()
	if err == nil {
		q.GroupByPart = append(q.GroupByPart, g...)
	}

	h, ok, err := p.parseHaving()
	if err != nil {
		return err
	}

	if ok {
		if q.HavingPart == nil {
			q.HavingPart = h
		} else {
			q.HavingPart.Expr = &BinaryExpr{Left: q.HavingPart.Expr, Right: h.Expr, Operator: AND}
		}
	}

	return nil
}

func (q *SelectQuery) AndQuery(filter *SelectQuery) {
	if filter == nil {
		return
	}

	var exp Expr
	if len(filter.Columns) > 0 {
		exp = filter
	} else {
		exp = filter.WherePart.Expr
	}

	exp = &ParenExpr{X: exp}

	if q.WherePart != nil {
		q.WherePart.Expr = &BinaryExpr{Left: q.WherePart.Expr, Right: exp, Operator: AND}
		return
	}
	q.WherePart = &WherePart{Pos: exp.Position(), Expr: exp}
}

func (q *SelectQuery) Or(code string, params ...interface{}) error {
	p := NewStrParser(code)

	if err := p.lexer.run(); err != nil {
		return err
	}

	p.SetParams(params)

	e, err := p.parseBooleanTerm()
	if err != nil {
		return err
	}

	if err := p.AssertParamsSet(); err != nil {
		return err
	}

	if q.WherePart != nil {
		q.WherePart.Expr = &BinaryExpr{Left: q.WherePart.Expr, Right: e, Operator: OR}
		return nil
	}

	q.WherePart = &WherePart{Pos: e.Position(), Expr: e}

	if err := parseAfterFilter(q, p); err != nil {
		return err
	}

	return nil
}

func (q *SelectQuery) OrQuery(filter *SelectQuery) {
	if filter == nil {
		return
	}

	var exp Expr
	if len(filter.Columns) > 0 {
		exp = filter
	} else {
		exp = filter.WherePart.Expr
	}

	exp = &ParenExpr{X: exp}

	if q.WherePart != nil {
		q.WherePart.Expr = &BinaryExpr{Left: q.WherePart.Expr, Right: exp, Operator: OR}
		return
	}

	q.WherePart = &WherePart{Pos: exp.Position(), Expr: exp}
}

func (q *SelectQuery) Limit(rowCount int) {
	if rowCount == 0 {
		q.LimitPart = nil
		return
	}

	q.LimitPart = &Limit{
		RowCount: &ConstantExpr{Kind: INT, Value: strconv.Itoa(rowCount)},
	}
}

func (q *SelectQuery) LimitOffset(offset, rowCount int) {
	if rowCount == 0 {
		q.LimitPart = nil
		return
	}

	q.LimitPart = &Limit{
		Offset:   &ConstantExpr{Kind: INT, Value: strconv.Itoa(offset)},
		RowCount: &ConstantExpr{Kind: INT, Value: strconv.Itoa(rowCount)},
	}
}

func (q *SelectQuery) OrderBy(code string) error {
	r := strings.NewReader(code)
	p := &Parser{lexer: newLexer(r)}
	if err := p.lexer.run(); err != nil {
		return err
	}

	// insert the "ORDER BY" part
	k := []*Token{{Type: ORDER}, {Type: BY}}
	p.lexer.Tokens = append(k, p.lexer.Tokens...)

	o, err := p.parseOrderBy()
	if err != nil {
		return err
	}

	q.OrderByPart = append(q.OrderByPart, o...)
	return nil
}

func (q *SelectQuery) Having(code string, params ...interface{}) error {
	r := strings.NewReader(code)
	p := &Parser{lexer: newLexer(r)}
	if err := p.lexer.run(); err != nil {
		return err
	}

	p.SetParams(params)

	h, err := p.parseHavingPart()
	if err != nil {
		return err
	}

	if err := p.AssertParamsSet(); err != nil {
		return err
	}

	if q.HavingPart == nil {
		q.HavingPart = h
	} else {
		q.HavingPart.Expr = &BinaryExpr{Left: q.HavingPart.Expr, Right: h.Expr, Operator: AND}
	}

	return nil
}

func (q *InsertQuery) AddColumn(name string, value interface{}) error {
	if err := validateIdent(name); err != nil {
		return err
	}
	q.Columns = append(q.Columns, &ColumnNameExpr{Name: name})
	q.Values = append(q.Values, &ParameterExpr{Value: value})
	return nil
}

func (q *DeleteQuery) Where(code string, params ...interface{}) error {
	return q.And(code, params...)
}

func (q *DeleteQuery) And(code string, params ...interface{}) error {
	p := NewStrParser(code)

	if err := p.lexer.run(); err != nil {
		return err
	}

	p.SetParams(params)

	exp, err := p.parseBooleanExpr()
	if err != nil {
		return err
	}

	if err := p.AssertParamsSet(); err != nil {
		return err
	}

	if q.WherePart != nil {
		q.WherePart.Expr = &BinaryExpr{Left: q.WherePart.Expr, Right: exp, Operator: AND}
		return nil
	}

	q.WherePart = &WherePart{Pos: exp.Position(), Expr: exp}

	return nil
}

func (q *DeleteQuery) AndQuery(filter *SelectQuery) {
	if filter == nil {
		return
	}

	var exp Expr
	if len(filter.Columns) > 0 {
		exp = filter
	} else {
		exp = filter.WherePart.Expr
	}

	exp = &ParenExpr{X: exp}

	if q.WherePart != nil {
		q.WherePart.Expr = &BinaryExpr{Left: q.WherePart.Expr, Right: exp, Operator: AND}
		return
	}
	q.WherePart = &WherePart{Pos: exp.Position(), Expr: exp}
}

func (q *DeleteQuery) Or(code string, params ...interface{}) error {
	p := NewStrParser(code)

	if err := p.lexer.run(); err != nil {
		return err
	}

	p.SetParams(params)

	e, err := p.parseBooleanTerm()
	if err != nil {
		return err
	}

	if err := p.AssertParamsSet(); err != nil {
		return err
	}

	if q.WherePart != nil {
		q.WherePart.Expr = &BinaryExpr{Left: q.WherePart.Expr, Right: e, Operator: OR}
		return nil
	}

	q.WherePart = &WherePart{Pos: e.Position(), Expr: e}

	return nil
}

func (q *DeleteQuery) OrQuery(filter *SelectQuery) {
	if filter == nil {
		return
	}

	var exp Expr
	if len(filter.Columns) > 0 {
		exp = filter
	} else {
		exp = filter.WherePart.Expr
	}

	exp = &ParenExpr{X: exp}

	if q.WherePart != nil {
		q.WherePart.Expr = &BinaryExpr{Left: q.WherePart.Expr, Right: exp, Operator: OR}
		return
	}
	q.WherePart = &WherePart{Pos: exp.Position(), Expr: exp}
}

func (q *DeleteQuery) Limit(rowCount int) {
	if rowCount == 0 {
		q.LimitPart = nil
		return
	}

	q.LimitPart = &Limit{
		RowCount: &ConstantExpr{Kind: INT, Value: strconv.Itoa(rowCount)},
	}
}

func (q *DeleteQuery) LimitOffset(offset, rowCount int) {
	if rowCount == 0 {
		q.LimitPart = nil
		return
	}

	q.LimitPart = &Limit{
		Offset:   &ConstantExpr{Kind: INT, Value: strconv.Itoa(offset)},
		RowCount: &ConstantExpr{Kind: INT, Value: strconv.Itoa(rowCount)},
	}
}

func (q *DeleteQuery) Join(code string, params ...interface{}) error {
	p := NewStrParser(code)
	if err := p.lexer.run(); err != nil {
		return err
	}

	p.SetParams(params)

	switch p.peek().Type {
	case LEFT, RIGHT, INNER, OUTER, CROSS, JOIN:
	default:
		// if no join type is specified, set a default join
		k := &Token{Type: JOIN}
		p.lexer.Tokens = append([]*Token{k}, p.lexer.Tokens...)
	}

	joins, err := p.parseJoins()
	if err != nil {
		return err
	}

	if err := p.AssertParamsSet(); err != nil {
		return err
	}

	q.Table.Joins = append(q.Table.Joins, joins...)
	return nil
}

func (q *UpdateQuery) Where(code string, params ...interface{}) error {
	return q.And(code, params...)
}

func (q *UpdateQuery) And(code string, params ...interface{}) error {
	p := NewStrParser(code)

	if err := p.lexer.run(); err != nil {
		return err
	}

	p.SetParams(params)

	exp, err := p.parseBooleanExpr()
	if err != nil {
		return err
	}

	if err := p.AssertParamsSet(); err != nil {
		return err
	}

	if q.WherePart != nil {
		q.WherePart.Expr = &BinaryExpr{Left: q.WherePart.Expr, Right: exp, Operator: AND}
		return nil
	}

	q.WherePart = &WherePart{Pos: exp.Position(), Expr: exp}

	return nil
}

func (q *UpdateQuery) AndQuery(filter *SelectQuery) {
	if filter == nil {
		return
	}

	var exp Expr
	if len(filter.Columns) > 0 {
		exp = filter
	} else {
		exp = filter.WherePart.Expr
	}

	exp = &ParenExpr{X: exp}

	if q.WherePart != nil {
		q.WherePart.Expr = &BinaryExpr{Left: q.WherePart.Expr, Right: exp, Operator: AND}
		return
	}
	q.WherePart = &WherePart{Pos: exp.Position(), Expr: exp}
}

func (q *UpdateQuery) Or(code string, params ...interface{}) error {
	p := NewStrParser(code)

	if err := p.lexer.run(); err != nil {
		return err
	}

	p.SetParams(params)

	e, err := p.parseBooleanTerm()
	if err != nil {
		return err
	}

	if err := p.AssertParamsSet(); err != nil {
		return err
	}

	if q.WherePart != nil {
		q.WherePart.Expr = &BinaryExpr{Left: q.WherePart.Expr, Right: e, Operator: OR}
		return nil
	}

	q.WherePart = &WherePart{Pos: e.Position(), Expr: e}

	return nil
}

func (q *UpdateQuery) OrQuery(filter *SelectQuery) {
	if filter == nil {
		return
	}

	var exp Expr
	if len(filter.Columns) > 0 {
		exp = filter
	} else {
		exp = filter.WherePart.Expr
	}

	exp = &ParenExpr{X: exp}

	if q.WherePart != nil {
		q.WherePart.Expr = &BinaryExpr{Left: q.WherePart.Expr, Right: exp, Operator: OR}
		return
	}
	q.WherePart = &WherePart{Pos: exp.Position(), Expr: exp}
}

func (q *UpdateQuery) Limit(rowCount int) {
	if rowCount == 0 {
		q.LimitPart = nil
		return
	}

	q.LimitPart = &Limit{
		RowCount: &ConstantExpr{Kind: INT, Value: strconv.Itoa(rowCount)},
	}
}

func (q *UpdateQuery) LimitOffset(offset, rowCount int) {
	if rowCount == 0 {
		q.LimitPart = nil
		return
	}

	q.LimitPart = &Limit{
		Offset:   &ConstantExpr{Kind: INT, Value: strconv.Itoa(offset)},
		RowCount: &ConstantExpr{Kind: INT, Value: strconv.Itoa(rowCount)},
	}
}

func (q *UpdateQuery) SetColumns(code string, params ...interface{}) error {
	q.Columns = nil
	return q.AddColumns(code, params...)
}

func (q *UpdateQuery) AddColumns(code string, params ...interface{}) error {
	p := NewStrParser(code)
	if err := p.lexer.run(); err != nil {
		return err
	}

	p.SetParams(params)

	exps, err := p.parseColumnValues()
	if err != nil {
		return err
	}

	if err := p.AssertParamsSet(); err != nil {
		return err
	}

	q.Columns = append(q.Columns, exps...)

	return nil
}

func (q *UpdateQuery) Join(code string, params ...interface{}) error {
	p := NewStrParser(code)
	if err := p.lexer.run(); err != nil {
		return err
	}

	p.SetParams(params)

	switch p.peek().Type {
	case LEFT, RIGHT, INNER, OUTER, CROSS, JOIN:
	default:
		// if no join type is specified, set a default join
		k := &Token{Type: JOIN}
		p.lexer.Tokens = append([]*Token{k}, p.lexer.Tokens...)
	}

	joins, err := p.parseJoins()
	if err != nil {
		return err
	}

	if err := p.AssertParamsSet(); err != nil {
		return err
	}

	q.Table.Joins = append(q.Table.Joins, joins...)
	return nil
}
