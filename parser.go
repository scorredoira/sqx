package sqx

import (
	"fmt"
	"io"
	"strconv"
	"strings"
	"time"

	sim "github.com/scorredoira/sim/src"
)

func Select(code string, params ...interface{}) (*SelectQuery, error) {
	q, err := Parse(code, params...)
	if err != nil {
		return nil, err
	}

	s, ok := q.(*SelectQuery)
	if !ok {
		return nil, fmt.Errorf("the query is not a Select")
	}

	return s, nil
}

// Where parses a select query filter
func Where(code string, params ...interface{}) (*SelectQuery, error) {
	q := &SelectQuery{}
	if err := q.Where(code, params...); err != nil {
		return nil, err
	}

	return q, nil
}

// Parse parses a single query.
func Parse(code string, params ...interface{}) (Query, error) {
	p := NewStrParser(code)
	p.IgnoreComments = true
	p.SetParams(params)
	q, err := p.ParseQuery()
	if err != nil {
		return nil, err
	}

	if err := p.AssertParamsSet(); err != nil {
		return nil, err
	}

	return q, nil
}

type Parser struct {
	lexer          *lexer
	Params         []interface{}
	NamedParams    bool
	lexIdex        int
	ReplaceParams  bool
	IgnoreComments bool
}

func NewStrParser(code string) *Parser {
	r := strings.NewReader(code)
	return NewParser(r)
}

func NewParser(r io.Reader) *Parser {
	return &Parser{lexer: newLexer(r)}
}

func newError(tok *Token, format string, args ...interface{}) *Error {
	return &Error{Pos: tok.Pos, Message: fmt.Sprintf(format, args...), Token: tok.Str}
}

func (p *Parser) SetParams(args []interface{}) {
	p.processParams(args)
	p.Params = args
}

func processNamedParameters(params []interface{}) bool {
	if len(params) != 1 {
		return false
	}

	param := params[0]

	if m, ok := param.(map[string]interface{}); ok {
		for k, v := range m {
			m[k] = processParam(v)
		}
		return true
	}

	if m, ok := param.(map[interface{}]interface{}); ok {
		for k, v := range m {
			m[k] = processParam(v)
		}
		return true
	}

	if param == nil {
		return true
	}

	if param == sim.UndefinedValue {
		return true
	}

	if param == sim.NullValue {
		return true
	}

	return false
}

func (p *Parser) processParams(params []interface{}) {
	if processNamedParameters(params) {
		p.NamedParams = true
		return
	}

	for i, v := range params {
		params[i] = processParam(v)
	}
}

func processParam(param interface{}) interface{} {
	switch t := param.(type) {
	case time.Time:
		// to force it as local in mysql. If it is passed as a time object
		// the driver will convert the location to UTC or a global location
		// set in the connection
		return t.Format("2006-01-02T15:04:05")
	case time.Duration:
		// duration is stored in the database as milliseconds
		return t.Milliseconds()
	default:
		return param
	}
}

func (p *Parser) AssertParamsSet() error {
	// if there are named parameters it doesn't count the number params
	if p.NamedParams {
		return nil
	}

	if len(p.Params) == 0 {
		return nil
	}

	if processNamedParameters(p.Params) {
		return nil
	}

	return fmt.Errorf("too many params: %v", p.Params)
}

// ParseQuery parses a single query.
func (p *Parser) ParseQuery() (Query, error) {
	queries, err := p.Parse()
	if err != nil {
		return nil, err
	}

	if len(queries) != 1 {
		return nil, fmt.Errorf("expected one query, got %d", len(queries))
	}

	return queries[0], nil
}

// Parse parses a sql script. It can contain one or many queries.
func (p *Parser) Parse() ([]Query, error) {
	p.lexer.IgnoreComments = p.IgnoreComments

	if err := p.lexer.run(); err != nil {
		return nil, fmt.Errorf("sql Parser: %w", err)
	}

	var queries []Query

loop:
	for {
		t := p.peek()

		switch t.Type {
		case COMMENT:
			p.next()
			continue

		case SELECT, WITH:
			n, err := p.parseSelect()
			if err != nil {
				return nil, fmt.Errorf("sql Parser: %w", err)
			}
			queries = append(queries, n)

		case INSERT:
			n, err := p.parseInsert()
			if err != nil {
				return nil, fmt.Errorf("sql Parser: %w", err)
			}
			queries = append(queries, n)

		case UPDATE:
			n, err := p.parseUpdate()
			if err != nil {
				return nil, fmt.Errorf("sql Parser: %w", err)
			}
			queries = append(queries, n)

		case DELETE:
			n, err := p.parseDelete()
			if err != nil {
				return nil, fmt.Errorf("sql Parser: %w", err)
			}
			queries = append(queries, n)

		case CREATE:
			n, err := p.parseCreate()
			if err != nil {
				return nil, fmt.Errorf("sql Parser: %w", err)
			}
			queries = append(queries, n)

		case SHOW:
			n, err := p.parseShow()
			if err != nil {
				return nil, fmt.Errorf("sql Parser: %w", err)
			}
			queries = append(queries, n)

		case DROP:
			n, err := p.parseDrop()
			if err != nil {
				return nil, fmt.Errorf("sql Parser: %w", err)
			}
			queries = append(queries, n)

		case TRUNCATE:
			n, err := p.parseTruncate()
			if err != nil {
				return nil, fmt.Errorf("sql Parser: %w", err)
			}
			queries = append(queries, n)

		case ALTER:
			n, err := p.parseAlter()
			if err != nil {
				return nil, fmt.Errorf("sql Parser: %w", err)
			}
			queries = append(queries, n)

		case RENAME:
			n, err := p.parseRename()
			if err != nil {
				return nil, fmt.Errorf("sql Parser: %w", err)
			}
			queries = append(queries, n)

		case SET:
			n, err := p.parseSet()
			if err != nil {
				return nil, fmt.Errorf("sql Parser: %w", err)
			}
			queries = append(queries, n)

		case EOF:
			break loop

		default:
			return nil, fmt.Errorf("sql Parser: %w", newError(t, "Unexpected '%s' (%v)", t.Str, t.Type))
		}

	inner:
		for {
			t = p.peek()
			switch t.Type {
			case COMMENT:
				p.next()
			case SEMICOLON:
				p.next()
				break inner
			case EOF:
				break loop
			default:
				return nil, fmt.Errorf("sql Parser: %w", newError(t, "Unexpected '%s' (%v)", t.Str, t.Type))
			}
		}

	}

	return queries, nil
}

func (p *Parser) parseDelete() (*DeleteQuery, error) {
	t, err := p.accept(DELETE)
	if err != nil {
		return nil, err
	}

	query := &DeleteQuery{
		Pos: t.Pos,
	}

	t = p.peek()
	if t.Type != FROM {
		for {
			a, err := p.accept(IDENT)
			if err != nil {
				return nil, err
			}

			query.Alias = append(query.Alias, a.Str)

			if p.peek().Type != COMMA {
				break
			}

			p.next()
		}
	}

	_, err = p.accept(FROM)
	if err != nil {
		return nil, err
	}

	t = p.peek()
	if t.Type != IDENT {
		return nil, newError(t, "Exepected ident, got %s", t.Str)
	}

	table, err := p.parseFromTable(t)
	if err != nil {
		return nil, err
	}

	query.Table = table

	where, err := p.parseWhere()
	if err != nil {
		return nil, err
	}
	query.WherePart = where

	limit, err := p.parseLimit()
	if err != nil {
		return nil, err
	}
	query.LimitPart = limit

	return query, nil
}

func (p *Parser) parseUpdate() (*UpdateQuery, error) {
	t, err := p.accept(UPDATE)
	if err != nil {
		return nil, err
	}

	update := &UpdateQuery{
		Pos: t.Pos,
	}

	t = p.peek()
	if t.Type != IDENT {
		return nil, newError(t, "Exepected ident, got %s", t.Str)
	}

	update.Table, err = p.parseFromTable(t)
	if err != nil {
		return nil, err
	}

	t = p.peek()
	switch t.Type {
	case SET:
		_, err = p.accept(SET)
		if err != nil {
			return nil, err
		}

	case EOF:
		return update, nil

	default:
		return nil, newError(t, "Unexpected %s", t.Str)
	}

	var paren bool
	if p.peek().Type == LPAREN {
		p.next()
		paren = true
	}

	cols, err := p.parseColumnValues()
	if err != nil {
		return nil, err
	}
	update.Columns = cols

	if paren {
		if _, err = p.accept(RPAREN); err != nil {
			return nil, err
		}
	}

	where, err := p.parseWhere()
	if err != nil {
		return nil, err
	}
	update.WherePart = where

	order, err := p.parseOrderBy()
	if err != nil {
		return nil, err
	}
	update.OrderByPart = order

	limit, err := p.parseLimit()
	if err != nil {
		return nil, err
	}
	update.LimitPart = limit

	return update, nil
}

