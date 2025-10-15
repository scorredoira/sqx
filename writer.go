package sqx

import (
	"bytes"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/scorredoira/sim/src/lib/clock"
)

var ValidFuncs []string

type writer struct {
	currentQuery      Query
	query             Query
	inMemoryTables    []string
	isCommonTableExpr bool
	buf               *bytes.Buffer
	Location          *time.Location
	Prefix            string
	Namespace         string
	driver            string
	Database          string
	params            []interface{}
	WhitelistFuncs    []string
	ReplaceParams     bool
	EscapeIdents      bool
	Format            bool
	Clock             *clock.Clock
}

func NewWriter(q Query, database, prefix, namespace, driver string, c *clock.Clock) *writer {
	if driver == "" {
		driver = "mysql"
	}

	if c == nil {
		c = clock.NewClock()
	}

	return &writer{
		buf:          new(bytes.Buffer),
		query:        q,
		currentQuery: q,
		Database:     database,
		Prefix:       prefix,
		Namespace:    namespace,
		driver:       driver,
		EscapeIdents: true,
		Clock:        c,
	}
}

// ToSql returns the parsed query
func ToSql(q Query, database, prefix, namespace, driver string, c *clock.Clock) (string, []interface{}, error) {
	return NewWriter(q, database, prefix, namespace, driver, c).Write()
}

func (p *writer) Write() (string, []interface{}, error) {
	switch t := p.query.(type) {
	case nil:
		return "", nil, fmt.Errorf("empty query")
	case *SelectQuery:
		err := p.writeSelect(t)
		if err != nil {
			return "", nil, err
		}
	case *InsertQuery:
		err := p.writeInsert(t)
		if err != nil {
			return "", nil, err
		}
	case *UpdateQuery:
		err := p.writeUpdate(t)
		if err != nil {
			return "", nil, err
		}
	case *DeleteQuery:
		err := p.writeDelete(t)
		if err != nil {
			return "", nil, err
		}
	case *CreateTableQuery:
		err := p.writeCreateTable(t)
		if err != nil {
			return "", nil, err
		}
	case *CreateDatabaseQuery:
		err := p.writeCreateDatabase(t)
		if err != nil {
			return "", nil, err
		}
	case *RenameColumnQuery:
		err := p.writeRenameColumnQuery(t)
		if err != nil {
			return "", nil, err
		}
	case *ChangeColumnQuery:
		err := p.writeChangeColumnQuery(t)
		if err != nil {
			return "", nil, err
		}
	case *ModifyColumnQuery:
		err := p.writeModifyColumnQuery(t)
		if err != nil {
			return "", nil, err
		}
	case *AddColumnQuery:
		err := p.writeAddColumnQuery(t)
		if err != nil {
			return "", nil, err
		}
	case *ShowQuery:
		err := p.writeShow(t)
		if err != nil {
			return "", nil, err
		}
	case *SetQuery:
		err := p.writeSet(t)
		if err != nil {
			return "", nil, err
		}
	case *TruncateQuery:
		err := p.writeTruncate(t)
		if err != nil {
			return "", nil, err
		}
	case *DropDatabaseQuery:
		err := p.writeDropDatabase(t)
		if err != nil {
			return "", nil, err
		}
	case *DropTableQuery:
		err := p.writeDropTable(t)
		if err != nil {
			return "", nil, err
		}
	case *AlterDropQuery:
		err := p.writeAlterDropQuery(t)
		if err != nil {
			return "", nil, err
		}
	case *AlterAutoIncrementQuery:
		err := p.writeAlterAutoIncrementQuery(t)
		if err != nil {
			return "", nil, err
		}
	case *AddConstraintQuery:
		err := p.writeAddContraint(t)
		if err != nil {
			return "", nil, err
		}
	case *AddFKQuery:
		err := p.writeAddFK(t)
		if err != nil {
			return "", nil, err
		}
	case *RenameTableQuery:
		if err := p.writeRenameTableQuery(t); err != nil {
			return "", nil, err
		}
	case *CreateIndexQuery:
		if err := p.writeCreateIndexQuery(t); err != nil {
			return "", nil, err
		}
	case *AddIndexQuery:
		if err := p.writeAddIndexQuery(t); err != nil {
			return "", nil, err
		}
	case *DropIndexQuery:
		if err := p.writeDropIndexQuery(t); err != nil {
			return "", nil, err
		}
	default:
		panic(fmt.Sprintf("not implemented %T", t))
	}

	return p.buf.String(), p.params, nil
}

func (p *writer) writeRenameColumnQuery(q *RenameColumnQuery) error {
	p.buf.WriteString("ALTER TABLE ")

	if err := p.writeTable(q.Database, q.Table); err != nil {
		return err
	}

	p.buf.WriteString(" RENAME COLUMN ")

	if err := p.writeIdentifier(q.OldName); err != nil {
		return err
	}

	p.buf.WriteString(" TO ")

	if err := p.writeIdentifier(q.NewName); err != nil {
		return err
	}

	p.currentQuery = q

	return nil
}

func (p *writer) writeChangeColumnQuery(q *ChangeColumnQuery) error {
	p.buf.WriteString("ALTER TABLE ")

	if err := p.writeTable(q.Database, q.Table); err != nil {
		return err
	}

	p.buf.WriteString(" CHANGE ")

	if err := p.writeIdentifier(q.Name); err != nil {
		return err
	}

	p.buf.WriteString(" ")

	p.currentQuery = q

	if err := p.writeCreateColumn(q.Column); err != nil {
		return err
	}

	if q.First {
		p.buf.WriteString(" FIRST")
	} else if q.After != "" {
		p.buf.WriteString(" AFTER ")
		if err := p.writeIdentifier(q.After); err != nil {
			return err
		}
	}

	return nil
}

func (p *writer) writeModifyColumnQuery(q *ModifyColumnQuery) error {
	p.buf.WriteString("ALTER TABLE ")

	if err := p.writeTable(q.Database, q.Table); err != nil {
		return err
	}

	p.buf.WriteString(" MODIFY ")

	p.currentQuery = q

	if err := p.writeCreateColumn(q.Column); err != nil {
		return err
	}

	if q.First {
		p.buf.WriteString(" FIRST")
	} else if q.After != "" {
		p.buf.WriteString(" AFTER ")
		if err := p.writeIdentifier(q.After); err != nil {
			return err
		}
	}

	return nil
}

func (p *writer) writeAddColumnQuery(q *AddColumnQuery) error {
	p.buf.WriteString("ALTER TABLE ")

	if err := p.writeTable(q.Database, q.Table); err != nil {
		return err
	}

	p.buf.WriteString(" ADD COLUMN ")

	p.currentQuery = q

	return p.writeCreateColumn(q.Column)
}

func (p *writer) writeAlterDropQuery(q *AlterDropQuery) error {
	p.buf.WriteString("ALTER TABLE ")

	if err := p.writeTable(q.Database, q.Table); err != nil {
		return err
	}

	p.buf.WriteString(" DROP ")

	switch q.Type {
	case "COLUMN":
		// SQLite doesn't support DROP COLUMN directly
		if p.driver == "sqlite3" {
			return fmt.Errorf("SQLite does not support DROP COLUMN - use table recreation instead")
		}
		p.buf.WriteString("COLUMN")
	case "INDEX":
		p.buf.WriteString("INDEX")
	case "PRIMARY KEY":
		// SQLite doesn't support DROP PRIMARY KEY
		if p.driver == "sqlite3" {
			return fmt.Errorf("SQLite does not support DROP PRIMARY KEY - use table recreation instead")
		}
		p.buf.WriteString("PRIMARY KEY")
		// Primary key doesn't need an identifier
		p.currentQuery = q
		return nil
	case "FOREIGN KEY", "CONSTRAINT":
		p.buf.WriteString(q.Type)
	default:
		return fmt.Errorf("invalid drop type: %s", q.Type)
	}

	if q.IfExists {
		p.buf.WriteString(" IF EXISTS")
	}

	p.buf.WriteString(" ")

	p.currentQuery = q

	return p.writeIdentifier(q.Item)
}

func (p *writer) writeAlterAutoIncrementQuery(q *AlterAutoIncrementQuery) error {
	p.currentQuery = q

	p.buf.WriteString("ALTER TABLE ")

	if err := p.writeTable(q.Database, q.Table); err != nil {
		return err
	}

	p.buf.WriteString(" AUTO_INCREMENT=")
	return p.writeValue(q.Value)
}

func (p *writer) writeDelete(s *DeleteQuery) error {
	p.currentQuery = s

	p.buf.WriteString("DELETE")

	if len(s.Alias) > 1 {
		p.buf.WriteRune(' ')
		for i, a := range s.Alias {
			if i > 0 {
				p.buf.WriteString(", ")
			}
			if err := p.writeIdentifier(a); err != nil {
				return err
			}
		}
	}

	p.buf.WriteString(" FROM ")

	err := p.writeFromTable(s.Table)
	if err != nil {
		return err
	}

	if s.WherePart != nil {
		if p.Format {
			p.buf.WriteRune('\n')
		}

		p.buf.WriteString(" WHERE ")

		err := p.writeExpr(s.WherePart.Expr)
		if err != nil {
			return err
		}
	}

	if s.LimitPart != nil {
		err := p.writeLimit(s.LimitPart)
		if err != nil {
			return err
		}
	}

	return nil
}

func (p *writer) writeUpdate(s *UpdateQuery) error {
	p.currentQuery = s

	p.buf.WriteString("UPDATE ")

	err := p.writeFromTable(s.Table)
	if err != nil {
		return err
	}

	p.buf.WriteString(" SET ")

	for i, col := range s.Columns {
		if i > 0 {
			p.buf.WriteString(", ")
		}

		if p.Format {
			p.buf.WriteString("\n ")
		}

		err := p.writeColumnValue(col)
		if err != nil {
			return err
		}
	}

	if s.WherePart != nil {
		if p.Format {
			p.buf.WriteRune('\n')
		}

		p.buf.WriteString(" WHERE ")

		err := p.writeExpr(s.WherePart.Expr)
		if err != nil {
			return err
		}
	}

	if len(s.OrderByPart) > 0 {
		if p.Format {
			p.buf.WriteRune('\n')
		} else {
			p.buf.WriteRune(' ')
		}

		if err := p.writeOrderBy(s.OrderByPart); err != nil {
			return err
		}
	}

	if s.LimitPart != nil {
		err := p.writeLimit(s.LimitPart)
		if err != nil {
			return err
		}
	}

	return nil
}

func (p *writer) writeInsert(s *InsertQuery) error {
	p.currentQuery = s

	p.buf.WriteString("INSERT ")

	if s.Ignore {
		switch p.driver {
		case "sqlite3":
			p.buf.WriteString("OR IGNORE ")
		default:
			p.buf.WriteString("IGNORE ")
		}
	}

	p.buf.WriteString("INTO ")

	err := p.writeTable(s.Table.Database, s.Table.Name)
	if err != nil {
		return err
	}

	if len(s.Columns) > 0 {
		p.buf.WriteString(" (")

		for i, col := range s.Columns {
			if i > 0 {
				p.buf.WriteString(", ")
			}

			err := p.writeColumnNameExpr(col)
			if err != nil {
				return err
			}
		}

		p.buf.WriteString(")")
	}

	if p.Format {
		p.buf.WriteRune('\n')
	} else {
		p.buf.WriteRune(' ')
	}

	if s.Select != nil {
		return p.writeSelect(s.Select)
	}

	p.buf.WriteString("VALUES ")

	// Handle batch values or single values
	if len(s.BatchValues) > 0 {
		// Batch insert: VALUES (...), (...), (...)
		for i, valueSet := range s.BatchValues {
			if i > 0 {
				p.buf.WriteString(", ")
			}

			if p.Format {
				p.buf.WriteString("\n       ")
			}

			p.buf.WriteString("(")
			for j, v := range valueSet {
				if j > 0 {
					p.buf.WriteString(", ")
				}
				err := p.writeExpr(v)
				if err != nil {
					return err
				}
			}
			p.buf.WriteString(")")
		}
	} else {
		// Single insert: VALUES (...)
		p.buf.WriteString("(")
		for i, v := range s.Values {
			if i > 0 {
				p.buf.WriteString(", ")
			}
			err := p.writeExpr(v)
			if err != nil {
				return err
			}
		}
		p.buf.WriteString(")")
	}

	if s.DuplicateKeyUpdate {
		switch p.driver {
		case "sqlite3":
			// SQLite uses UPSERT syntax
			p.buf.WriteString(" ON CONFLICT(")
			// Detect primary key columns from table columns
			if len(s.Columns) > 0 {
				// Use first column as conflict target (usually id)
				if err := p.writeColumnNameExpr(s.Columns[0]); err != nil {
					return err
				}
			} else {
				// Default to 'id' if no columns specified
				p.buf.WriteString("id")
			}
			p.buf.WriteString(") DO UPDATE SET ")
		default:
			p.buf.WriteString(" ON DUPLICATE KEY UPDATE ")
		}

		// Write update columns
		for i, col := range s.UpdateColumns {
			if i > 0 {
				p.buf.WriteString(", ")
			}

			if p.Format {
				p.buf.WriteString("\n ")
			}

			if err := p.writeColumnValue(col); err != nil {
				return err
			}
		}

		// Fallback: if no update columns specified, use all insert columns with VALUES()
		if len(s.UpdateColumns) == 0 && len(s.Columns) > 0 {
			for i, col := range s.Columns {
				if i > 0 {
					p.buf.WriteString(", ")
				}

				if p.Format {
					p.buf.WriteString("\n ")
				}

				if err := p.writeColumnNameExpr(col); err != nil {
					return err
				}

				p.buf.WriteString(" = ")

				switch p.driver {
				case "sqlite3":
					p.buf.WriteString("excluded.")
					if err := p.writeColumnNameExpr(col); err != nil {
						return err
					}
				default:
					p.buf.WriteString("VALUES(")
					if err := p.writeColumnNameExpr(col); err != nil {
						return err
					}
					p.buf.WriteString(")")
				}
			}
		}
	}

	return nil
}

func (p *writer) writeAddFK(s *AddFKQuery) error {
	p.buf.WriteString("ALTER TABLE ")

	if err := p.writeTable(s.Database, s.Table); err != nil {
		return err
	}

	p.buf.WriteString(" ADD CONSTRAINT ")

	if err := p.writeIdentifier(s.Name); err != nil {
		return err
	}

	p.buf.WriteString(" FOREIGN KEY(")

	if err := p.writeIdentifier(s.Column); err != nil {
		return err
	}

	p.buf.WriteString(") REFERENCES ")

	if err := p.writeTable(s.RefDatabase, s.RefTable); err != nil {
		return err
	}

	p.buf.WriteRune('(')

	if err := p.writeIdentifier(s.RefColumn); err != nil {
		return err
	}

	p.buf.WriteRune(')')

	if s.DeleteCascade {
		p.buf.WriteString(" ON DELETE CASCADE")
	}

	if s.DeleteSetNull {
		p.buf.WriteString(" ON DELETE SET NULL")
	}

	if s.UpdateCascade {
		p.buf.WriteString(" ON UPDATE CASCADE")
	}

	if s.UpdateSetNull {
		p.buf.WriteString(" ON UPDATE SET NULL")
	}

	return nil
}

func (p *writer) writeAddContraint(s *AddConstraintQuery) error {
	p.buf.WriteString("ALTER TABLE ")

	if err := p.writeTable(s.Database, s.Table); err != nil {
		return err
	}

	p.buf.WriteString(" ADD CONSTRAINT ")

	if err := p.writeIdentifier(s.Name); err != nil {
		return err
	}

	switch s.Type {
	case "UNIQUE":
		p.buf.WriteString(" UNIQUE ")
	case "PRIMARY":
		p.buf.WriteString(" PRIMARY ")
	default:
		return fmt.Errorf("invalid constraint type %s at %v", s.Type, s.Pos)
	}

	p.buf.WriteString("(")

	for i, col := range s.Columns {
		if i > 0 {
			p.buf.WriteString(", ")
		}

		err := p.writeColumnNameExpr(col)
		if err != nil {
			return err
		}
	}

	p.buf.WriteString(")")

	return nil
}

func (p *writer) writeCommonTableExpressions(exprs []*CommonTableExpressionExpr) error {
	p.buf.WriteString("WITH ")

	for i, expr := range exprs {
		if i > 0 {
			p.buf.WriteString(",")
		}

		if expr.Recursive {
			p.buf.WriteString("RECURSIVE ")
		}

		p.writeIdentifier(expr.Alias)

		p.isCommonTableExpr = true

		p.inMemoryTables = append(p.inMemoryTables, expr.Alias)

		p.buf.WriteString(" AS ")

		p.buf.WriteString("(")

		if err := p.writeSelect(expr.Expr); err != nil {
			return err
		}

		p.buf.WriteString(")")

		p.isCommonTableExpr = false
	}

	p.buf.WriteString(" ")
	return nil
}

func (p *writer) writeCreateIndexQuery(q *CreateIndexQuery) error {
	p.currentQuery = q
	p.buf.WriteString("CREATE ")

	if q.Unique {
		p.buf.WriteString("UNIQUE ")
	}

	p.buf.WriteString("INDEX ")

	if err := p.writeIdentifier(q.Name); err != nil {
		return err
	}

	p.buf.WriteString(" ON ")

	if err := p.writeTable(q.Database, q.Table); err != nil {
		return err
	}

	p.buf.WriteString(" (")

	for i, col := range q.Columns {
		if i > 0 {
			p.buf.WriteString(", ")
		}

		if err := p.writeIdentifier(col); err != nil {
			return err
		}
	}

	p.buf.WriteString(")")

	return nil
}