func (p *Parser) parseInsert() (*InsertQuery, error) {
	_, err := p.accept(INSERT)
	if err != nil {
		return nil, err
	}

	var ignore bool

	if strings.EqualFold(p.peek().Str, "IGNORE") {
		p.next()
		ignore = true
	}

	_, err = p.accept(INTO)
	if err != nil {
		return nil, err
	}

	t := p.peek()
	db, table, err := p.parseSelectorIdent()
	if err != nil {
		return nil, err
	}

	insert := &InsertQuery{
		Pos:    t.Pos,
		Table:  &TableName{Pos: t.Pos, Database: db, Name: table},
		Ignore: ignore,
	}

	if p.peek().Type == LPAREN {
		p.next()
		cols, err := p.parseColumnNames()
		if err != nil {
			return nil, err
		}
		insert.Columns = cols

		if _, err := p.accept(RPAREN); err != nil {
			return nil, err
		}
	}

	if p.peek().Type == SELECT {
		sel, err := p.parseSelect()
		if err != nil {
			return nil, err
		}
		insert.Select = sel
		return insert, nil
	}

	_, err = p.accept(VALUES)
	if err != nil {
		return nil, err
	}

	// Parse batch values: VALUES (...), (...), (...)
	var batchValues [][]Expr
	for {
		_, err = p.accept(LPAREN)
		if err != nil {
			return nil, err
		}

		values, err := p.parseExpressionList()
		if err != nil {
			return nil, err
		}
		batchValues = append(batchValues, values)

		_, err = p.accept(RPAREN)
		if err != nil {
			return nil, err
		}

		// Check if there's another VALUES group
		if p.peek().Type == COMMA {
			p.next() // consume comma
			continue
		} else {
			break
		}
	}

	// Set Values for single insert compatibility
	if len(batchValues) == 1 {
		insert.Values = batchValues[0]
	} else {
		insert.BatchValues = batchValues
	}

	if strings.EqualFold(p.peek().Str, "ON") {
		p.next()
		if _, err := p.acceptString("DUPLICATE"); err != nil {
			return nil, err
		}
		if _, err := p.acceptString("KEY"); err != nil {
			return nil, err
		}
		if _, err := p.acceptString("UPDATE"); err != nil {
			return nil, err
		}
		insert.DuplicateKeyUpdate = true

		// Parse update columns (optional - can be empty for fallback)
		if p.peek().Type != EOF && p.peek().Type != SEMICOLON {
			cols, err := p.parseColumnValues()
			if err != nil {
				return nil, err
			}
			insert.UpdateColumns = cols
		}
	}

	return insert, nil
}

func (p *Parser) parseColumnValues() ([]ColumnValue, error) {
	var columns []ColumnValue

loop:
	for {
		t := p.peek()
		table, column, err := p.parseSelectorIdent()
		if err != nil {
			return nil, err
		}

		if _, err = p.accept(EQL); err != nil {
			return nil, err
		}

		exp, err := p.parseNotFactor()
		if err != nil {
			return nil, err
		}

		columns = append(columns, ColumnValue{Pos: t.Pos, Table: table, Name: column, Expr: exp})

		if p.peek().Type != COMMA {
			break loop
		}

		p.next()
	}

	return columns, nil
}

func (p *Parser) parseColumnNames() ([]*ColumnNameExpr, error) {

	var columns []*ColumnNameExpr

loop:
	for {
		col, err := p.parseColumnNameExpr()
		if err != nil {
			return nil, err
		}
		columns = append(columns, col)

		if p.peek().Type != COMMA {
			break loop
		}

		p.next()
	}

	return columns, nil
}

func (p *Parser) parseAlter() (Query, error) {
	t, err := p.accept(ALTER)
	if err != nil {
		return nil, err
	}

	if _, err := p.accept(TABLE); err != nil {
		return nil, err
	}

	db, table, err := p.parseSelectorIdent()
	if err != nil {
		return nil, err
	}

	tt := p.peek()
	switch strings.ToUpper(tt.Str) {
	case "RENAME":
		p.next()
		// Check if it's RENAME COLUMN (MySQL 8+)
		if strings.ToUpper(p.peek().Str) == "COLUMN" {
			p.next()
			return p.parseRenameColumn(t.Pos, db, table)
		}
		return nil, newError(tt, "Expected COLUMN after RENAME")
	case "MODIFY":
		p.next()
		return p.parseModifyColumn(t.Pos, db, table)
	case "CHANGE":
		p.next()
		return p.parseChangeColumn(t.Pos, db, table)
	case "ADD":
		p.next()
		return p.parseAlterTableAdd(t, db, table)
	case "DROP":
		p.next()
		return p.parseAlterDrop(t.Pos, db, table)
	case "AUTO_INCREMENT":
		p.next()
		return p.parseAlterAutoIncrement(t.Pos, db, table)
	default:
		return nil, newError(t, "Invalid alter type %s", tt.Str)
	}
}

func (p *Parser) parseAddColumn(pos Position, db, table string) (*AddColumnQuery, error) {
	c, err := p.parseCreateColumn()
	if err != nil {
		return nil, err
	}

	q := &AddColumnQuery{
		Pos:      pos,
		Database: db,
		Table:    table,
		Column:   c,
	}

	return q, nil
}

func (p *Parser) parseRenameColumn(pos Position, db, table string) (*RenameColumnQuery, error) {
	oldName, err := p.parseColumnName()
	if err != nil {
		return nil, err
	}

	if _, err := p.acceptString("TO"); err != nil {
		return nil, err
	}

	newName, err := p.parseColumnName()
	if err != nil {
		return nil, err
	}

	q := &RenameColumnQuery{
		Pos:      pos,
		Database: db,
		Table:    table,
		OldName:  oldName,
		NewName:  newName,
	}

	return q, nil
}

func (p *Parser) parseChangeColumn(pos Position, db, table string) (*ChangeColumnQuery, error) {
	if strings.ToUpper(p.peek().Str) == "COLUMN" {
		p.next()
	}

	n, err := p.parseColumnName()
	if err != nil {
		return nil, err
	}

	c, err := p.parseCreateColumn()
	if err != nil {
		return nil, err
	}

	q := &ChangeColumnQuery{
		Pos:      pos,
		Database: db,
		Table:    table,
		Name:     n,
		Column:   c,
	}

	switch strings.ToUpper(p.peek().Str) {
	case "FIRST":
		p.next()
		q.First = true
	case "AFTER":
		p.next()
		n, err := p.parseIdent()
		if err != nil {
			return nil, err
		}
		q.After = n
	}

	return q, nil
}

func (p *Parser) parseModifyColumn(pos Position, db, table string) (*ModifyColumnQuery, error) {
	c, err := p.parseCreateColumn()
	if err != nil {
		return nil, err
	}

	q := &ModifyColumnQuery{
		Pos:      pos,
		Database: db,
		Table:    table,
		Column:   c,
	}

	switch strings.ToUpper(p.peek().Str) {
	case "FIRST":
		p.next()
		q.First = true
	case "AFTER":
		p.next()
		n, err := p.parseIdent()
		if err != nil {
			return nil, err
		}
		q.After = n
	}

	return q, nil
}

func (p *Parser) parseAlterTableAdd(t *Token, db, table string) (Query, error) {
	tt := p.peek()
	switch strings.ToUpper(tt.Str) {
	case "CONSTRAINT":
		p.next()
		return p.parseAddConstraint(t, db, table)
	case "COLUMN":
		p.next()
		return p.parseAddColumn(t.Pos, db, table)
	case "INDEX", "KEY":
		p.next()
		return p.parseAddIndex(t.Pos, db, table, false)
	case "UNIQUE":
		p.next()
		nextTok := p.peek()
		if strings.ToUpper(nextTok.Str) == "INDEX" || strings.ToUpper(nextTok.Str) == "KEY" {
			p.next()
			return p.parseAddIndex(t.Pos, db, table, true)
		}
		// It's a UNIQUE constraint, not index
		return p.parseAddUniqueConstraint(t.Pos, db, table, "")
	case "PRIMARY":
		p.next()
		if _, err := p.acceptString("KEY"); err != nil {
			return nil, err
		}
		return p.parseAddPrimaryKey(t.Pos, db, table)
	default:
		// Default to column for backward compatibility
		return p.parseAddColumn(t.Pos, db, table)
	}
}

func (p *Parser) parseAddConstraint(t *Token, db, table string) (Query, error) {
	name, err := p.accept(IDENT)
	if err != nil {
		return nil, err
	}

	tp, err := p.accept(IDENT)
	if err != nil {
		return nil, err
	}

	tpStr := strings.ToUpper(tp.Str)

	switch tpStr {
	case "UNIQUE":
		return p.parseAddUniqueConstraint(t.Pos, db, table, name.Str)
	case "FOREIGN":
		if _, err := p.acceptString("KEY"); err != nil {
			return nil, err
		}
		return p.parseAddFKConstraint(t.Pos, db, table, name.Str)
	default:
		return nil, newError(tp, "Unexpected %s", tp.Str)
	}
}

func (p *Parser) parseAddIndex(pos Position, db, table string, unique bool) (*AddIndexQuery, error) {
	var name string

	// Index name is optional
	if p.peek().Type == IDENT {
		t, err := p.accept(IDENT)
		if err != nil {
			return nil, err
		}
		name = t.Str
	}

	if _, err := p.accept(LPAREN); err != nil {
		return nil, err
	}

	var columns []string
	for {
		col, err := p.parseColumnName()
		if err != nil {
			return nil, err
		}
		columns = append(columns, col)

		if p.peek().Type != COMMA {
			break
		}
		p.next()
	}

	if _, err := p.accept(RPAREN); err != nil {
		return nil, err
	}

	return &AddIndexQuery{
		Pos:      pos,
		Database: db,
		Table:    table,
		Name:     name,
		Columns:  columns,
		Unique:   unique,
	}, nil
}

func (p *Parser) parseAddPrimaryKey(pos Position, db, table string) (*AddConstraintQuery, error) {
	if _, err := p.accept(LPAREN); err != nil {
		return nil, err
	}

	cols, err := p.parseColumnNames()
	if err != nil {
		return nil, err
	}

	if _, err := p.accept(RPAREN); err != nil {
		return nil, err
	}

	return &AddConstraintQuery{
		Pos:      pos,
		Type:     "PRIMARY",
		Database: db,
		Table:    table,
		Name:     "PRIMARY",
		Columns:  cols,
	}, nil
}