func (p *writer) writeAddIndexQuery(q *AddIndexQuery) error {
	p.currentQuery = q
	p.buf.WriteString("ALTER TABLE ")

	if err := p.writeTable(q.Database, q.Table); err != nil {
		return err
	}

	p.buf.WriteString(" ADD ")

	if q.Unique {
		p.buf.WriteString("UNIQUE ")
	}

	p.buf.WriteString("INDEX ")

	if q.Name != "" {
		if err := p.writeIdentifier(q.Name); err != nil {
			return err
		}
		p.buf.WriteString(" ")
	}

	p.buf.WriteString("(")

	for i, col := range q.Columns {
		if i > 0 {
			p.buf.WriteString(", ")
		}
		if err := p.writeIdentifier(col); err != nil {
			return err
		}
	}

	p.buf.WriteString(")")

	return nil
}

func (p *writer) writeDropIndexQuery(q *DropIndexQuery) error {
	p.currentQuery = q

	// SQLite uses different syntax for dropping indexes
	switch p.driver {
	case "sqlite3":
		p.buf.WriteString("DROP INDEX ")
		if err := p.writeIdentifier(q.Name); err != nil {
			return err
		}
	default:
		// MySQL syntax
		if q.Table != "" {
			p.buf.WriteString("DROP INDEX ")
			if err := p.writeIdentifier(q.Name); err != nil {
				return err
			}
			p.buf.WriteString(" ON ")
			if err := p.writeIdentifier(q.Table); err != nil {
				return err
			}
		} else {
			p.buf.WriteString("DROP INDEX ")
			if err := p.writeIdentifier(q.Name); err != nil {
				return err
			}
		}
	}

	return nil
}

func (p *writer) writeRenameTableQuery(s *RenameTableQuery) error {
	p.currentQuery = s
	p.buf.WriteString("RENAME TABLE ")

	if err := p.writeTable(s.Database, s.FromName); err != nil {
		return err
	}

	p.buf.WriteString(" TO ")

	if err := p.writeTable(s.Database, s.ToName); err != nil {
		return err
	}

	return nil
}

func (p *writer) writeTruncate(s *TruncateQuery) error {
	p.currentQuery = s

	switch p.driver {
	case "sqlite3":
		p.buf.WriteString("DELETE FROM ")

	default:
		p.buf.WriteString("TRUNCATE TABLE ")
	}

	if err := p.writeTable(s.Database, s.Table); err != nil {
		return err
	}

	return nil
}

func (p *writer) writeDropDatabase(s *DropDatabaseQuery) error {
	p.currentQuery = s
	p.buf.WriteString("DROP DATABASE ")

	if s.IfExists {
		p.buf.WriteString("IF EXISTS ")
	}

	if err := p.writeIdentifier(s.Database); err != nil {
		return err
	}

	return nil
}

func (p *writer) writeDropTable(s *DropTableQuery) error {
	p.currentQuery = s
	p.buf.WriteString("DROP TABLE ")

	if s.IfExists {
		p.buf.WriteString("IF EXISTS ")
	}

	if err := p.writeTable(s.Database, s.Table); err != nil {
		return err
	}

	return nil
}

func (p *writer) writeShow(s *ShowQuery) error {
	p.currentQuery = s

	switch strings.ToLower(s.Type) {
	case "databases":
		return p.writeShowDatabases(s)
	case "tables":
		return p.writeShowTables(s)
	case "columns":
		return p.writeShowColumns(s)
	case "index":
		return p.writeShowIndex(s)
	case "indexes":
		return p.writeShowIndexes(s)
	case "processlist":
		return p.writeShowProcesslist(s)
	case "full processlist":
		return p.writeShowFullProcesslist(s)
	default:
		return fmt.Errorf("invalid identifier %s at %v", s.Type, s.Pos)
	}
}

func (p *writer) writeShowDatabases(s *ShowQuery) error {
	switch p.driver {
	case "sqlite3":
		p.buf.WriteString("SELECT name AS Database FROM dbx_internal_schema")

	default:
		p.buf.WriteString("SHOW DATABASES")
	}
	return nil
}

func (p *writer) validateDatabase(name string) bool {
	if p.Database != "" {
		if name != "" && name != p.Database {
			return false
		}
	}
	return true
}

func (p *writer) writeDatabase(database string) error {
	return p.writeIdentifier(p.Prefix + database)
}

func (p *writer) writeShowTables(s *ShowQuery) error {
	if !p.validateDatabase(s.Database) {
		return fmt.Errorf("invalid database %s at %v", s.Database, s.Pos)
	}

	database := s.Database
	if database == "" {
		database = p.Database
	}

	switch p.driver {
	case "sqlite3":
		p.buf.WriteString(`SELECT name FROM sqlite_master WHERE type = "table"`)
		if database != "" {
			p.buf.WriteString(` AND name like "`)
			if err := p.writeUnescapedAlphanumeric(database); err != nil {
				return err
			}
			p.buf.WriteString(`%"`)
		}
	default:
		p.buf.WriteString("SHOW TABLES")
		if database != "" {
			p.buf.WriteString(" FROM ")
			if err := p.writeDatabase(database); err != nil {
				return err
			}
		}
	}
	return nil
}

func (p *writer) writeShowColumns(q *ShowQuery) error {
	switch p.driver {
	case "sqlite3":
		p.buf.WriteString("PRAGMA table_info(")
		if err := p.writeTable(q.Database, q.Table); err != nil {
			return err
		}
		p.buf.WriteString(")")
	default:
		p.buf.WriteString("SHOW COLUMNS FROM ")
		if err := p.writeTable(q.Database, q.Table); err != nil {
			return err
		}
	}
	return nil
}

func (p *writer) writeShowIndex(q *ShowQuery) error {
	switch p.driver {
	case "sqlite3":
		p.buf.WriteString("PRAGMA index_list(")
		if err := p.writeTable(q.Database, q.Table); err != nil {
			return err
		}
		p.buf.WriteString(")")
	default:
		p.buf.WriteString("SHOW INDEX FROM ")
		if err := p.writeTable(q.Database, q.Table); err != nil {
			return err
		}
	}
	return nil
}

func (p *writer) writeShowIndexes(q *ShowQuery) error {
	switch p.driver {
	case "sqlite3":
		p.buf.WriteString("PRAGMA index_list(")
		if err := p.writeTable(q.Database, q.Table); err != nil {
			return err
		}
		p.buf.WriteString(")")
	default:
		p.buf.WriteString("SHOW INDEXES FROM ")
		if err := p.writeTable(q.Database, q.Table); err != nil {
			return err
		}
	}
	return nil
}

func (p *writer) writeShowProcesslist(s *ShowQuery) error {
	switch p.driver {
	case "sqlite3":
		// SQLite doesn't support SHOW PROCESSLIST
		return fmt.Errorf("SHOW PROCESSLIST is not supported in SQLite at %v", s.Pos)
	default:
		p.buf.WriteString("SHOW PROCESSLIST")
	}
	return nil
}

func (p *writer) writeShowFullProcesslist(s *ShowQuery) error {
	switch p.driver {
	case "sqlite3":
		// SQLite doesn't support SHOW FULL PROCESSLIST
		return fmt.Errorf("SHOW FULL PROCESSLIST is not supported in SQLite at %v", s.Pos)
	default:
		p.buf.WriteString("SHOW FULL PROCESSLIST")
	}
	return nil
}

func (p *writer) writeSet(s *SetQuery) error {
	p.currentQuery = s

	switch p.driver {
	case "sqlite3":
		// SQLite doesn't support MySQL-specific variables like innodb_lock_wait_timeout
		// Return an error for unsupported SET statements
		return fmt.Errorf("SET %s is not supported in SQLite at %v", s.Variable, s.Pos)
	default:
		// MySQL
		p.buf.WriteString("SET ")
		p.buf.WriteString(s.Variable)
		p.buf.WriteString(" = ")

		err := p.writeExpr(s.Value)
		if err != nil {
			return err
		}
	}
	return nil
}

func (p *writer) writeCreateDatabase(s *CreateDatabaseQuery) error {
	p.currentQuery = s

	switch p.driver {
	case "sqlite3":
		p.buf.WriteString(`INSERT OR REPLACE INTO dbx_internal_schema (name) VALUES ("`)
		if err := p.writeUnescapedAlphanumeric(s.Name); err != nil {
			return err
		}
		p.buf.WriteString(`")`)
	default:
		p.buf.WriteString("CREATE DATABASE ")
		if s.IfNotExists {
			p.buf.WriteString("IF NOT EXISTS ")
		}
		if err := p.writeDatabase(s.Name); err != nil {
			return err
		}
	}
	return nil
}

func (p *writer) writeCreateTable(s *CreateTableQuery) error {
	p.currentQuery = s

	p.buf.WriteString("CREATE TABLE ")

	if s.IfNotExists {
		p.buf.WriteString("IF NOT EXISTS ")
	}

	database := s.Database
	if database == "" {
		database = p.Database
	}

	if err := p.writeTable(database, s.Name); err != nil {
		return err
	}

	p.buf.WriteString(" (")

	var key *CreateColumn

	for i, col := range s.Columns {
		if i > 0 {
			p.buf.WriteString(", ")
		}

		if p.Format {
			p.buf.WriteString("\n\t")
		}

		p.currentQuery = s
		err := p.writeCreateColumn(col)
		if err != nil {
			return err
		}

		if key == nil && col.Key {
			key = col
		}
	}

	if p.driver == "mysql" && key != nil {
		p.buf.WriteString(", ")
		if p.Format {
			p.buf.WriteString("\n\t")
		}

		p.buf.WriteString("PRIMARY KEY(")

		if err := p.writeIdentifier(key.Name); err != nil {
			return err
		}

		p.buf.WriteString(")")
	}

	for _, i := range s.Indexes {
		if p.Format {
			p.buf.WriteRune('\n')
		}
		if err := p.writeIndex(i); err != nil {
			return err
		}
	}

	for _, c := range s.Constraints {
		if p.Format {
			p.buf.WriteRune('\n')
		}

		switch t := c.(type) {
		case *Constraint:
			if err := p.writeConstraint(t); err != nil {
				return err
			}
		case *ForeginKey:
			if err := p.writeFKConstraint(s, t); err != nil {
				return err
			}
		default:
			panic(fmt.Sprintf("not implemented %T", c))
		}
	}

	if p.Format {
		p.buf.WriteRune('\n')
	}

	p.buf.WriteString(")")

	if p.driver == "mysql" {
		p.buf.WriteString(" ENGINE=InnoDb")
		p.buf.WriteString(" DEFAULT CHARACTER SET = utf8")
		p.buf.WriteString(" DEFAULT COLLATE = utf8_general_ci")
		return nil
	}

	return nil
}

func (p *writer) writeFKConstraint(s *CreateTableQuery, c *ForeginKey) error {

	p.buf.WriteString(", CONSTRAINT ")

	if err := p.writeIdentifier(c.Name); err != nil {
		return err
	}

	p.buf.WriteString(" FOREIGN KEY (")

	if err := p.writeIdentifier(c.Column); err != nil {
		return err
	}

	p.buf.WriteString(") REFERENCES ")

	if err := p.writeTable(p.Database, c.RefTable); err != nil {
		return err
	}

	p.buf.WriteString("(")

	if err := p.writeIdentifier(c.RefColumn); err != nil {
		return err
	}

	p.buf.WriteString(")")

	if c.DeleteCascade {
		p.buf.WriteString(" ON DELETE CASCADE")
	} else if c.DeleteSetNull {
		p.buf.WriteString(" ON DELETE SET NULL")
	}

	return nil
}

func (p *writer) writeIndex(c *Index) error {
	p.buf.WriteString(", INDEX ")

	p.buf.WriteString("(")
	for i, col := range c.Columns {
		if i > 0 {
			p.buf.WriteString(", ")
		}
		if err := p.writeIdentifier(col); err != nil {
			return err
		}
	}
	p.buf.WriteString(")")
	return nil
}

func (p *writer) writeConstraint(c *Constraint) error {
	p.buf.WriteString(", CONSTRAINT ")

	if err := p.writeIdentifier(c.Name); err != nil {
		return err
	}

	p.buf.WriteString(" ")

	if err := p.writeUnescapedAlphanumeric(strings.ToUpper(c.Type)); err != nil {
		return err
	}

	p.buf.WriteString(" (")
	for i, col := range c.Columns {
		if i > 0 {
			p.buf.WriteString(", ")
		}
		if err := p.writeIdentifier(col); err != nil {
			return err
		}
	}
	p.buf.WriteString(")")
	return nil
}

func (p *writer) writeCreateColumn(c *CreateColumn) error {
	switch p.driver {
	case "sqlite3":
		return p.writeCreateColumnSqlite3(c)
	default:
		return p.writeCreateColumnMySQL(c)
	}
}

func (p *writer) writeCreateColumnSqlite3(c *CreateColumn) error {
	if err := p.writeIdentifier(c.Name); err != nil {
		return err
	}

	switch c.Type {
	case Int, BigInt:
		p.buf.WriteString(" INTEGER")
	case Decimal:
		p.buf.WriteString(" REAL")
	case Char, Varchar:
		p.buf.WriteString(" VARCHAR")
	case Text, MediumText:
		p.buf.WriteString(" TEXT")
	case Bool:
		p.buf.WriteString(" BOOLEAN")
	case DatTime:
		p.buf.WriteString(" DATETIME")
	}

	if c.Size != "" {
		p.buf.WriteString("(")
		if err := p.writeUnescapedAlphanumeric(c.Size); err != nil {
			return err
		}

		if c.Decimals != "" {
			p.buf.WriteString(",")
			if err := p.writeUnescapedAlphanumeric(c.Decimals); err != nil {
				return err
			}
		}
		p.buf.WriteString(")")
	}

	if c.AutoIncrement {
		p.buf.WriteString(" PRIMARY KEY")
	}

	if !c.Nullable {
		p.buf.WriteString(" NOT")
	}
	p.buf.WriteString(" NULL")

	if c.Default != "" {
		p.buf.WriteString(" DEFAULT ")
		if err := p.writeQuotedAlphanumeric(c.Default); err != nil {
			return err
		}
	}

	switch c.Type {
	case Char, Varchar, Text, MediumText:
		p.buf.WriteString(" COLLATE NOCASE")
	}

	return nil
}

func (p *writer) writeCreateColumnMySQL(c *CreateColumn) error {
	if err := p.writeIdentifier(c.Name); err != nil {
		return err
	}

	switch c.Type {
	case Int:
		p.buf.WriteString(" int")
	case BigInt:
		p.buf.WriteString(" bigint")
	case Decimal:
		p.buf.WriteString(" decimal")
	case Char:
		p.buf.WriteString(" char")
	case Varchar:
		p.buf.WriteString(" varchar")
	case Text:
		p.buf.WriteString(" text")
	case MediumText:
		p.buf.WriteString(" mediumtext")
	case Bool:
		p.buf.WriteString(" bool")
	case Blob:
		p.buf.WriteString(" blob")
	case MediumBlob:
		p.buf.WriteString(" mediumblob")
	case DatTime:
		p.buf.WriteString(" datetime")
	default:
		return fmt.Errorf("invalid type %v", c.Type)
	}

	if c.Size != "" {
		p.buf.WriteString("(")
		if err := p.writeUnescapedAlphanumeric(c.Size); err != nil {
			return err
		}

		if c.Decimals != "" {
			p.buf.WriteString(",")
			if err := p.writeUnescapedAlphanumeric(c.Decimals); err != nil {
				return err
			}

		}
		p.buf.WriteString(")")
	}

	if c.Unsigned {
		p.buf.WriteString(" UNSIGNED")
	}

	if c.AutoIncrement {
		p.buf.WriteString(" AUTO_INCREMENT")
	}

	if !c.Nullable {
		p.buf.WriteString(" NOT")
	}
	p.buf.WriteString(" NULL")

	if c.Default != "" {
		p.buf.WriteString(" DEFAULT ")
		if isAlphanumeric(c.Default) {
			if err := p.writeQuotedAlphanumeric(c.Default); err != nil {
				return err
			}
		} else {
			p.buf.WriteString(c.Default)
		}
	}

	return nil
}

func (p *writer) writeSelect(s *SelectQuery) error {
	p.currentQuery = s

	if len(s.CommonTableExpressions) > 0 {
		p.writeCommonTableExpressions(s.CommonTableExpressions)
	}

	p.buf.WriteString("SELECT ")

	if s.Distinct {
		p.buf.WriteString("DISTINCT ")
	}

	for i, col := range s.Columns {
		if i > 0 {
			p.buf.WriteString(", ")
			if p.Format {
				p.buf.WriteString("\n       ")
			}
		}

		err := p.writeExpr(col)
		if err != nil {
			return err
		}
	}

	if s.From != nil {
		if p.Format {
			p.buf.WriteString(" \n")
		} else {
			p.buf.WriteRune(' ')
		}

		p.buf.WriteString("FROM ")

		for i, from := range s.From {
			if i > 0 {
				p.buf.WriteString(", ")
			}

			if err := p.writeFrom(from); err != nil {
				return err
			}
		}
	}

	if s.WherePart != nil {
		if p.Format {
			p.buf.WriteRune('\n')
		} else {
			p.buf.WriteRune(' ')
		}

		p.buf.WriteString("WHERE ")

		err := p.writeExpr(s.WherePart.Expr)
		if err != nil {
			return err
		}
	}

	if len(s.GroupByPart) > 0 {
		if p.Format {
			p.buf.WriteRune('\n')
		} else {
			p.buf.WriteRune(' ')
		}

		p.buf.WriteString("GROUP BY ")

		for i, group := range s.GroupByPart {
			if i > 0 {
				p.buf.WriteString(", ")
			}

			err := p.writeExpr(group)
			if err != nil {
				return err
			}
		}
	}

	if s.HavingPart != nil {
		if p.Format {
			p.buf.WriteRune('\n')
		} else {
			p.buf.WriteRune(' ')
		}

		p.buf.WriteString("HAVING ")

		err := p.writeExpr(s.HavingPart.Expr)
		if err != nil {
			return err
		}
	}

	if len(s.OrderByPart) > 0 {
		if p.Format {
			p.buf.WriteRune('\n')
		} else {
			p.buf.WriteRune(' ')
		}

		if err := p.writeOrderBy(s.OrderByPart); err != nil {
			return err
		}
	}

	if s.LimitPart != nil {
		err := p.writeLimit(s.LimitPart)
		if err != nil {
			return err
		}
	}

	for _, u := range s.UnionPart {
		if p.Format {
			p.buf.WriteRune('\n')
		} else {
			p.buf.WriteRune(' ')
		}
		p.buf.WriteString("UNION ")
		if u.All {
			p.buf.WriteString("ALL ")
		}
		err := p.writeSelect(u.Expr)
		if err != nil {
			return err
		}
	}

	if s.ForUpdate {
		switch p.driver {
		case "sqlite3":
			// sqlite does not support it and does not need it
			// because the whole database is locked
		default:
			p.buf.WriteString(" FOR UPDATE")
		}
	}

	if s.WithRollup {
		p.buf.WriteString(" WITH ROLLUP")
	}

	return nil
}