func (p *Parser) parseAddUniqueConstraint(pos Position, db, table, name string) (*AddConstraintQuery, error) {
	// If no name provided, it might be provided here
	if name == "" && p.peek().Type == IDENT {
		t, err := p.accept(IDENT)
		if err != nil {
			return nil, err
		}
		name = t.Str
	}

	q := &AddConstraintQuery{
		Pos:      pos,
		Type:     "UNIQUE",
		Database: db,
		Table:    table,
		Name:     name,
	}

	if _, err := p.accept(LPAREN); err != nil {
		return nil, err
	}

	cols, err := p.parseColumnNames()
	if err != nil {
		return nil, err
	}
	q.Columns = cols

	if _, err := p.accept(RPAREN); err != nil {
		return nil, err
	}

	return q, nil
}

func (p *Parser) parseAddFKConstraint(pos Position, db, table, name string) (*AddFKQuery, error) {
	q := &AddFKQuery{
		Pos:      pos,
		Type:     "FOREIGN_KEY",
		Database: db,
		Table:    table,
		Name:     name,
	}

	if _, err := p.accept(LPAREN); err != nil {
		return nil, err
	}

	col, err := p.parseColumnName()
	if err != nil {
		return nil, err
	}

	q.Column = col

	if _, err := p.accept(RPAREN); err != nil {
		return nil, err
	}

	if _, err := p.acceptString("REFERENCES"); err != nil {
		return nil, err
	}

	refDB, refTable, err := p.parseSelectorIdent()
	if err != nil {
		return nil, err
	}

	q.RefDatabase = refDB
	q.RefTable = refTable

	if _, err := p.accept(LPAREN); err != nil {
		return nil, err
	}

	refCol, err := p.accept(IDENT)
	if err != nil {
		return nil, err
	}

	q.RefColumn = refCol.Str

	if _, err := p.accept(RPAREN); err != nil {
		return nil, err
	}

	for {
		if p.peek().Type != ON {
			break
		}

		p.next()

		t := p.next()
		switch t.Type {
		case UPDATE:
			t = p.next()
			switch t.Type {
			case IDENT:
				if !strings.EqualFold(t.Str, "CASCADE") {
					return nil, newError(t, "Unexpected %s", t.Type)
				}
				q.UpdateCascade = true
			case SET:
				if _, err := p.acceptString("NULL"); err != nil {
					return nil, err
				}
				q.UpdateSetNull = true
			default:
				return nil, newError(t, "Unexpected %s", t.Type)
			}

		case DELETE:
			t = p.next()
			switch t.Type {
			case IDENT:
				if !strings.EqualFold(t.Str, "CASCADE") {
					return nil, newError(t, "Unexpected %s", t.Type)
				}
				q.DeleteCascade = true
			case SET:
				if _, err := p.acceptString("NULL"); err != nil {
					return nil, err
				}
				q.DeleteSetNull = true
			default:
				return nil, newError(t, "Unexpected %s", t.Type)
			}

		default:
			return nil, newError(t, "exepcted update or delete, got %s", t.Type)
		}
	}

	return q, nil
}

func (p *Parser) parseRename() (Query, error) {
	t, err := p.accept(RENAME)
	if err != nil {
		return nil, err
	}

	if _, err := p.accept(TABLE); err != nil {
		return nil, err
	}

	q := &RenameTableQuery{Pos: t.Pos}

	db, table, err := p.parseSelectorIdent()
	if err != nil {
		return nil, err
	}
	q.Database = db
	q.FromName = table

	if _, err := p.acceptString("to"); err != nil {
		return nil, err
	}

	n, err := p.parseIdent()
	if err != nil {
		return nil, err
	}

	q.ToName = n

	return q, nil
}

func (p *Parser) parseTruncate() (Query, error) {
	_, err := p.accept(TRUNCATE)
	if err != nil {
		return nil, err
	}

	if p.peek().Type == TABLE {
		p.next()
	}

	db, table, err := p.parseSelectorIdent()
	if err != nil {
		return nil, err
	}

	q := &TruncateQuery{Database: db, Table: table}
	return q, nil
}

func (p *Parser) parseDrop() (Query, error) {
	t, err := p.accept(DROP)
	if err != nil {
		return nil, err
	}

	switch p.next().Type {
	case DATABASE:
		return p.parseDropDatabase(t.Pos)
	case TABLE:
		return p.parseDropTable(t.Pos)
	case INDEX:
		return p.parseDropIndex(t.Pos)
	default:
		return nil, newError(t, "Unexpected %s", t.Type)
	}
}

func (p *Parser) parseDropDatabase(pos Position) (*DropDatabaseQuery, error) {
	q := &DropDatabaseQuery{Pos: pos}

	if strings.ToUpper(p.peek().Str) == "IF" {
		p.next()
		if _, err := p.accept(EXISTS); err != nil {
			return nil, err
		}
		q.IfExists = true
	}

	t, err := p.accept(IDENT)
	if err != nil {
		return nil, err
	}
	q.Database = t.Str

	return q, nil
}

func (p *Parser) parseDropTable(pos Position) (*DropTableQuery, error) {
	q := &DropTableQuery{Pos: pos}

	if strings.ToUpper(p.peek().Str) == "IF" {
		p.next()
		if _, err := p.accept(EXISTS); err != nil {
			return nil, err
		}
		q.IfExists = true
	}

	db, table, err := p.parseSelectorIdent()
	if err != nil {
		return nil, err
	}
	q.Database = db
	q.Table = table

	return q, nil
}

func (p *Parser) parseDropIndex(pos Position) (*DropIndexQuery, error) {
	name, err := p.accept(IDENT)
	if err != nil {
		return nil, err
	}

	q := &DropIndexQuery{
		Pos:  pos,
		Name: name.Str,
	}

	// Optional ON table_name for MySQL compatibility
	if strings.ToUpper(p.peek().Str) == "ON" {
		p.next()
		table, err := p.accept(IDENT)
		if err != nil {
			return nil, err
		}
		q.Table = table.Str
	}

	return q, nil
}

func (p *Parser) parseAlterDrop(pos Position, db, table string) (*AlterDropQuery, error) {
	q := &AlterDropQuery{Pos: pos}
	q.Database = db
	q.Table = table

	t := p.next()
	switch strings.ToUpper(t.Str) {
	case "COLUMN":
		q.Type = "COLUMN"
	case "INDEX", "KEY":
		q.Type = "INDEX"
	case "PRIMARY":
		if _, err := p.acceptString("KEY"); err != nil {
			return nil, err
		}
		q.Type = "PRIMARY KEY"
		q.Item = "PRIMARY"
		// Primary key doesn't need an identifier after it
		return q, nil
	case "CONSTRAINT":
		q.Type = "CONSTRAINT"
	case "FOREIGN":
		if _, err := p.acceptString("key"); err != nil {
			return nil, err
		}
		q.Type = "FOREIGN KEY"
	default:
		return nil, newError(t, "Unexpected %s", t.Str)
	}

	// Check for IF EXISTS
	if strings.ToUpper(p.peek().Str) == "IF" {
		p.next()
		if _, err := p.acceptString("EXISTS"); err != nil {
			return nil, err
		}
		q.IfExists = true
	}

	c, err := p.accept(IDENT)
	if err != nil {
		return nil, err
	}

	q.Item = c.Str

	return q, nil
}

func (p *Parser) parseAlterAutoIncrement(pos Position, db, table string) (*AlterAutoIncrementQuery, error) {
	q := &AlterAutoIncrementQuery{Pos: pos}
	q.Database = db
	q.Table = table

	if _, err := p.accept(EQL); err != nil {
		return nil, err
	}

	n, err := p.accept(INT)
	if err != nil {
		return nil, err
	}

	i, err := strconv.Atoi(n.Str)
	if err != nil {
		return nil, err
	}
	q.Value = i

	return q, nil
}

func (p *Parser) parseShow() (*ShowQuery, error) {
	t, err := p.accept(SHOW)
	if err != nil {
		return nil, err
	}

	q := &ShowQuery{Pos: t.Pos}

	t, err = p.acceptAny(IDENT, INDEX)
	if err != nil {
		return nil, err
	}
	q.Type = t.Str

	switch strings.ToLower(q.Type) {
	case "full":
		// Handle "SHOW FULL PROCESSLIST" case
		nextToken, err := p.accept(IDENT)
		if err != nil {
			return nil, err
		}
		if strings.ToLower(nextToken.Str) != "processlist" {
			return nil, newError(nextToken, "Expected 'processlist' after 'full', got %s", nextToken.Str)
		}
		q.Type = "full processlist"
		return q, nil
	case "databases":
		return q, nil
	case "tables":
		// from what database is optional
		if p.peek().Type == FROM {
			p.next()
			t, err = p.accept(IDENT)
			if err != nil {
				return nil, err
			}
			q.Database = t.Str
		}
	case "columns", "index", "indexes":
		// from what table is required
		if _, err = p.accept(FROM); err != nil {
			return nil, err
		}
		db, tableName, err := p.parseSelectorIdent()
		if err != nil {
			return nil, err
		}
		q.Database = db
		q.Table = tableName
	case "processlist":
		// No additional parameters needed for processlist
		return q, nil
	default:
		return nil, newError(t, "Unexpected %s", q.Type)
	}

	return q, nil
}

func (p *Parser) parseSet() (*SetQuery, error) {
	t, err := p.accept(SET)
	if err != nil {
		return nil, err
	}

	q := &SetQuery{Pos: t.Pos}

	// Parse variable name (can be identifier or @identifier)
	var variable string
	if p.peek().Type == AT {
		atToken := p.next()
		varToken, err := p.accept(IDENT)
		if err != nil {
			return nil, err
		}
		variable = atToken.Str + varToken.Str
	} else {
		varToken, err := p.accept(IDENT)
		if err != nil {
			return nil, err
		}
		variable = varToken.Str
	}
	q.Variable = variable

	// Accept equals sign
	if _, err = p.accept(EQL); err != nil {
		return nil, err
	}

	// Parse value expression
	q.Value, err = p.parseExpr()
	if err != nil {
		return nil, err
	}

	return q, nil
}