func (p *writer) writeLimit(s *Limit) error {
	if p.Format {
		p.buf.WriteRune('\n')
	} else {
		p.buf.WriteRune(' ')
	}

	p.buf.WriteString("LIMIT ")

	if s.Offset != nil {
		p.writeExpr(s.Offset)
		p.buf.WriteString(", ")
	}

	p.writeExpr(s.RowCount)
	return nil
}

func (p *writer) writeFrom(s SqlFrom) error {
	switch t := s.(type) {
	case *Table:
		return p.writeFromTable(t)
	case *ParenExpr:
		return p.writeParenExpr(t)
	case *FromExpr:
		if err := p.writeParenExpr(t.From); err != nil {
			return err
		}
		p.buf.WriteString(" AS ")
		if err := p.writeIdentifier(t.Alias); err != nil {
			return err
		}
		return p.writeJoins(t.Joins)
	default:
		return fmt.Errorf("invalid from %T", t)
	}
}

func validateIdent(s string) error {
	for i, c := range s {
		if !isIdent(byte(c), i) {
			return fmt.Errorf("invalid identifier %s", s)
		}
	}
	return nil
}

func (p *writer) writeTable(database, table string) error {
	// don't prepend the database for in memory tables
	if slices.Contains(p.inMemoryTables, table) {
		return p.writeIdentifier(table)
	}

	if !p.validateDatabase(database) {
		return fmt.Errorf("invalid database %s", database)
	}

	if database == "" {
		database = p.Database
	}

	if p.Namespace != "" && !strings.ContainsRune(table, '_') {
		table = p.Namespace + "_" + table
	}

	if database != "" {
		if p.driver == "sqlite3" {
			// if it is sqlite3 use table prefix to simulate databases.
			// Write as one identifier to avoid writing: `dbfoo`_`table`
			return p.writeIdentifier(database + "_" + table)
		}

		if err := p.writeDatabase(database); err != nil {
			return err
		}
		p.buf.WriteString(".")
	}

	if err := p.writeIdentifier(table); err != nil {
		return err
	}
	return nil
}

func (p *writer) writeFromTable(t *Table) error {
	if err := p.writeTable(t.Database, t.Name); err != nil {
		return err
	}

	if t.Alias != "" {
		p.buf.WriteString(" AS ")
		if err := p.writeIdentifier(t.Alias); err != nil {
			return err
		}
	}

	return p.writeJoins(t.Joins)
}

func (p *writer) writeIdentifier(s string) error {
	// validate that is an identifier
	for i, c := range s {
		if !isIdent(byte(c), i) {
			return fmt.Errorf("invalid identifier %s", s)
		}
	}

	if p.EscapeIdents {
		p.buf.WriteRune('`')
	}

	p.buf.WriteString(s)

	if p.EscapeIdents {
		p.buf.WriteRune('`')
	}

	return nil
}

func (p *writer) writeUnescapedAlphanumeric(s string) error {
	// validate that is an identifier
	for _, c := range s {
		if !isIdent(byte(c), 1) {
			return fmt.Errorf("invalid identifier %s", s)
		}
	}

	p.buf.WriteString(s)
	return nil
}

func (p *writer) writeQuotedAlphanumeric(s string) error {
	for i, l := 0, len(s)-1; i <= l; i++ {
		c := s[i]

		if i == 0 || i == l {
			switch c {
			case '\'', '"':
				continue
			}
		}

		if !isIdent(byte(c), 1) {
			return fmt.Errorf("invalid identifier %s", s)
		}
	}

	p.buf.WriteString(s)
	return nil
}

func (p *writer) writeJoins(joins []*Join) error {
	for _, j := range joins {
		if err := p.writeJoin(j); err != nil {
			return err
		}
	}
	return nil
}

func (p *writer) writeJoin(join *Join) error {
	if p.Format {
		p.buf.WriteRune('\n')
	} else {
		p.buf.WriteRune(' ')
	}

	switch join.Type {
	case LEFT:
		p.buf.WriteString("LEFT JOIN ")
	case RIGHT:
		p.buf.WriteString("RIGHT JOIN ")
	case INNER:
		p.buf.WriteString("INNER JOIN ")
	case OUTER:
		p.buf.WriteString("OUTER JOIN ")
	case CROSS:
		p.buf.WriteString("CROSS JOIN ")
	case JOIN:
		if p.Format {
			p.buf.WriteRune(' ')
		}
		p.buf.WriteString("JOIN ")
	default:
		return fmt.Errorf("invalid join type: %v", join.Type)
	}

	if err := p.writeFrom(join.TableExpr); err != nil {
		return err
	}

	if join.Alias != "" {
		p.buf.WriteString(" AS ")
		if err := p.writeIdentifier(join.Alias); err != nil {
			return err
		}
	}

	if join.On != nil {
		p.buf.WriteString(" ON ")
		if err := p.writeExpr(join.On); err != nil {
			return err
		}
	}

	return nil
}

func (p *writer) writeExpr(s Expr) error {
	// don't format subqueries
	if p.Format {
		p.Format = false
		defer func() { p.Format = true }()
	}

	switch t := s.(type) {
	case *ParameterExpr:
		return p.writeParameterExpr(t)
	case *AllColumnsExpr:
		return p.writeAllColumnsExpr(t)
	case *ConstantExpr:
		return p.writeConstantExpr(t)
	case *ParenExpr:
		return p.writeParenExpr(t)
	case *UnaryExpr:
		return p.writeUnaryExpr(t)
	case *BinaryExpr:
		return p.writeBinaryExpr(t)
	case *SelectExpr:
		return p.writeSelectColumnExpr(t)
	case *ColumnNameExpr:
		return p.writeColumnNameExpr(t)
	case *SelectQuery:
		return p.writeSelect(t)
	case *CallExpr:
		return p.writeFuncCallExpr(t)
	case *BetweenExpr:
		return p.writeBetweenExpr(t)
	case *InExpr:
		return p.writeInExpr(t)
	case *CountExpr:
		return p.writeCountExpr(t)
	case *CaseExpr:
		return p.writeCaseExpr(t)
	case *GroupConcatExpr:
		return p.writeGroupConcat(t)
	case *DateIntervalExpr:
		return p.writeDateIntervalExpr(t)
	case *WindowFuncExpr:
		return p.writeWindowFuncExpr(t)
	case *ValuesExpr:
		return p.writeValuesExpr(t)
	default:
		return fmt.Errorf("invalid expr %T", t)
	}
}

// replace the parameter with the actual value in the query
// because mysql doesn't allow parametrized IN's
func (p *writer) replaceInParameter(t *InExpr) (bool, error) {
	if len(t.Values) != 1 {
		return false, nil
	}

	param, ok := t.Values[0].(*ParameterExpr)
	if !ok {
		return false, nil
	}

	p.buf.WriteRune('(')

	switch x := param.Value.(type) {
	case []interface{}:
		for i, v := range x {
			if i > 0 {
				p.buf.WriteString(", ")
			}
			if err := p.writeInConstant(v); err != nil {
				return true, err
			}
		}
	case interface{}:
		if err := p.writeInConstant(x); err != nil {
			return true, err
		}

	default:
		panic("Invalid IN parameter")
	}

	p.buf.WriteRune(')')

	return true, nil
}