func (p *Parser) parseCreate() (Query, error) {
	t, err := p.accept(CREATE)
	if err != nil {
		return nil, err
	}

	q := p.peek()
	switch p.peek().Type {
	case DATABASE:
		return p.parseCreateDatabase(t)
	case TABLE:
		return p.parseCreateTable(t)
	case INDEX:
		return p.parseCreateIndex(t, false)
	case IDENT:
		// Check for UNIQUE INDEX
		if strings.ToUpper(q.Str) == "UNIQUE" {
			p.next()
			if _, err := p.accept(INDEX); err != nil {
				return nil, err
			}
			return p.parseCreateIndex(t, true)
		}
		return nil, newError(t, "Unexpected %s", q.Str)
	default:
		return nil, newError(t, "Unexpected %s", q.Type)
	}
}

func (p *Parser) parseCreateDatabase(t *Token) (*CreateDatabaseQuery, error) {
	if _, err := p.accept(DATABASE); err != nil {
		return nil, err
	}

	s := &CreateDatabaseQuery{Pos: t.Pos}

	if strings.ToUpper(p.peek().Str) == "IF" {
		p.next()
		if _, err := p.accept(NOT); err != nil {
			return nil, err
		}
		if _, err := p.accept(EXISTS); err != nil {
			return nil, err
		}
		s.IfNotExists = true
	}

	t, err := p.accept(IDENT)
	if err != nil {
		return nil, err
	}
	s.Name = t.Str

	return s, nil
}

func (p *Parser) parseCreateTable(t *Token) (*CreateTableQuery, error) {
	if _, err := p.accept(TABLE); err != nil {
		return nil, err
	}

	s := &CreateTableQuery{Pos: t.Pos}

	if strings.ToUpper(p.peek().Str) == "IF" {
		p.next()
		if _, err := p.accept(NOT); err != nil {
			return nil, err
		}
		if _, err := p.accept(EXISTS); err != nil {
			return nil, err
		}
		s.IfNotExists = true
	}

	name, err := p.parseIdent()
	if err != nil {
		return nil, err
	}

	if p.peek().Type == PERIOD {
		p.next()
		table, err := p.parseIdent()
		if err != nil {
			return nil, err
		}
		s.Database = name
		s.Name = table
	} else {
		s.Name = name
	}

	if _, err := p.accept(LPAREN); err != nil {
		return nil, err
	}

	cols, err := p.parseCreateColumns()
	if err != nil {
		return nil, err
	}
	s.Columns = cols

	t = p.peek()
	if strings.EqualFold(t.Str, "PRIMARY") {
		p.next()
		if _, err := p.acceptString("KEY"); err != nil {
			return nil, err
		}
		if _, err := p.accept(LPAREN); err != nil {
			return nil, err
		}
		if _, err := p.acceptString("id"); err != nil {
			return nil, err
		}
		if _, err := p.accept(RPAREN); err != nil {
			return nil, err
		}
		if _, err := p.accept(COMMA); err != nil {
			return nil, err
		}
	}

loop:
	for {
		t = p.peek()
		switch t.Type {

		case IDENT:
			switch strings.ToUpper(t.Str) {
			case "UNIQUE":
				c, err := p.parseUniqueKey()
				if err != nil {
					return nil, err
				}
				s.Constraints = append(s.Constraints, c)
			default:
				return nil, newError(t, "Unexpected %s", t.Str)
			}

		case INDEX:
			i, err := p.parseIndex()
			if err != nil {
				return nil, err
			}
			s.Indexes = append(s.Indexes, i)

		case CONSTRAINT:
			c, err := p.parseConstraint()
			if err != nil {
				return nil, err
			}
			s.Constraints = append(s.Constraints, c)

		default:
			break loop
		}

		if p.peek().Type != COMMA {
			break loop
		}

		p.next()
	}

	if _, err := p.accept(RPAREN); err != nil {
		return nil, err
	}

	return s, nil
}

func (p *Parser) parseCreateIndex(t *Token, unique bool) (*CreateIndexQuery, error) {
	// If not unique, we need to accept INDEX token
	// If unique, we've already consumed the INDEX token in parseCreate
	if !unique {
		if _, err := p.accept(INDEX); err != nil {
			return nil, err
		}
	}

	name, err := p.parseIdent()
	if err != nil {
		return nil, err
	}

	if _, err := p.accept(ON); err != nil {
		return nil, err
	}

	db, table, err := p.parseSelectorIdent()
	if err != nil {
		return nil, err
	}

	if _, err := p.accept(LPAREN); err != nil {
		return nil, err
	}

	var columns []string

loop:
	for {
		name, err := p.parseColumnName()
		if err != nil {
			return nil, err
		}
		columns = append(columns, name)

		if p.peek().Type != COMMA {
			break loop
		}

		p.next()
	}

	if _, err := p.accept(RPAREN); err != nil {
		return nil, err
	}

	i := &CreateIndexQuery{
		Name:     name,
		Database: db,
		Table:    table,
		Columns:  columns,
		Pos:      t.Pos,
		Unique:   unique,
	}

	return i, nil
}

func (p *Parser) parseIndex() (*Index, error) {
	if _, err := p.accept(INDEX); err != nil {
		return nil, err
	}

	if _, err := p.accept(LPAREN); err != nil {
		return nil, err
	}

	i := &Index{}

loop:
	for {
		name, err := p.parseColumnName()
		if err != nil {
			return nil, err
		}
		i.Columns = append(i.Columns, name)

		if p.peek().Type != COMMA {
			break loop
		}

		p.next()
	}

	if _, err := p.accept(RPAREN); err != nil {
		return nil, err
	}

	return i, nil
}

func (p *Parser) parseConstraint() (CreateTableConstraint, error) {
	if _, err := p.accept(CONSTRAINT); err != nil {
		return nil, err
	}

	t, err := p.accept(IDENT)
	if err != nil {
		return nil, err
	}

	name := t.Str

	t, err = p.accept(IDENT)
	if err != nil {
		return nil, err
	}

	switch strings.ToUpper(t.Str) {
	case "FOREIGN":
		return p.parseFKConstraint(name)
	case "UNIQUE":
		return p.parseUniqueConstraint(name)
	default:
		return nil, newError(t, "Unexpected %s", t.Str)
	}
}

func (p *Parser) parseFKConstraint(name string) (*ForeginKey, error) {
	c := &ForeginKey{Name: name}

	if _, err := p.acceptString("KEY"); err != nil {
		return nil, err
	}

	if _, err := p.accept(LPAREN); err != nil {
		return nil, err
	}

	name, err := p.parseColumnName()
	if err != nil {
		return nil, err
	}

	if _, err := p.accept(RPAREN); err != nil {
		return nil, err
	}

	c.Column = name

	if _, err := p.acceptString("REFERENCES"); err != nil {
		return nil, err
	}

	refTable, err := p.parseIdent()
	if err != nil {
		return nil, err
	}

	c.RefTable = refTable

	if _, err := p.accept(LPAREN); err != nil {
		return nil, err
	}

	name, err = p.parseColumnName()
	if err != nil {
		return nil, err
	}

	if _, err := p.accept(RPAREN); err != nil {
		return nil, err
	}

	c.RefColumn = name

	t := p.peek()
	if t.Type == ON {
		p.next()
		if _, err := p.acceptString("DELETE"); err != nil {
			return nil, err
		}

		t = p.next()

		switch strings.ToUpper(t.Str) {
		case "CASCADE":
			c.DeleteCascade = true

		case "SET":
			if _, err := p.acceptString("NULL"); err != nil {
				return nil, err
			}
			c.DeleteSetNull = true

		default:
			return nil, newError(t, "Unexpected %s", t.Type)
		}
	}

	return c, nil
}

func (p *Parser) parseUniqueConstraint(name string) (*Constraint, error) {
	c := &Constraint{Name: name, Type: "UNIQUE"}

	if _, err := p.accept(LPAREN); err != nil {
		return nil, err
	}

loop:
	for {
		name, err := p.parseColumnName()
		if err != nil {
			return nil, err
		}
		c.Columns = append(c.Columns, name)

		if p.peek().Type != COMMA {
			break loop
		}

		p.next()
	}

	if _, err := p.accept(RPAREN); err != nil {
		return nil, err
	}

	return c, nil
}

func (p *Parser) parseUniqueKey() (*Constraint, error) {
	if _, err := p.acceptString("UNIQUE"); err != nil {
		return nil, err
	}
	if _, err := p.acceptString("KEY"); err != nil {
		return nil, err
	}

	t, err := p.accept(IDENT)
	if err != nil {
		return nil, err
	}

	c := &Constraint{Name: t.Str, Type: "UNIQUE"}

	if _, err := p.accept(LPAREN); err != nil {
		return nil, err
	}

loop:
	for {
		name, err := p.parseColumnName()
		if err != nil {
			return nil, err
		}
		c.Columns = append(c.Columns, name)

		if p.peek().Type != COMMA {
			break loop
		}

		p.next()
	}

	if _, err := p.accept(RPAREN); err != nil {
		return nil, err
	}

	return c, nil
}

func (p *Parser) parseCreateColumns() ([]*CreateColumn, error) {
	var columns []*CreateColumn

loop:
	for {
		t := p.peek()
		switch t.Type {
		case CONSTRAINT, INDEX:
			break loop
		case IDENT:
			switch t.Str {
			case "PRIMARY", "UNIQUE":
				break loop
			}
		}

		col, err := p.parseCreateColumn()
		if err != nil {
			return nil, err
		}
		columns = append(columns, col)

		if p.peek().Type != COMMA {
			break
		}

		p.next()
	}

	return columns, nil
}

func (p *Parser) parseColumnName() (string, error) {
	t := p.next()

	switch t.Type {
	case IDENT, STRING, TEXT, ORDER, GROUP, DESC:
		return t.Str, nil

	default:
		return "", newError(t, "Invalid column name, got %v", t.Type)
	}
}

func (p *Parser) parseCreateColumn() (*CreateColumn, error) {
	name, err := p.parseColumnName()
	if err != nil {
		return nil, err
	}

	c := &CreateColumn{Name: name}

	// Key is a shortcut for the primary key as an autoincrement int.
	k := p.peek()
	if k.Type == IDENT && strings.ToUpper(k.Str) == "KEY" {
		p.next()
		c.Type = Int
		c.Key = true
		c.AutoIncrement = true
		c.Unsigned = true

		if p.peek().Type == NOT {
			p.accept(NOT)
			if _, err := p.accept(NULL); err != nil {
				return nil, err
			}
		}
		return c, nil
	}

	if err := p.parseColumnType(c); err != nil {
		return nil, err
	}

	if err := p.parseColumnSize(c); err != nil {
		return nil, err
	}

	if p.peek().Type == UNSIGNED {
		p.next()
		c.Unsigned = true
	}

	// Parse column attributes in any order
	for {
		t := p.peek()
		consumed := false

		// Handle AUTO_INCREMENT or AUTOINCREMENT (SQLite style)
		if t.Type == IDENT && (strings.ToUpper(t.Str) == "AUTO_INCREMENT" || strings.ToUpper(t.Str) == "AUTOINCREMENT") {
			c.AutoIncrement = true
			p.next()
			consumed = true
		}

		// Handle NOT NULL or NULL
		if t.Type == NOT {
			p.next()
			if _, err := p.accept(NULL); err != nil {
				return nil, err
			}
			c.Nullable = false
			consumed = true
		} else if t.Type == NULL {
			p.next()
			c.Nullable = true
			consumed = true
		}

		// Handle PRIMARY KEY
		if t.Type == PRIMARY {
			p.next()
			if _, err := p.acceptString("KEY"); err != nil {
				return nil, err
			}
			c.Key = true
			consumed = true
		}

		// Handle DEFAULT
		if t.Type == DEFAULT {
			p.next()
			t = p.next()
			switch t.Type {
			case STRING:
				c.Default = "'" + t.Str + "'"

			case INT, FLOAT, TRUE, FALSE:
				c.Default = t.Str

			case IDENT:
				c.Default = t.Str
				if p.peek().Type == LPAREN {
					p.next()
					if _, err := p.accept(RPAREN); err != nil {
						return nil, err
					}
					c.Default += "()"
				}

			default:
				return nil, newError(t, "Invalid default value type %s", t.Str)
			}
			consumed = true
		}

		// If we didn't consume anything, we're done with column attributes
		if !consumed {
			break
		}
	}

	return c, nil
}

func (p *Parser) parseColumnSize(c *CreateColumn) error {
	if p.peek().Type != LPAREN {
		return nil
	}

	p.next()

	t, err := p.accept(INT)
	if err != nil {
		return err
	}

	c.Size = t.Str

	if p.peek().Type == COMMA {
		p.next()

		t, err = p.accept(INT)
		if err != nil {
			return err
		}
		c.Decimals = t.Str
	}

	if _, err := p.accept(RPAREN); err != nil {
		return err
	}

	return nil
}

func (p *Parser) parseColumnType(c *CreateColumn) error {
	t := p.next()
	switch t.Type {
	case INTEGER:
		c.Type = Int
	case BIGINT:
		c.Type = BigInt
	case DECIMAL:
		c.Type = Decimal
	case CHAR:
		c.Type = Char
	case VARCHAR:
		c.Type = Varchar
	case TEXT:
		c.Type = Text
	case MEDIUMTEXT:
		c.Type = MediumText
	case BOOL:
		c.Type = Bool
	case BLOB:
		c.Type = Blob
	case MEDIUMBLOB:
		c.Type = MediumBlob
	case DATETIME:
		c.Type = DatTime
	default:
		return newError(t, "Invalid column type %s", t.Str)
	}

	return nil
}

func (p *Parser) parseCommontTableExpressions() ([]*CommonTableExpressionExpr, error) {
	_, err := p.acceptString("WITH")
	if err != nil {
		return nil, err
	}

	var exprs []*CommonTableExpressionExpr

	for {
		var recursive bool
		t := p.peek()
		if t.Type == IDENT && strings.EqualFold(t.Str, "RECURSIVE") {
			recursive = true
			p.next()
		}

		t, err = p.accept(IDENT)
		if err != nil {
			return nil, err
		}

		if _, err = p.accept(AS); err != nil {
			return nil, err
		}

		if _, err = p.accept(LPAREN); err != nil {
			return nil, err
		}

		sel, err := p.parseSelect()
		if err != nil {
			return nil, err
		}

		if _, err = p.accept(RPAREN); err != nil {
			return nil, err
		}

		te := &CommonTableExpressionExpr{
			Expr:      sel,
			Alias:     t.Str,
			Recursive: recursive,
		}

		exprs = append(exprs, te)

		if p.peek().Type == COMMA {
			p.next()
		} else {
			break
		}
	}

	return exprs, nil
}

func (p *Parser) parseSelect() (*SelectQuery, error) {
	t := p.peek()

	s := &SelectQuery{
		Pos: t.Pos,
	}

	if t.Type == WITH {
		exprs, err := p.parseCommontTableExpressions()
		if err != nil {
			return nil, err
		}
		s.CommonTableExpressions = exprs
	}

	if _, err := p.accept(SELECT); err != nil {
		return nil, err
	}

	if p.peek().Type == DISTINCT {
		s.Distinct = true
		p.next()
	}

	columns, err := p.parseSelectColumns()
	if err != nil {
		return nil, err
	}
	s.Columns = columns

	// a simple select without from part
	switch p.peek().Type {
	case EOF, RPAREN:
		return s, nil
	}

	if p.peek().Type == FROM {
		from, err := p.parseFrom()
		if err != nil {
			return nil, err
		}
		s.From = from

		where, err := p.parseWhere()
		if err != nil {
			return nil, err
		}
		s.WherePart = where

		group, err := p.parseGroupBy()
		if err != nil {
			return nil, err
		}
		s.GroupByPart = group

		having, ok, err := p.parseHaving()
		if err != nil {
			return nil, err
		}
		if ok {
			s.HavingPart = having
		}
	}

	order, err := p.parseOrderBy()
	if err != nil {
		return nil, err
	}
	s.OrderByPart = order

	limit, err := p.parseLimit()
	if err != nil {
		return nil, err
	}
	s.LimitPart = limit

	union, err := p.parseUnion()
	if err != nil {
		return nil, err
	}
	s.UnionPart = union

	ok, err := p.parseForUpdate()
	if err != nil {
		return nil, err
	}
	s.ForUpdate = ok

	if p.peek().Type == WITH {
		p.next()
		if _, err := p.acceptString("ROLLUP"); err != nil {
			return nil, err
		}
		s.WithRollup = true
	}

	return s, nil
}

func (p *Parser) parseUnion() ([]*UnionExpr, error) {
	if p.peek().Type != UNION {
		return nil, nil
	}

	p.next()

	var queries []*UnionExpr

loop:
	for {
		var all bool
		if strings.EqualFold(p.peek().Str, "ALL") {
			all = true
			p.next()
		}

		q, err := p.parseSelect()
		if err != nil {
			return nil, err
		}
		queries = append(queries, &UnionExpr{Expr: q, All: all})

		switch p.peek().Type {
		case UNION:
			p.next()
			continue
		default:
			break loop
		}
	}

	return queries, nil
}

func (p *Parser) parseForUpdate() (bool, error) {
	if p.peek().Type != FOR {
		return false, nil
	}

	p.next()

	if _, err := p.accept(UPDATE); err != nil {
		return false, nil
	}

	return true, nil
}

func (p *Parser) parseLimit() (*Limit, error) {
	if p.peek().Type != LIMIT {
		return nil, nil
	}

	t := p.next()

	var e Expr
	rows := p.peek()
	switch rows.Type {
	case INT:
		p.next()
		e = &ConstantExpr{Pos: rows.Pos, Kind: INT, Value: rows.Str}

	case QUESTION, AT:
		var err error
		e, err = p.parseParameter()
		if err != nil {
			return nil, newError(t, "%s", err.Error())
		}
	default:
		return nil, newError(t, "Unexpected %s after LIMIT", t.Str)
	}

	limit := &Limit{Pos: t.Pos, RowCount: e}

	if p.peek().Type == COMMA {
		p.next()

		var e2 Expr
		offset := p.peek()
		switch rows.Type {
		case INT:
			p.next()
			e2 = &ConstantExpr{Pos: offset.Pos, Kind: INT, Value: offset.Str}

		case QUESTION, AT:
			var err error
			e2, err = p.parseParameter()
			if err != nil {
				return nil, newError(t, "%s", err.Error())
			}
		default:
			return nil, newError(t, "Unexpected %s after LIMIT", t.Str)
		}

		// when both values are specified then the first one is the offset
		// and the second is the number of rows.
		limit.Offset = e
		limit.RowCount = e2
	}

	return limit, nil
}