func (p *writer) writeInConstant(v interface{}) error {
	switch t := v.(type) {
	case int:
		p.buf.WriteString(strconv.FormatInt(int64(t), 10))
		return nil
	case int32:
		p.buf.WriteString(strconv.FormatInt(int64(t), 10))
		return nil
	case int64:
		p.buf.WriteString(strconv.FormatInt(t, 10))
		return nil
	case float64:
		i := int64(t)
		if t != float64(i) {
			return fmt.Errorf("invalid IN value %v", v)
		}
		p.buf.WriteString(strconv.FormatInt(i, 10))
		return nil
	case string:
		// if it is an int print it without quotes.
		// TODO: review if this is really what we want.
		if _, err := strconv.Atoi(t); err == nil {
			p.buf.WriteString(t)
			return nil
		}

		// only print safe strings
		if isValidIN(t) {
			p.buf.WriteRune('\'')
			p.buf.WriteString(t)
			p.buf.WriteRune('\'')
			return nil
		}

		return fmt.Errorf("invalid IN value %v", v)
	case time.Time:
		d := t.Format(`'2006-01-02 15:04:05'`)
		p.buf.WriteString(d)
		return nil

	default:
		return fmt.Errorf("invalid IN value: %v", v)
	}
}

func isValidIN(str string) bool {
	for i := range str {
		if !isValidINChar(str[i]) {
			return false
		}
	}

	return true
}

func isValidINChar(c byte) bool {
	if 'A' <= c && c <= 'Z' ||
		'a' <= c && c <= 'z' ||
		'0' <= c && c <= '9' {
		return true
	}

	switch c {
	case '.', '_', '-', '/', '*':
		return true
	}

	return false
}

func (p *writer) writeBetweenExpr(t *BetweenExpr) error {
	if err := p.writeExpr(t.LExpr); err != nil {
		return err
	}

	p.buf.WriteString(" AND ")

	if err := p.writeExpr(t.RExpr); err != nil {
		return err
	}

	return nil
}

func (p *writer) writeInExpr(t *InExpr) error {
	if ok, err := p.replaceInParameter(t); ok {
		return err
	}
	p.buf.WriteRune('(')
	for i, a := range t.Values {
		if i > 0 {
			p.buf.WriteString(", ")
		}
		if err := p.writeExpr(a); err != nil {
			return err
		}
	}
	p.buf.WriteRune(')')
	return nil
}

func (p *writer) isWhiteListedFunc(name string) bool {
	list := p.WhitelistFuncs
	if list == nil {
		list = ValidFuncs
		if list == nil {
			return true
		}
	}

	for _, v := range list {
		if strings.EqualFold(v, name) {
			return true
		}
	}

	return false
}

func (p *writer) writeDateIntervalExpr(t *DateIntervalExpr) error {
	if p.driver == "sqlite3" {
		return p.writeDateIntervalSqlite(t)
	}

	p.buf.WriteString("INTERVAL ")

	if t.ValueExpr != nil {
		// Parameterized interval: INTERVAL ? DAY
		if err := p.writeExpr(t.ValueExpr); err != nil {
			return err
		}
	} else {
		// Static interval: INTERVAL 1 DAY
		p.buf.WriteString(strconv.Itoa(t.Value))
	}

	p.buf.WriteString(" ")
	p.buf.WriteString(t.Type)
	return nil
}

func (p *writer) writeDateIntervalSqlite(t *DateIntervalExpr) error {
	// SQLite doesn't support INTERVAL syntax, so we convert it to a string modifier
	// INTERVAL 1 DAY -> '+1 day'
	// INTERVAL ? HOUR -> '+' || ? || ' hour'

	if t.ValueExpr != nil {
		// Parameterized interval: INTERVAL ? DAY -> '+' || ? || ' day'
		p.buf.WriteString("'+' || ")
		if err := p.writeExpr(t.ValueExpr); err != nil {
			return err
		}
		p.buf.WriteString(" || ' ")
		p.buf.WriteString(strings.ToLower(t.Type))
		p.buf.WriteString("'")
	} else {
		// Static interval: INTERVAL 1 DAY -> '+1 day'
		p.buf.WriteString(fmt.Sprintf("'+%d %s'", t.Value, strings.ToLower(t.Type)))
	}

	return nil
}

func (p *writer) writeCountExpr(t *CountExpr) error {
	p.buf.WriteString("COUNT(")

	if t.Distinct {
		p.buf.WriteString("DISTINCT ")
	}

	for i, exp := range t.Expressions {
		if i > 0 {
			p.buf.WriteRune(',')
		}
		if err := p.writeExpr(exp); err != nil {
			return err
		}
	}

	p.buf.WriteRune(')')
	return nil
}

func (p *writer) writeWindowFuncExpr(t *WindowFuncExpr) error {
	if err := p.writeExpr(t.Expr); err != nil {
		return err
	}

	p.buf.WriteString(" OVER (")

	if len(t.Over) > 0 {
		p.buf.WriteString("PARTITION BY ")

		for i, ident := range t.Over {
			if i > 0 {
				p.buf.WriteString(", ")
			}
			if err := p.writeColumnNameExpr(ident); err != nil {
				return err
			}
		}
	}

	if len(t.OrderExprs) > 0 {
		p.buf.WriteRune(' ')
		if err := p.writeOrderBy(t.OrderExprs); err != nil {
			return err
		}
	}

	p.buf.WriteRune(')')

	if t.Alias != "" {
		p.buf.WriteString(" AS ")
		if err := p.writeIdentifier(t.Alias); err != nil {
			return err
		}
	}

	return nil
}

func (p *writer) writeCaseExpr(t *CaseExpr) error {
	p.buf.WriteString("CASE")
	p.buf.WriteByte('\n')

	for _, exp := range t.WhenExprs {
		p.buf.WriteString("WHEN ")
		if err := p.writeExpr(exp.Expr); err != nil {
			return err
		}
		p.buf.WriteString(" THEN ")
		if err := p.writeExpr(exp.Then); err != nil {
			return err
		}
		p.buf.WriteByte(' ')
	}

	if t.Else != nil {
		p.buf.WriteString("ELSE ")
		if err := p.writeExpr(t.Else); err != nil {
			return err
		}
		p.buf.WriteByte(' ')
	}

	p.buf.WriteString("END")
	return nil
}

func (p *writer) writeGroupConcat(t *GroupConcatExpr) error {
	if p.driver == "sqlite3" {
		return p.writeGroupConcatSqlite(t)
	}

	p.buf.WriteString("GROUP_CONCAT(")

	if t.Distinct {
		p.buf.WriteString("DISTINCT ")
	}

	for i, exp := range t.Expressions {
		if i > 0 {
			p.buf.WriteRune(',')
		}
		if err := p.writeExpr(exp); err != nil {
			return err
		}
	}

	if len(t.OrderByPart) > 0 {
		p.buf.WriteRune(' ')
		if err := p.writeOrderBy(t.OrderByPart); err != nil {
			return err
		}
	}

	if t.Separator != nil {
		p.buf.WriteString(` SEPARATOR `)

		switch k := t.Separator.(type) {
		case *ConstantExpr:
			switch k.Kind {
			case HEX:
				p.buf.WriteString(k.Value)
			case STRING:
				p.writeQuoted(k.Value)
			default:
				return fmt.Errorf("invalid constant type: %v %v at %v", k.Kind, k.Value, t.Position())
			}
		default:
			return fmt.Errorf("invalid expr %T", t)
		}
	}

	p.buf.WriteRune(')')
	return nil
}

func (p *writer) writeGroupConcatSqlite(t *GroupConcatExpr) error {
	p.buf.WriteString("GROUP_CONCAT(")

	if t.Distinct && len(t.Expressions) == 1 && t.Separator == nil {
		// sqlite no soporta distinct con varias columnas o expresiones
		// Genera error: " DISTINCT aggregates must have exactly one argument"
		// De momento ignorar porque es solo para tests y no afecta generalmente
		p.buf.WriteString("DISTINCT ")
	}

	for i, exp := range t.Expressions {
		if i > 0 {
			p.buf.WriteString(" || ")
		}

		if k, ok := exp.(*ConstantExpr); ok {
			if k.Kind == HEX {
				p.buf.WriteString("CHAR(")
				p.buf.WriteString(k.Value)
				p.buf.WriteString(")")
				continue
			}
		}

		if err := p.writeExpr(exp); err != nil {
			return err
		}
	}

	if len(t.OrderByPart) > 0 {
		p.buf.WriteRune(' ')
		if err := p.writeOrderBy(t.OrderByPart); err != nil {
			return err
		}
	}

	separator := t.Separator
	if separator != nil {
		p.buf.WriteString(`, `)

		switch k := t.Separator.(type) {
		case *ConstantExpr:
			switch k.Kind {
			case HEX:
				p.buf.WriteString("CHAR(")
				p.buf.WriteString(k.Value)
				p.buf.WriteString(")")
			case STRING:
				p.writeQuoted(k.Value)
			default:
				return fmt.Errorf("invalid constant type: %v %v at %v", k.Kind, k.Value, t.Position())
			}
		default:
			return fmt.Errorf("invalid expr %T", t)
		}
	}

	p.buf.WriteRune(')')
	return nil
}

func (p *writer) writeQuoted(v string) {
	var quotes rune
	if v == "\"" {
		quotes = '\''
	} else {
		quotes = '"'
	}

	p.buf.WriteRune(quotes)
	p.buf.WriteString(sanitize(v))
	p.buf.WriteRune(quotes)
}