func (p *Parser) parseOrderBy() ([]*OrderColumn, error) {
	if p.peek().Type != ORDER {
		return nil, nil
	}

	p.next()
	_, err := p.accept(BY)
	if err != nil {
		return nil, err
	}

	var columns []*OrderColumn

loop:
	for {
		// ORDER BY rand()
		if p.peek().Type == IDENT && p.peekTwo().Type == LPAREN {
			expr, err := p.parseCallExpr()
			if err != nil {
				return nil, err
			}
			orderCol := &OrderColumn{Expr: expr}
			columns = append(columns, orderCol)

		} else {
			col, err := p.parseColumnNameExpr()
			if err != nil {
				return nil, err
			}

			orderCol := &OrderColumn{Expr: col}
			columns = append(columns, orderCol)

			if p.peek().Type == IS {
				p.next()

				var operator Type
				if p.peek().Type == NOT {
					operator = ISNOT
					p.next()
				} else {
					operator = IS
				}

				if _, err := p.accept(NULL); err != nil {
					return nil, err
				}

				orderCol.Expr = &BinaryExpr{
					Left:     orderCol.Expr,
					Right:    &ConstantExpr{Kind: NULL},
					Operator: operator,
				}
			}

			t := p.peek()
			switch t.Type {
			case ASC, DESC, RANDOM:
				p.next()
				orderCol.Type = t.Type
			}
		}

		switch p.peek().Type {
		case COMMA:
			p.next()
			continue
		default:
			break loop
		}
	}

	return columns, nil
}

func (p *Parser) parseHaving() (*WherePart, bool, error) {
	if p.peek().Type != HAVING {
		return nil, false, nil
	}
	p.next()

	t, err := p.parseHavingPart()
	if err != nil {
		return nil, false, err
	}

	return t, true, nil
}

func (p *Parser) parseHavingPart() (*WherePart, error) {
	exp, err := p.parseBooleanExpr()
	if err != nil {
		return nil, err
	}
	return &WherePart{Pos: exp.Position(), Expr: exp}, nil
}

func (p *Parser) parseGroupBy() ([]Expr, error) {
	if p.peek().Type != GROUP {
		return nil, nil
	}

	p.next()
	_, err := p.accept(BY)
	if err != nil {
		return nil, err
	}

	var columns []Expr

	for {
		col, err := p.parseSelectColumnExpr()
		if err != nil {
			return nil, err
		}

		columns = append(columns, col)
		if p.peek().Type != COMMA {
			break
		}
		p.next()
	}

	return columns, nil
}

func (p *Parser) parseWhere() (*WherePart, error) {
	if p.peek().Type != WHERE {
		return nil, nil
	}
	t := p.next()
	exp, err := p.parseBooleanExpr()
	if err != nil {
		return nil, err
	}
	return &WherePart{Pos: t.Pos, Expr: exp}, nil
}

func (p *Parser) parseSelectColumns() ([]Expr, error) {
	t := p.peek()

	if t.Type == MUL {
		p.next()
		return []Expr{&AllColumnsExpr{Pos: t.Pos}}, nil
	}

	var columns []Expr

loop:
	for {
		exp, err := p.parseSelectColumnExpr()
		if err != nil {
			return nil, err
		}
		columns = append(columns, exp)

		t = p.peek()
		if t.Type != COMMA {
			if t.Type == IDENT {
				return nil, newError(t, "ParseColumns: Unexpected IDENT '%s' at %s", t.Str, t.Pos)
			}
			break loop
		}

		p.next()

		// allow a trailing comma
		if p.peek().Type == FROM {
			break loop
		}
	}

	return columns, nil
}

func (p *Parser) parseSelectColumnExpr() (Expr, error) {
	exp, err := p.parseBooleanExpr()
	if err != nil {
		return nil, err
	}

	if strings.ToUpper(p.peek().Str) == "OVER" {
		exp, err = p.parseWindowFunction(exp)
		if err != nil {
			return nil, err
		}
	}

	if p.peek().Type == AS {
		p.next()
		t := p.next()
		var alias string
		switch t.Type {
		case IDENT, STRING, TEXT, DESC:
			alias = t.Str
		default:
			return nil, newError(t, "Expecting alias, got %s", t.Str)
		}

		// if the expresion is a simple column name then don't create a SelectColumnExpr.
		if sel, ok := exp.(*ColumnNameExpr); ok {
			sel.Alias = alias
			return sel, nil
		}

		return &SelectExpr{Expr: exp, Alias: t.Str}, nil
	}

	return exp, nil
}

func (p *Parser) parseWindowFunction(exp Expr) (*WindowFuncExpr, error) {
	call, ok := exp.(*CallExpr)
	if !ok {
		return nil, newError(p.peek(), "expecting window function, got %T", exp)
	}

	w := &WindowFuncExpr{
		Expr: call,
	}

	if _, err := p.acceptString("OVER"); err != nil {
		return nil, err
	}

	if _, err := p.accept(LPAREN); err != nil {
		return nil, err
	}

	if p.peek().Type == IDENT {
		if _, err := p.acceptString("PARTITION"); err != nil {
			return nil, err
		}
		if _, err := p.accept(BY); err != nil {
			return nil, err
		}

		for {
			expr, err := p.parseColumnNameExpr()
			if err != nil {
				return nil, err
			}
			w.Over = append(w.Over, expr)

			if p.peek().Type == ORDER {
				exprs, err := p.parseOrderBy()
				if err != nil {
					return nil, err
				}
				w.OrderExprs = exprs
			}

			if p.peek().Type == COMMA {
				p.next()
				continue
			}

			break
		}
	}

	if _, err := p.accept(RPAREN); err != nil {
		return nil, err
	}

	if p.peek().Type == AS {
		p.next()
		w.Alias = p.next().Str
	}

	return w, nil
}

func (p *Parser) parseFrom() ([]SqlFrom, error) {
	_, err := p.accept(FROM)
	if err != nil {
		return nil, err
	}

	var froms []SqlFrom

	for {
		f, err := p.parseSqlFrom()
		if err != nil {
			return nil, err
		}
		froms = append(froms, f)

		if p.peek().Type != COMMA {
			break
		}

		p.next()
	}

	return froms, nil
}

func (p *Parser) parseSqlFrom() (SqlFrom, error) {
	t := p.peek()
	// is a subquery
	if t.Type == LPAREN {
		sel, err := p.parseParenExpr()
		if err != nil {
			return nil, err
		}

		var from *FromExpr

		if p.peek().Type == AS {
			p.next()
			t = p.next()
			switch t.Type {
			case IDENT, STRING, TEXT:
				from = &FromExpr{From: sel, Alias: t.Str}
			default:
				return nil, newError(t, "Expecting alias, got %s", t.Str)
			}
		} else if p.peek().Type == IDENT {
			t, err = p.accept(IDENT)
			if err != nil {
				return nil, err
			}
			from = &FromExpr{From: sel, Alias: t.Str}
		} else {
			return sel, nil
		}

		switch p.peek().Type {
		case LEFT, RIGHT, INNER, OUTER, CROSS, JOIN:
			joins, err := p.parseJoins()
			if err != nil {
				return nil, err
			}
			from.Joins = joins
		}

		return from, nil
	}

	return p.parseFromTable(t)
}

func (p *Parser) parseFromTable(t *Token) (*Table, error) {
	table := &Table{Pos: t.Pos}

	db, tableName, err := p.parseSelectorIdent()
	if err != nil {
		return nil, err
	}

	table.Database = db
	table.Name = tableName

	switch p.peek().Type {
	case AS:
		p.next()
		t = p.next()
		switch t.Type {
		case IDENT, STRING, TEXT:
			table.Alias = t.Str
		default:
			return nil, newError(t, "Expecting alias, got %s", t.Str)
		}
	case IDENT:
		t, err = p.accept(IDENT)
		if err != nil {
			return nil, err
		}
		table.Alias = t.Str
	}

	switch p.peek().Type {
	case LEFT, RIGHT, INNER, OUTER, CROSS, JOIN:
		joins, err := p.parseJoins()
		if err != nil {
			return nil, err
		}
		table.Joins = joins
	}

	return table, nil
}

func (p *Parser) parseJoins() ([]*Join, error) {
	var joins []*Join

loop:
	for {
		var tp Type

		t := p.peek()
		switch t.Type {
		case LEFT, RIGHT, INNER, OUTER, CROSS:
			tp = t.Type
			p.next()
			if _, err := p.accept(JOIN); err != nil {
				return nil, err
			}
		case JOIN:
			tp = JOIN
			p.next()
		default:
			break loop
		}

		expr, err := p.parseSqlFrom()
		if err != nil {
			return nil, err
		}
		join := &Join{Pos: t.Pos, TableExpr: expr, Type: tp}

		// parse the alias part
		switch p.peek().Type {
		case AS:
			p.next()
			t = p.next()
			switch t.Type {
			case IDENT, STRING, TEXT:
				join.Alias = t.Str
			default:
				return nil, newError(t, "Expecting alias, got %s", t.Str)
			}

		case IDENT:
			t, err := p.accept(IDENT)
			if err != nil {
				return nil, err
			}
			join.Alias = t.Str
		}

		if p.peek().Type == ON {
			p.next()
			exp, err := p.parseBooleanExpr()
			if err != nil {
				return nil, err
			}
			join.On = exp
		}

		joins = append(joins, join)
	}

	return joins, nil
}

// parses a 'name' or a 'name.selector' expression
func (p *Parser) parseSelectorIdent() (string, string, error) {
	a, err := p.parseIdent()
	if err != nil {
		return "", "", err
	}

	if p.peek().Type == PERIOD {
		p.next()
		b, err := p.parseIdent()
		if err != nil {
			return "", "", err
		}
		return a, b, nil
	}

	return "", a, nil
}

func (p *Parser) parseIdent() (string, error) {
	t := p.next()
	switch t.Type {
	case IDENT, ORDER, GROUP, DESC, TEXT:
		return t.Str, nil
	default:
		return "", newError(t, "Expected ident, got %s: %s", t.Type, t.Str)
	}
}

func (p *Parser) parseColumnNameExpr() (*ColumnNameExpr, error) {
	t := p.peek()

	table, name, err := p.parseSelectorIdent()
	if err != nil {
		return nil, err
	}

	return &ColumnNameExpr{Pos: t.Pos, Table: table, Name: name}, nil
}

func (p *Parser) parseColumnExpr() (Expr, error) {
	t := p.peek()

	table, name, err := p.parseSelecColumnIdent()
	if err != nil {
		return nil, err
	}

	if name == "*" {
		return &AllColumnsExpr{Pos: t.Pos, Table: table}, nil
	}

	return &ColumnNameExpr{Pos: t.Pos, Table: table, Name: name}, nil
}

// parses a select column expression like: 'name', 'a.*' or 'a.name'
func (p *Parser) parseSelecColumnIdent() (string, string, error) {
	s, err := p.parseIdent()
	if err != nil {
		return "", "", err
	}

	if p.peek().Type == PERIOD {
		p.next()
		if p.peek().Type == MUL {
			p.next()
			return s, "*", nil
		}

		b, err := p.parseIdent()
		if err != nil {
			return "", "", err
		}
		return s, b, nil
	}

	return "", s, nil
}

func (p *Parser) parseBooleanExpr() (Expr, error) {
	lh, err := p.parseBooleanTerm()
	if err != nil {
		return nil, err
	}
	var e Expr = lh

loop:
	for {
		t := p.peek()
		switch t.Type {
		case OR:
			p.next()
			rh, err := p.parseBooleanTerm()
			if err != nil {
				return nil, err
			}

			e = &BinaryExpr{Left: e, Right: rh, Operator: t.Type}
		default:
			break loop
		}
	}

	return e, nil
}

func (p *Parser) parseBooleanTerm() (Expr, error) {
	lh, err := p.parseNotFactor()
	if err != nil {
		return nil, err
	}

	var e Expr = lh
loop:
	for {
		t := p.peek()
		switch t.Type {
		case AND:
			p.next()
			rh, err := p.parseNotFactor()
			if err != nil {
				return nil, err
			}

			e = &BinaryExpr{Left: e, Right: rh, Operator: t.Type}
		default:
			break loop
		}
	}

	return e, nil
}

func (p *Parser) parseNotFactor() (Expr, error) {
	t := p.peek()
	switch t.Type {
	case NT:
		p.next()
		exp, err := p.parseRelation()
		if err != nil {
			return nil, err
		}
		return &UnaryExpr{Pos: t.Pos, Operator: t.Type, Operand: exp}, nil

	case NOT:
		p.next()
		if p.peek().Type == EXISTS {
			t.Type = NOTEXISTS
			p.next()
		}
		exp, err := p.parseRelation()
		if err != nil {
			return nil, err
		}
		return &UnaryExpr{Pos: t.Pos, Operator: t.Type, Operand: exp}, nil

	case EXISTS, NOTEXISTS:
		p.next()
		exp, err := p.parseRelation()
		if err != nil {
			return nil, err
		}
		return &UnaryExpr{Pos: t.Pos, Operator: t.Type, Operand: exp}, nil
	}

	return p.parseRelation()
}

func (p *Parser) parseRelation() (Expr, error) {
	lh, err := p.parseExpr()
	if err != nil {
		return nil, err
	}

	var e Expr = lh
loop:
	for {
		t := p.peek()
		switch t.Type {
		case NOT:
			p.next()
			t = p.peek()
			switch t.Type {
			case EXISTS:
				p.next()
				rh, err := p.parseExpr()
				if err != nil {
					return nil, err
				}

				e = &BinaryExpr{
					Left:     e,
					Right:    rh,
					Operator: NOTEXISTS,
				}
			case LIKE:
				p.next()
				rh, err := p.parseExpr()
				if err != nil {
					return nil, err
				}

				e = &BinaryExpr{
					Left:     e,
					Right:    rh,
					Operator: NOTLIKE,
				}
			case IN:
				rh, err := p.parseInExpr()
				if err != nil {
					return nil, err
				}

				e = &BinaryExpr{
					Left:     e,
					Right:    rh,
					Operator: NOTIN,
				}
			default:
				return nil, newError(t, "Unexpected %s after NOT", t.Str)
			}
		case EQL, NEQ, LSS, LEQ, GTR, GEQ, LIKE:
			p.next()
			rh, err := p.parseExpr()
			if err != nil {
				return nil, err
			}

			e = &BinaryExpr{
				Left:     e,
				Right:    rh,
				Operator: t.Type,
			}
		case IS:
			p.next()
			tp := IS

			if p.peek().Type == NOT {
				tp = ISNOT
				p.next()
			}

			rh, err := p.parseExpr()
			if err != nil {
				return nil, err
			}

			e = &BinaryExpr{
				Left:     e,
				Right:    rh,
				Operator: tp,
			}
		case IN:
			rh, err := p.parseInExpr()
			if err != nil {
				return nil, err
			}

			e = &BinaryExpr{
				Left:     e,
				Right:    rh,
				Operator: t.Type,
			}
		case BETWEEN:
			rh, err := p.parseBetweenExpr()
			if err != nil {
				return nil, err
			}

			e = &BinaryExpr{
				Left:     e,
				Right:    rh,
				Operator: t.Type,
			}
		default:
			break loop
		}
	}

	return e, nil
}

func (p *Parser) parseBetweenExpr() (*BetweenExpr, error) {
	p.next()

	left, err := p.parseExpr()
	if err != nil {
		return nil, err
	}

	if _, err := p.accept(AND); err != nil {
		return nil, err
	}

	right, err := p.parseExpr()
	if err != nil {
		return nil, err
	}

	return &BetweenExpr{LExpr: left, RExpr: right}, nil
}

func (p *Parser) parseInExpr() (*InExpr, error) {
	p.next()

	if p.peek().Type != LPAREN {
		exp, err := p.parseExpr()
		if err != nil {
			return nil, err
		}
		return &InExpr{LParen: exp.Position(), Values: []Expr{exp}, RParen: exp.Position()}, nil
	}

	lp, err := p.accept(LPAREN)
	if err != nil {
		return nil, err
	}

	var values []Expr
	if p.peek().Type == SELECT {
		s, err := p.parseSelect()
		if err != nil {
			return nil, err
		}
		values = append(values, s)
	} else {
		values, err = p.parseExpressionList()
		if err != nil {
			return nil, err
		}
	}

	rp, err := p.accept(RPAREN)
	if err != nil {
		return nil, err
	}

	return &InExpr{LParen: lp.Pos, Values: values, RParen: rp.Pos}, nil
}

func (p *Parser) parseExpr() (Expr, error) {
	lh, err := p.parseTerm()
	if err != nil {
		return nil, err
	}

	var e Expr = lh

loop:
	for {
		t := p.peek()
		switch t.Type {
		case ADD, SUB:
			p.next()
			rh, err := p.parseTerm()
			if err != nil {
				return nil, err
			}

			e = &BinaryExpr{Left: e, Right: rh, Operator: t.Type}
		default:
			break loop
		}
	}

	return e, nil
}

func (p *Parser) parseTerm() (Expr, error) {
	lh, err := p.parseSignedFactor()
	if err != nil {
		return nil, err
	}

	var e Expr = lh

loop:
	for {
		t := p.peek()
		switch t.Type {
		case MUL, DIV, MOD, LSF, ANB:
			p.next()
			rh, err := p.parseSignedFactor()
			if err != nil {
				return nil, err
			}

			e = &BinaryExpr{Left: e, Right: rh, Operator: t.Type}
		default:
			break loop
		}
	}

	return e, nil
}

func (p *Parser) parseSignedFactor() (Expr, error) {
	t := p.peek()
	switch t.Type {
	case ADD, SUB:
		p.next()
		exp, err := p.parseFactor()
		if err != nil {
			return nil, err
		}
		return &UnaryExpr{Pos: t.Pos, Operator: t.Type, Operand: exp}, nil
	default:
		return p.parseFactor()
	}
}

func parseValue(t Type, s string) (interface{}, error) {
	switch t {
	case INT:
		return strconv.Atoi(s)
	case FLOAT:
		return strconv.ParseFloat(s, 64)
	case STRING:
		return s, nil
	case NULL:
		return nil, nil
	case TRUE:
		return true, nil
	case FALSE:
		return false, nil
	default:
		return nil, fmt.Errorf("invalid value type: %v", t)
	}
}

func (p *Parser) nextParameter(name string) (interface{}, error) {
	if len(p.Params) == 0 {
		return nil, fmt.Errorf("parameter without a value")
	}

	v := p.Params[0]

	// if the param is a map then assume is a named params object
	m, ok := v.(map[string]interface{})
	if ok {
		return m[name], nil
	}

	if !p.NamedParams {
		p.Params = p.Params[1:]
	}

	return v, nil
}