func (p *writer) writeFuncCallExpr(t *CallExpr) error {
	name := strings.ToUpper(t.Name)

	if !p.isWhiteListedFunc(name) {
		return fmt.Errorf("the function %s is not allowed", name)
	}

	switch name {
	case "NOW":
		n := p.Clock.Now()
		// use UTC because it matches the exact value stored. Otherways the driver will convert it
		t := time.Date(n.Year(), n.Month(), n.Day(), n.Hour(), n.Minute(), n.Second(), n.Nanosecond(), time.UTC)
		p.buf.WriteRune('"')
		p.buf.WriteString(sanitize(t.Format("2006-01-02T15:04:05")))
		p.buf.WriteRune('"')
		return nil

	case "START_OF_DAY":
		n := p.Clock.Now()
		// use UTC because it matches the exact value stored. Otherways the driver will convert it
		t := time.Date(n.Year(), n.Month(), n.Day(), 0, 0, 0, 0, time.UTC)
		p.buf.WriteRune('"')
		p.buf.WriteString(sanitize(t.Format("2006-01-02T15:04:05")))
		p.buf.WriteRune('"')
		return nil

	case "END_OF_DAY":
		n := p.Clock.Now()
		// use UTC because it matches the exact value stored. Otherways the driver will convert it
		t := time.Date(n.Year(), n.Month(), n.Day(), 0, 0, 0, 0, time.UTC)
		t = t.AddDate(0, 0, 1).Add(-1 * time.Second)
		p.buf.WriteRune('"')
		p.buf.WriteString(sanitize(t.Format("2006-01-02T15:04:05")))
		p.buf.WriteRune('"')
		return nil

	case "DATE_FORMAT":
		if p.driver == "sqlite3" {
			return p.writeDateFormatSqlite(t)
		}

	case "DATE_SUB":
		if p.driver == "sqlite3" {
			return p.writeDateSubSqlite(t)
		}

	case "DATE_ADD":
		if p.driver == "sqlite3" {
			return p.writeDateAddSqlite(t)
		}

	case "UTC_TIMESTAMP":
		if p.driver == "sqlite3" {
			return p.writeUTCTimestampSqlite(t)
		}

	case "TIMESTAMPDIFF":
		return p.writeTimestampDiff(t)

	case "RAND":
		if p.driver == "sqlite3" {
			name = "RANDOM"
		}

	case "IF":
		if p.driver == "sqlite3" {
			name = "IIF"
		}
	}

	p.buf.WriteString(name)

	p.buf.WriteRune('(')

	for i, a := range t.Args {
		if i > 0 {
			p.buf.WriteString(", ")
		}

		if err := p.writeExpr(a); err != nil {
			return err
		}
	}

	p.buf.WriteRune(')')

	return nil
}

func (p *writer) writeValuesExpr(t *ValuesExpr) error {
	switch p.driver {
	case "sqlite3":
		p.buf.WriteString("excluded.")
		return p.writeColumnNameExpr(t.Column)
	default:
		p.buf.WriteString("VALUES(")
		if err := p.writeColumnNameExpr(t.Column); err != nil {
			return err
		}
		p.buf.WriteString(")")
		return nil
	}
}

func (p *writer) writeTimestampDiff(t *CallExpr) error {
	if len(t.Args) != 3 {
		return fmt.Errorf("expected 3 args")
	}

	p.buf.WriteString("TIMESTAMPDIFF(")

	if err := p.writeColumnNameUnescaped(t.Args[0]); err != nil {
		return err
	}

	p.buf.WriteString(", ")

	if err := p.writeExpr(t.Args[1]); err != nil {
		return err
	}

	p.buf.WriteString(", ")

	if err := p.writeExpr(t.Args[2]); err != nil {
		return err
	}

	p.buf.WriteRune((')'))

	return nil
}

func (p *writer) writeColumnNameUnescaped(expr Expr) error {
	t, ok := expr.(*ColumnNameExpr)
	if !ok {
		return fmt.Errorf("expected ColumnNameExpr, got %T", expr)
	}

	if err := p.writeUnescapedAlphanumeric(t.Name); err != nil {
		return err
	}

	return nil
}

func (p *writer) writeDateFormatSqlite(t *CallExpr) error {
	if len(t.Args) != 2 {
		return fmt.Errorf("expected 2 args")
	}

	p.buf.WriteString("strftime")

	p.buf.WriteRune('(')

	p.writeExpr(t.Args[1])

	p.buf.WriteString(", ")

	p.writeExpr(t.Args[0])

	p.buf.WriteRune(')')

	return nil
}

func (p *writer) writeUTCTimestampSqlite(t *CallExpr) error {
	if len(t.Args) > 0 {
		return fmt.Errorf("expected 0 args")
	}

	p.buf.WriteString("datetime('now')")
	return nil
}

func (p *writer) writeDateSubSqlite(t *CallExpr) error {
	if len(t.Args) != 2 {
		return fmt.Errorf("expected 2 args")
	}

	p.buf.WriteString("datetime(")

	// Write the first argument (date expression)
	if err := p.writeExpr(t.Args[0]); err != nil {
		return err
	}

	p.buf.WriteString(", ")

	// Handle the second argument (interval expression)
	// Convert MySQL INTERVAL syntax to SQLite datetime modifier format
	if intervalExpr, ok := t.Args[1].(*DateIntervalExpr); ok {
		if intervalExpr.ValueExpr != nil {
			// Parameterized interval: INTERVAL ? DAY -> '-' || ? || ' day'
			p.buf.WriteString("'-' || ")
			if err := p.writeExpr(intervalExpr.ValueExpr); err != nil {
				return err
			}
			p.buf.WriteString(" || ' ")
			p.buf.WriteString(strings.ToLower(intervalExpr.Type))
			p.buf.WriteString("'")
		} else {
			// Static interval: INTERVAL 1 DAY -> '-1 day'
			p.buf.WriteString(fmt.Sprintf("'-%d %s'", intervalExpr.Value, strings.ToLower(intervalExpr.Type)))
		}
	} else {
		// If not a DateIntervalExpr, write as is but with negative sign
		p.buf.WriteString("'-' || ")
		if err := p.writeExpr(t.Args[1]); err != nil {
			return err
		}
	}

	p.buf.WriteRune(')')
	return nil
}

func (p *writer) writeDateAddSqlite(t *CallExpr) error {
	// DATE_ADD(date_expr, INTERVAL n TYPE) -> datetime(date_expr, '+n type')
	if len(t.Args) != 2 {
		return fmt.Errorf("expected 2 args")
	}

	p.buf.WriteString("datetime(")

	// Write the first argument (date expression)
	if err := p.writeExpr(t.Args[0]); err != nil {
		return err
	}

	p.buf.WriteString(", ")

	// Handle the second argument (interval expression)
	// Convert MySQL INTERVAL syntax to SQLite datetime modifier format
	if intervalExpr, ok := t.Args[1].(*DateIntervalExpr); ok {
		if intervalExpr.ValueExpr != nil {
			// Parameterized interval: INTERVAL ? DAY -> '+' || ? || ' day'
			p.buf.WriteString("'+' || ")
			if err := p.writeExpr(intervalExpr.ValueExpr); err != nil {
				return err
			}
			p.buf.WriteString(" || ' ")
			p.buf.WriteString(strings.ToLower(intervalExpr.Type))
			p.buf.WriteString("'")
		} else {
			// Static interval: INTERVAL 1 DAY -> '+1 day'
			p.buf.WriteString(fmt.Sprintf("'+%d %s'", intervalExpr.Value, strings.ToLower(intervalExpr.Type)))
		}
	} else {
		// If not a DateIntervalExpr, write as is with positive sign
		p.buf.WriteString("'+' || ")
		if err := p.writeExpr(t.Args[1]); err != nil {
			return err
		}
	}

	p.buf.WriteRune(')')
	return nil
}

func (p *writer) writeOrderBy(t []*OrderColumn) error {
	p.buf.WriteString("ORDER BY ")

	for i, c := range t {
		if i > 0 {
			p.buf.WriteString(", ")
		}

		err := p.writeOrderColumn(c)
		if err != nil {
			return err
		}
	}

	return nil
}

func (p *writer) writeOrderColumn(t *OrderColumn) error {
	err := p.writeExpr(t.Expr)
	if err != nil {
		return err
	}

	switch t.Type {
	case NOTSET:
	case ASC:
		p.buf.WriteString(" ASC")
	case DESC:
		p.buf.WriteString(" DESC")
	default:
		return fmt.Errorf("invalid order type %s at %v", t.Type, t.Expr.Position())
	}

	return nil
}

func (p *writer) writeSelectColumnExpr(t *SelectExpr) error {
	err := p.writeExpr(t.Expr)
	if err != nil {
		return err
	}

	if t.Alias != "" {
		p.buf.WriteString(" AS ")
		if err := p.writeIdentifier(t.Alias); err != nil {
			return err
		}
	}

	return nil
}