func (p *Parser) parseFactor() (Expr, error) {
	t := p.peek()
	switch t.Type {
	case INT, FLOAT, NULL, TRUE, FALSE, HEX:
		p.next()
		return &ConstantExpr{Pos: t.Pos, Kind: t.Type, Value: t.Str}, nil

	case STRING:
		p.next()
		if p.ReplaceParams {
			v, err := parseValue(STRING, t.Str)
			if err != nil {
				return nil, newError(t, "%s", err.Error())
			}
			return &ParameterExpr{Pos: t.Pos, Name: "", Value: v}, nil
		}
		return &ConstantExpr{Pos: t.Pos, Kind: STRING, Value: t.Str}, nil

	case GROUP:
		p.next()
		return &ColumnNameExpr{Pos: t.Pos, Table: "", Name: t.Str}, nil

	case DEFAULT:
		p.next()
		return &ConstantExpr{Pos: t.Pos, Kind: t.Type, Value: t.Str}, nil

	case MUL:
		p.next()
		return &AllColumnsExpr{Pos: t.Pos}, nil

	case QUESTION, AT:
		param, err := p.parseParameter()
		if err != nil {
			return nil, newError(t, "%s", err.Error())
		}
		return param, nil

	case IDENT, DISTINCT, ORDER, VALUES:
		switch strings.ToUpper(t.Str) {
		case "GROUP_CONCAT":
			return p.parseGroupConcat()
		case "INTERVAL":
			switch p.peekTwo().Type {
			case INT, QUESTION, AT:
				return p.parseInterval()
			}
		case "VALUES":
			if p.peekTwo().Type == LPAREN {
				return p.parseValuesExpr()
			}
		}

		if p.peekTwo().Type == LPAREN {
			switch strings.ToUpper(t.Str) {
			case "COUNT":
				return p.parseCount()
			case "VALUES":
				return p.parseValuesExpr()
			default:
				return p.parseCallExpr()
			}
		}

		return p.parseColumnExpr()

	case DESC:
		return p.parseColumnExpr()

	case LPAREN:
		return p.parseParenExpr()

	case CASE:
		return p.parseCaseExpr()

	default:
		return nil, newError(t, "Expecting expression, got %s", t.Type)
	}
}

func (p *Parser) parseParameter() (*ParameterExpr, error) {
	t := p.next()

	var name string

	switch t.Type {
	case QUESTION:
	case AT:
		tk, err := p.accept(IDENT)
		if err != nil {
			return nil, newError(tk, "%s", err.Error())
		}
		name = tk.Str
	default:
		return nil, newError(t, "Expecting parameter, got %s", t.Str)
	}

	v, err := p.nextParameter(name)
	if err != nil {
		return nil, newError(t, "%s", err.Error())
	}

	param := &ParameterExpr{Pos: t.Pos, Name: name, Value: v}
	return param, nil
}

func (p *Parser) parseParenExpr() (*ParenExpr, error) {
	lparen, err := p.accept(LPAREN)
	if err != nil {
		return nil, err
	}

	var exp Expr
	if p.peek().Type == SELECT {
		exp, err = p.parseSelect()
	} else {
		exp, err = p.parseBooleanExpr()
	}

	if err != nil {
		return nil, err
	}

	rparen, err := p.accept(RPAREN)
	if err != nil {
		return nil, err
	}

	return &ParenExpr{LParen: lparen.Pos, X: exp, RParen: rparen.Pos}, nil
}

func (p *Parser) parseInterval() (*DateIntervalExpr, error) {
	p.next()

	// Check if next token is a parameter or integer
	t := p.peek()
	var valueExpr Expr
	var value int

	switch t.Type {
	case INT:
		// Traditional static interval: INTERVAL 1 DAY
		n, err := p.accept(INT)
		if err != nil {
			return nil, err
		}

		i, err := strconv.Atoi(n.Str)
		if err != nil {
			return nil, err
		}
		value = i

	case QUESTION, AT:
		// Parameterized interval: INTERVAL ? DAY
		paramExpr, err := p.parseParameter()
		if err != nil {
			return nil, err
		}
		valueExpr = paramExpr

	default:
		return nil, newError(t, "Expected interval value (number or parameter), got %s", t.Str)
	}

	tp, err := p.accept(IDENT)
	if err != nil {
		return nil, err
	}

	expr := &DateIntervalExpr{
		Value:     value,
		ValueExpr: valueExpr,
		Type:      tp.Str,
	}

	return expr, nil
}

func (p *Parser) parseCaseExpr() (*CaseExpr, error) {
	t, err := p.accept(CASE)
	if err != nil {
		return nil, err
	}

	caseExpr := &CaseExpr{
		Pos: t.Pos,
	}

LOOP:
	for {
		t = p.peek()
		switch t.Type {
		case WHEN:
			p.next()
			exp, err := p.parseBooleanTerm()
			if err != nil {

				return nil, err
			}
			t, err = p.accept(THEN)
			if err != nil {
				return nil, err
			}
			thenExp, err := p.parseExpr()
			if err != nil {
				return nil, err
			}
			caseExpr.WhenExprs = append(caseExpr.WhenExprs, &ThenExpr{
				Pos:  t.Pos,
				Expr: exp,
				Then: thenExp,
			})

		case ELSE:
			p.next()
			exp, err := p.parseExpr()
			if err != nil {
				return nil, err
			}
			caseExpr.Else = exp

		default:
			if _, err := p.acceptString("END"); err != nil {
				return nil, err
			}
			break LOOP
		}
	}

	return caseExpr, nil
}

func (p *Parser) parseCount() (*CountExpr, error) {
	t, err := p.acceptString("COUNT")
	if err != nil {
		return nil, err
	}

	ce := &CountExpr{
		Pos: t.Pos,
	}

	if _, err := p.accept(LPAREN); err != nil {
		return nil, err
	}

	if p.peek().Type == DISTINCT {
		ce.Distinct = true
		p.next()
	}

	for {
		exp, err := p.parseExpr()
		if err != nil {
			return nil, err
		}
		ce.Expressions = append(ce.Expressions, exp)

		t = p.peek()
		if t.Type == COMMA {
			p.next()
			continue
		}

		break
	}

	if _, err := p.accept(RPAREN); err != nil {
		return nil, err
	}

	return ce, nil
}

func (p *Parser) parseGroupConcat() (*GroupConcatExpr, error) {
	t := p.next()
	switch t.Type {
	case IDENT:
	default:
		return nil, newError(t, "Expecting expression, got %s", t.Type)
	}

	if _, err := p.accept(LPAREN); err != nil {
		return nil, err
	}

	gr := &GroupConcatExpr{}

	t = p.peek()
	if t.Type == DISTINCT {
		p.next()
		gr.Distinct = true
	}

	for {
		exp, err := p.parseExpr()
		if err != nil {
			return nil, err
		}
		gr.Expressions = append(gr.Expressions, exp)

		t = p.peek()
		if t.Type == COMMA {
			p.next()
			continue
		}

		break
	}

	orderBy, err := p.parseOrderBy()
	if err != nil {
		return nil, err
	}
	gr.OrderByPart = orderBy

	t = p.peek()

	if strings.ToUpper(t.Str) == "SEPARATOR" {
		p.next()

		expr, err := p.parseExpr()
		if err != nil {
			return nil, err
		}

		gr.Separator = expr
	}

	if _, err := p.accept(RPAREN); err != nil {
		return nil, err
	}

	return gr, nil
}

func (p *Parser) parseValuesExpr() (*ValuesExpr, error) {
	t, err := p.acceptString("VALUES")
	if err != nil {
		return nil, err
	}

	if _, err := p.accept(LPAREN); err != nil {
		return nil, err
	}

	col, err := p.parseColumnNameExpr()
	if err != nil {
		return nil, err
	}

	if _, err := p.accept(RPAREN); err != nil {
		return nil, err
	}

	return &ValuesExpr{
		Pos:    t.Pos,
		Column: col,
	}, nil
}

func (p *Parser) parseCallExpr() (*CallExpr, error) {
	t := p.next()
	switch t.Type {
	case IDENT, DISTINCT:
	default:
		return nil, newError(t, "Expecting expression, got %s", t.Type)
	}

	if _, err := p.accept(LPAREN); err != nil {
		return nil, err
	}

	var err error
	var args []Expr
	if p.peek().Type != RPAREN {
		args, err = p.parseExpressionList()
		if err != nil {
			return nil, err
		}
	}

	if _, err := p.accept(RPAREN); err != nil {
		return nil, err
	}

	call := &CallExpr{Pos: t.Pos, Name: t.Str, Args: args}

	return call, nil
}

func (p *Parser) parseExpressionList() ([]Expr, error) {
	var args []Expr

	for {
		exp, err := p.parseBooleanExpr()
		if err != nil {
			return nil, err
		}
		args = append(args, exp)

		if p.peek().Type != COMMA {
			break
		}

		p.next()
	}

	return args, nil
}

func (p *Parser) peek() *Token {
	if p.lexIdex >= len(p.lexer.Tokens) {
		return &Token{Type: EOF}
	}
	return p.lexer.Tokens[p.lexIdex]
}

// peek two positions forward
func (p *Parser) peekTwo() *Token {
	i := p.lexIdex + 1
	if i >= len(p.lexer.Tokens) {
		return &Token{Type: EOF}
	}
	return p.lexer.Tokens[i]
}

func (p *Parser) next() *Token {
	if p.lexIdex >= len(p.lexer.Tokens) {
		return &Token{Type: EOF}
	}
	t := p.lexer.Tokens[p.lexIdex]
	p.lexIdex++
	return t
}

func (p *Parser) acceptAny(types ...Type) (*Token, error) {
	t := p.next()

	for _, tp := range types {
		if t.Type == tp {
			return t, nil
		}
	}

	return t, newError(t, "Unexpected %v (%s)", t.Type, t.Str)
}

func (p *Parser) accept(k Type) (*Token, error) {
	t := p.next()
	if t.Type != k {
		return t, newError(t, "Expecting %v got %v (%s)", k, t.Type, t.Str)
	}
	return t, nil
}

func (p *Parser) acceptString(s string) (*Token, error) {
	t := p.next()

	// don't check if it is of type string. Maybe we want to check
	// if it is the str "ADD" but ADD is an ident for '+'

	if !strings.EqualFold(t.Str, s) {
		return t, newError(t, "Expecting %s, got %s", s, t.Str)
	}
	return t, nil
}