func (p *writer) writeColumnValue(t ColumnValue) error {
	if t.Table != "" {
		if err := p.writeIdentifier(t.Table); err != nil {
			return err
		}
		p.buf.WriteRune('.')
	}

	if err := p.writeIdentifier(t.Name); err != nil {
		return err
	}

	p.buf.WriteString(" = ")

	return p.writeExpr(t.Expr)
}

func (p *writer) writeColumnNameExpr(t *ColumnNameExpr) error {
	if t.Table != "" {
		if err := p.writeIdentifier(t.Table); err != nil {
			return err
		}
		p.buf.WriteRune('.')
	}

	if err := p.writeIdentifier(t.Name); err != nil {
		return err
	}

	if t.Alias != "" {
		p.buf.WriteString(" AS ")
		if err := p.writeIdentifier(t.Alias); err != nil {
			return err
		}
	}
	return nil
}

func (p *writer) writeParenExpr(t *ParenExpr) error {
	p.buf.WriteRune('(')

	err := p.writeExpr(t.X)
	if err != nil {
		return err
	}

	p.buf.WriteRune(')')
	return nil
}

func (p *writer) writeUnaryExpr(t *UnaryExpr) error {
	switch t.Operator {
	case ADD:
		p.buf.WriteRune('+')
	case SUB:
		p.buf.WriteRune('-')
	case NT:
		p.buf.WriteRune('!')
	case NOT:
		p.buf.WriteString("NOT ")
	case EXISTS:
		p.buf.WriteString("EXISTS ")
	case NOTEXISTS:
		p.buf.WriteString("NOT EXISTS ")
	default:
		return fmt.Errorf("invalid unary operator %v", t.Operator)
	}

	err := p.writeExpr(t.Operand)
	if err != nil {
		return err
	}

	return nil
}

// IN is special: it is an error to do "IN ()". If it is empty then replace
// it with an imposible condition to prevent the database crashing:
func (p *writer) handleEmptyIN(t *BinaryExpr) (bool, error) {
	inExp, ok := t.Right.(*InExpr)
	if !ok {
		return false, fmt.Errorf("invalid IN expression")
	}

	if len(inExp.Values) != 1 {
		return false, nil
	}

	param, ok := inExp.Values[0].(*ParameterExpr)
	if !ok {
		return false, nil
	}

	var isEmpty bool
	switch t := param.Value.(type) {
	case nil:
		isEmpty = true

	case []interface{}:
		if len(t) == 0 {
			isEmpty = true
		}
	}

	if isEmpty {
		p.buf.WriteString("1=0")
		return true, nil
	}

	return false, nil
}

// NOT IN is special: it is an error to do "NOT IN ()". If it is empty then
// just an always true condition to prevent the database crashing:
func (p *writer) handleEmptyNOTIN(t *BinaryExpr) (bool, error) {
	inExp, ok := t.Right.(*InExpr)
	if !ok {
		return false, fmt.Errorf("invalid IN expression")
	}

	if len(inExp.Values) != 1 {
		return false, nil
	}

	param, ok := inExp.Values[0].(*ParameterExpr)
	if !ok {
		return false, nil
	}

	var isEmpty bool
	switch t := param.Value.(type) {
	case nil:
		isEmpty = true

	case []interface{}:
		if len(t) == 0 {
			isEmpty = true
		}
	}

	if isEmpty {
		p.buf.WriteString("1=1")
		return true, nil
	}

	return false, nil
}

func (p *writer) handleNullEquality(t *BinaryExpr, equals bool) (bool, error) {
	var isNull bool

	switch t := t.Right.(type) {
	case *ParameterExpr:
		if t.Value != nil {
			return false, nil
		}
		isNull = t.Value == nil

	case *ConstantExpr:
		if t.Kind == NULL {
			isNull = true
		}
	}

	if isNull {
		err := p.writeExpr(t.Left)
		if err != nil {
			return false, err
		}
		if equals {
			p.buf.WriteString(" IS NULL")
		} else {
			p.buf.WriteString(" IS NOT NULL")
		}
		return true, nil
	}

	return false, nil
}

func (p *writer) writeBinaryExpr(t *BinaryExpr) error {
	switch t.Operator {
	case IN:
		ok, err := p.handleEmptyIN(t)
		if err != nil {
			return err
		}
		if ok {
			return nil
		}
	case NOTIN:
		ok, err := p.handleEmptyNOTIN(t)
		if err != nil {
			return err
		}
		if ok {
			return nil
		}
	case EQL:
		ok, err := p.handleNullEquality(t, true)
		if err != nil {
			return err
		}
		if ok {
			return nil
		}
	case NEQ:
		ok, err := p.handleNullEquality(t, false)
		if err != nil {
			return err
		}
		if ok {
			return nil
		}
	}

	err := p.writeExpr(t.Left)
	if err != nil {
		return err
	}

	p.buf.WriteRune(' ')

	switch t.Operator {
	case ADD:
		p.buf.WriteRune('+')
	case SUB:
		p.buf.WriteRune('-')
	case DIV:
		p.buf.WriteRune('/')
	case MUL:
		p.buf.WriteRune('*')
	case MOD:
		p.buf.WriteRune('%')
	case LSF:
		p.buf.WriteString(">>")
	case ANB:
		p.buf.WriteRune('&')
	case LSS:
		p.buf.WriteRune('<')
	case LEQ:
		p.buf.WriteString("<=")
	case GTR:
		p.buf.WriteRune('>')
	case GEQ:
		p.buf.WriteString(">=")
	case EQL:
		p.buf.WriteRune('=')
	case LIKE:
		p.buf.WriteString("LIKE")
	case NOTLIKE:
		p.buf.WriteString("NOT LIKE")
	case NOTEXISTS:
		p.buf.WriteString("NOT EXISTS")
	case NEQ:
		p.buf.WriteString("!=")
	case AND:
		if p.Format {
			p.buf.WriteString("\n ")
		}
		if p.Format {
			p.buf.WriteString(" ")
		}
		p.buf.WriteString("AND")
	case OR:
		if p.Format {
			p.buf.WriteString("\n ")
		}

		if p.Format {
			p.buf.WriteString("  ")
		}
		p.buf.WriteString("OR")
	case BETWEEN:
		p.buf.WriteString("BETWEEN")
	case IN:
		p.buf.WriteString("IN")
	case NOTIN:
		p.buf.WriteString("NOT IN")
	case IS:
		p.buf.WriteString("IS")
	case ISNOT:
		p.buf.WriteString("IS NOT")
	default:
		return fmt.Errorf("invalid binary operator %v", t.Operator)
	}

	p.buf.WriteRune(' ')

	err = p.writeExpr(t.Right)
	if err != nil {
		return err
	}

	return nil
}

func (p *writer) writeAllColumnsExpr(t *AllColumnsExpr) error {
	if t.Table != "" {
		if err := p.writeIdentifier(t.Table); err != nil {
			return err
		}
		p.buf.WriteRune('.')
	}
	p.buf.WriteRune('*')
	return nil
}

func (p *writer) writeParameterExpr(t *ParameterExpr) error {
	if p.ReplaceParams {
		p.writeValue(t.Value)
	} else if p.isCommonTableExpr {
		// CTE's don't allow parameters so we have to replace them
		p.writeValue(t.Value)
	} else {
		if t.Name != "" {
			p.buf.WriteRune('?')
			p.params = append(p.params, t.Value)
		} else {
			p.buf.WriteRune('?')
			p.params = append(p.params, t.Value)
		}
	}
	return nil
}

func (p *writer) writeValue(v interface{}) error {
	switch t := v.(type) {
	case int, int64, float64, bool:
		p.buf.WriteString(fmt.Sprintf("%v", t))
	case string:
		p.buf.WriteRune('"')
		p.buf.WriteString(sanitize(t))
		p.buf.WriteRune('"')
	case time.Time:
		p.buf.WriteRune('"')
		p.buf.WriteString(sanitize(t.Format("2006-01-02 15:04:05")))
		p.buf.WriteRune('"')
	case nil:
		p.buf.WriteString("null")
	default:
		p.buf.WriteRune('"')
		p.buf.WriteString(fmt.Sprintf("[%T]", t))
		p.buf.WriteRune('"')
	}

	return nil
}

func (p *writer) writeConstantExpr(t *ConstantExpr) error {
	switch t.Kind {
	case INT, FLOAT, HEX:
		p.buf.WriteString(t.Value)
	case STRING:
		p.buf.WriteRune('"')
		p.buf.WriteString(sanitize(t.Value))
		p.buf.WriteRune('"')
	case NULL:
		p.buf.WriteString("null")
	case TRUE:
		switch p.driver {
		case "sqlite3":
			p.buf.WriteString("1")
		default:
			p.buf.WriteString("true")
		}
	case FALSE:
		switch p.driver {
		case "sqlite3":
			p.buf.WriteString("0")
		default:
			p.buf.WriteString("false")
		}
	case DEFAULT:
		p.buf.WriteString("default")
	default:
		return fmt.Errorf("invalid constant type: %v %v at %v", t.Kind, t.Value, t.Position())
	}
	return nil
}

func sanitize(s string) string {
	return strings.Replace(s, "\"", "\\\"", -1)
}
