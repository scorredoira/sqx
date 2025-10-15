//go:generate stringer -type=Type

package sqx

import (
	"bytes"
	"fmt"

	"github.com/scorredoira/sim/src/lib/clock"
)

type Position struct {
	Line   int
	Column int
	Length int
}

func (p Position) String() string {
	var buf bytes.Buffer

	if p.Line > 0 {
		fmt.Fprintf(&buf, "line %d ", p.Line+1)
	}

	fmt.Fprintf(&buf, "column %d", p.Column)
	return buf.String()
}

type Token struct {
	Str  string
	Pos  Position
	Type Type
}

type Error struct {
	Message string
	Token   string
	Pos     Position
}

func (e *Error) Position() Position {
	return e.Pos
}

func (e *Error) Error() string {
	return fmt.Sprintf("%v: %v", e.Pos, e.Message)
}

type ParamsQuery interface {
	GetParams() []interface{}
}

// All node types implement the Node interface.
type Node interface {
	Position() Position
}

// All expression nodes implement the Expr interface.
type Expr interface {
	Node
	exprNode()
}

// All SQL queries implement the Query interface.
type Query interface {
	Node
	queryNode()
	Parameters(c *clock.Clock) []interface{}
}

type SqlFrom interface {
	Node
	fromNode()
}

type FromExpr struct {
	From  *ParenExpr
	Alias string
	Joins []*Join
}

func (a *FromExpr) Position() Position {
	return a.From.Position()
}
func (a *FromExpr) fromNode() {}

type SelectExpr struct {
	Expr  Expr
	Alias string
}

func (q *SelectExpr) Position() Position {
	return q.Expr.Position()
}

func (q *SelectExpr) exprNode() {}

type AllColumnsExpr struct {
	Table string
	Pos   Position
}

func (q *AllColumnsExpr) Position() Position {
	return q.Pos
}

func (q *AllColumnsExpr) exprNode() {}

type OrderColumn struct {
	Expr Expr
	Type Type
}

type ParameterExpr struct {
	Value interface{}
	Name  string
	Pos   Position
}

func (q *ParameterExpr) Position() Position {
	return q.Pos
}

func (q *ParameterExpr) exprNode() {}

type TableName struct {
	Database string
	Name     string
	Pos      Position
}

type ColumnValue struct {
	Expr  Expr
	Table string
	Name  string
	Pos   Position
}

type Table struct {
	Name     string
	Database string
	Alias    string
	Joins    []*Join
	Pos      Position
}

// RefName returns the name as how it should be referenced.
// If it has an alias, the alias, and if not, the name.
func (q *Table) RefName() string {
	if q.Alias != "" {
		return q.Alias
	}
	return q.Name
}

func (q *Table) FullName() string {
	if q.Alias != "" {
		return q.Alias
	}

	if q.Database != "" {
		return q.Database + "." + q.Name
	}

	return q.Name
}

func (q *Table) Position() Position {
	return q.Pos
}

func (q *Table) fromNode() {}

type Join struct {
	TableExpr SqlFrom
	On        Expr
	Alias     string
	Pos       Position
	Type      Type
}

func (j *Join) HasCondition(condition string) bool {
	return j.findInExpression(j.On, condition)
}

func (j *Join) And(condition string) error {
	p := NewStrParser(condition)
	if err := p.lexer.run(); err != nil {
		return err
	}

	newExpr, err := p.parseRelation()
	if err != nil {
		return err
	}

	j.On = &BinaryExpr{
		Left:     j.On,
		Operator: AND,
		Right:    newExpr,
	}

	return nil
}

func (j *Join) findInExpression(expr Expr, target string) bool {
	// Try to parse the target and compare structurally
	if j.matchesExpression(expr, target) {
		return true
	}

	// Then try to find recursively in sub-expressions
	switch e := expr.(type) {
	case *BinaryExpr:
		return j.findInExpression(e.Left, target) || j.findInExpression(e.Right, target)
	case *ColumnNameExpr:
		return e.FullName() == target
	case *IdentExpr:
		return e.Name == target
	case *ConstantExpr:
		return e.Value == target
	}
	return false
}

func (j *Join) matchesExpression(expr Expr, target string) bool {
	// Parse the target string
	p := NewStrParser(target)
	if err := p.lexer.run(); err != nil {
		return false
	}

	targetExpr, err := p.parseRelation()
	if err != nil {
		return false
	}

	// Compare the expressions structurally
	return j.expressionsEqual(expr, targetExpr)
}

func (j *Join) expressionsEqual(a, b Expr) bool {
	switch aExpr := a.(type) {
	case *BinaryExpr:
		if bExpr, ok := b.(*BinaryExpr); ok {
			return aExpr.Operator == bExpr.Operator &&
				j.expressionsEqual(aExpr.Left, bExpr.Left) &&
				j.expressionsEqual(aExpr.Right, bExpr.Right)
		}
	case *ColumnNameExpr:
		if bExpr, ok := b.(*ColumnNameExpr); ok {
			return aExpr.Name == bExpr.Name && aExpr.Table == bExpr.Table
		}
	case *IdentExpr:
		if bExpr, ok := b.(*IdentExpr); ok {
			return aExpr.Name == bExpr.Name
		}
	case *ConstantExpr:
		if bExpr, ok := b.(*ConstantExpr); ok {
			return aExpr.Value == bExpr.Value
		}
	}
	return false
}

type WherePart struct {
	Expr Expr
	Pos  Position
}

type Limit struct {
	RowCount Expr
	Offset   Expr
	Pos      Position
}

type ColumnType byte

const (
	Int ColumnType = iota
	BigInt
	Decimal
	Char
	Varchar
	Text
	MediumText
	Bool
	Blob
	MediumBlob
	DatTime
)

type CreateColumn struct {
	Name          string
	Default       string
	Size          string
	Decimals      string
	Nullable      bool
	Unsigned      bool
	Key           bool
	Type          ColumnType
	AutoIncrement bool
}

type Constraint struct {
	Name    string
	Type    string
	Columns []string
}

func (Constraint) constraintNode() {}

type Index struct {
	Columns []string
}

type ForeginKey struct {
	Name          string
	Column        string
	RefTable      string
	RefColumn     string
	DeleteCascade bool
	DeleteSetNull bool
}

func (ForeginKey) constraintNode() {}

type CreateTableConstraint interface {
	constraintNode()
}

type Column struct {
	Table string
	Name  string
}

type CreateDatabaseQuery struct {
	Name        string
	Pos         Position
	IfNotExists bool
}

func (q *CreateDatabaseQuery) Position() Position {
	return q.Pos
}

func (q *CreateDatabaseQuery) Parameters(c *clock.Clock) []interface{} {
	return getParameters(q, c)
}

func (q *CreateDatabaseQuery) queryNode() {}

type CreateTableQuery struct {
	Database    string
	Name        string
	Columns     []*CreateColumn
	Constraints []CreateTableConstraint
	Indexes     []*Index
	Pos         Position
	IfNotExists bool
}

func (q *CreateTableQuery) Position() Position {
	return q.Pos
}

func (q *CreateTableQuery) Parameters(c *clock.Clock) []interface{} {
	return getParameters(q, c)
}

func (q *CreateTableQuery) queryNode() {}

type CreateIndexQuery struct {
	Name     string
	Database string
	Table    string
	Columns  []string
	Pos      Position
	Unique   bool
}

func (q *CreateIndexQuery) Position() Position {
	return q.Pos
}
func (q *CreateIndexQuery) Parameters(c *clock.Clock) []interface{} {
	return nil
}

func (q *CreateIndexQuery) queryNode() {}

type ShowQuery struct {
	Type     string
	Database string
	Table    string
	Pos      Position
}

func (q *ShowQuery) Parameters(c *clock.Clock) []interface{} {
	return getParameters(q, c)
}

func (q *ShowQuery) Position() Position {
	return q.Pos
}

func (q *ShowQuery) queryNode() {}

type SetQuery struct {
	Variable string
	Value    Expr
	Pos      Position
}

func (q *SetQuery) Parameters(c *clock.Clock) []interface{} {
	return getParameters(q, c)
}

func (q *SetQuery) Position() Position {
	return q.Pos
}

func (q *SetQuery) queryNode() {}

type DropDatabaseQuery struct {
	Database string
	Pos      Position
	IfExists bool
}

func (q *DropDatabaseQuery) Parameters(c *clock.Clock) []interface{} {
	return getParameters(q, c)
}

func (q *DropDatabaseQuery) Position() Position {
	return q.Pos
}

func (q *DropDatabaseQuery) queryNode() {}

type DropTableQuery struct {
	Database string
	Table    string
	Pos      Position
	IfExists bool
}

func (q *DropTableQuery) Position() Position {
	return q.Pos
}

func (q *DropTableQuery) Parameters(c *clock.Clock) []interface{} {
	return getParameters(q, c)
}

func (q *DropTableQuery) queryNode() {}

type RenameTableQuery struct {
	Database string
	FromName string
	ToName   string
	Pos      Position
}

func (q *RenameTableQuery) Parameters(c *clock.Clock) []interface{} {
	return getParameters(q, c)
}

func (q *RenameTableQuery) Position() Position {
	return q.Pos
}

func (q *RenameTableQuery) queryNode() {}

type TruncateQuery struct {
	Database string
	Table    string
	Pos      Position
}

func (q *TruncateQuery) Parameters(c *clock.Clock) []interface{} {
	return getParameters(q, c)
}

func (q *TruncateQuery) Position() Position {
	return q.Pos
}

func (q *TruncateQuery) queryNode() {}

type AlterDropQuery struct {
	Database string
	Table    string
	Type     string
	Item     string
	Pos      Position
	IfExists bool
}

func (q *AlterDropQuery) Parameters(c *clock.Clock) []interface{} {
	return getParameters(q, c)
}

func (q *AlterDropQuery) Position() Position {
	return q.Pos
}

func (q *AlterDropQuery) queryNode() {}

type AlterAutoIncrementQuery struct {
	Database string
	Table    string
	Value    int
	Pos      Position
}

func (q *AlterAutoIncrementQuery) Parameters(c *clock.Clock) []interface{} {
	return getParameters(q, c)
}

func (q *AlterAutoIncrementQuery) Position() Position {
	return q.Pos
}

func (q *AlterAutoIncrementQuery) queryNode() {}

type AddColumnQuery struct {
	Column   *CreateColumn
	Database string
	Table    string
	Pos      Position
}

func (q *AddColumnQuery) Parameters(c *clock.Clock) []interface{} {
	return getParameters(q, c)
}

func (q *AddColumnQuery) Position() Position {
	return q.Pos
}

func (q *AddColumnQuery) queryNode() {}

type ChangeColumnQuery struct {
	Column   *CreateColumn
	Database string
	Table    string
	Name     string
	First    bool
	After    string
	Pos      Position
}

func (q *ChangeColumnQuery) Parameters(c *clock.Clock) []interface{} {
	return getParameters(q, c)
}

func (q *ChangeColumnQuery) Position() Position {
	return q.Pos
}

func (q *ChangeColumnQuery) queryNode() {}

type ModifyColumnQuery struct {
	Column   *CreateColumn
	Database string
	Table    string
	First    bool
	After    string
	Pos      Position
}

func (q *ModifyColumnQuery) Parameters(c *clock.Clock) []interface{} {
	return getParameters(q, c)
}

func (q *ModifyColumnQuery) Position() Position {
	return q.Pos
}

func (q *ModifyColumnQuery) queryNode() {}

type RenameColumnQuery struct {
	Database string
	Table    string
	OldName  string
	NewName  string
	Pos      Position
}

func (q *RenameColumnQuery) Parameters(c *clock.Clock) []interface{} {
	return getParameters(q, c)
}

func (q *RenameColumnQuery) Position() Position {
	return q.Pos
}

func (q *RenameColumnQuery) queryNode() {}

type AddConstraintQuery struct {
	Type     string
	Database string
	Table    string
	Name     string
	Columns  []*ColumnNameExpr
	Pos      Position
}

func (q *AddConstraintQuery) Parameters(c *clock.Clock) []interface{} {
	return getParameters(q, c)
}

func (q *AddConstraintQuery) Position() Position {
	return q.Pos
}

func (q *AddConstraintQuery) queryNode() {}

type AddFKQuery struct {
	RefDatabase   string
	Type          string
	Database      string
	Table         string
	Name          string
	Column        string
	RefTable      string
	RefColumn     string
	Pos           Position
	UpdateCascade bool
	UpdateSetNull bool
	DeleteCascade bool
	DeleteSetNull bool
}

func (q *AddFKQuery) Position() Position {
	return q.Pos
}

func (q *AddFKQuery) Parameters(c *clock.Clock) []interface{} {
	return getParameters(q, c)
}

func (q *AddFKQuery) queryNode() {}

type AddIndexQuery struct {
	Database string
	Table    string
	Name     string
	Columns  []string
	Pos      Position
	Unique   bool
}

func (q *AddIndexQuery) Position() Position {
	return q.Pos
}

func (q *AddIndexQuery) Parameters(c *clock.Clock) []interface{} {
	return getParameters(q, c)
}

func (q *AddIndexQuery) queryNode() {}

type DropIndexQuery struct {
	Name  string
	Table string
	Pos   Position
}

func (q *DropIndexQuery) Position() Position {
	return q.Pos
}

func (q *DropIndexQuery) Parameters(c *clock.Clock) []interface{} {
	return getParameters(q, c)
}

func (q *DropIndexQuery) queryNode() {}

type UnionExpr struct {
	Expr *SelectQuery
	All  bool
}

func (q *UnionExpr) Position() Position {
	return q.Expr.Position()
}

func (q *UnionExpr) exprNode() {}

type CommonTableExpressionExpr struct {
	Expr      *SelectQuery
	Alias     string
	Recursive bool
}

func (q *CommonTableExpressionExpr) Position() Position {
	return q.Expr.Position()
}

func (q *CommonTableExpressionExpr) exprNode() {}

type SelectQuery struct {
	CommonTableExpressions []*CommonTableExpressionExpr
	HavingPart             *WherePart
	LimitPart              *Limit
	WherePart              *WherePart
	GroupByPart            []Expr
	OrderByPart            []*OrderColumn
	From                   []SqlFrom
	Columns                []Expr
	UnionPart              []*UnionExpr
	Pos                    Position
	Distinct               bool
	ForUpdate              bool
	WithRollup             bool
}

func (q *SelectQuery) Position() Position {
	return q.Pos
}

func (q *SelectQuery) Parameters(c *clock.Clock) []interface{} {
	return getParameters(q, c)
}

func (q *SelectQuery) queryNode() {}

type JoinInfo struct {
	Query     *SelectQuery
	FromIndex int
	JoinIndex int
	Join      *Join
}

func (ji *JoinInfo) GetTableName() string {
	switch t := ji.Join.TableExpr.(type) {
	case *Table:
		return t.Name
	}
	return ""
}

func (ji *JoinInfo) GetTableAlias() string {
	switch t := ji.Join.TableExpr.(type) {
	case *Table:
		return t.Alias
	}
	return ""
}

func (ji *JoinInfo) GetTableIdentifier() string {
	alias := ji.GetTableAlias()
	if alias != "" {
		return alias
	}
	return ji.GetTableName()
}

func (ji *JoinInfo) IsTable() bool {
	_, ok := ji.Join.TableExpr.(*Table)
	return ok
}

func (ji *JoinInfo) HasFilterColumn(column string) bool {
	identifier := ji.GetTableIdentifier()
	if identifier == "" {
		return false
	}

	if ji.Join.On == nil {
		return false
	}

	return hasFilterColumn(ji.Join.On, identifier, column)
}

func (q *SelectQuery) GetJoins() []*JoinInfo {
	var joins []*JoinInfo

	for fromIndex, from := range q.From {
		switch t := from.(type) {
		case *Table:
			for joinIndex, join := range t.Joins {
				joins = append(joins, &JoinInfo{
					Query:     q,
					FromIndex: fromIndex,
					JoinIndex: joinIndex,
					Join:      join,
				})
			}
		case *FromExpr:
			for joinIndex, join := range t.Joins {
				joins = append(joins, &JoinInfo{
					Query:     q,
					FromIndex: fromIndex,
					JoinIndex: joinIndex,
					Join:      join,
				})
			}
		}
	}

	return joins
}

func (q *SelectQuery) FindJoinByTable(tableName string) *JoinInfo {
	joins := q.GetJoins()

	for _, joinInfo := range joins {
		if joinInfo.GetTableName() == tableName || joinInfo.GetTableAlias() == tableName {
			return joinInfo
		}
	}

	return nil
}

type InsertQuery struct {
	Table              *TableName
	Select             *SelectQuery
	Columns            []*ColumnNameExpr
	Values             []Expr
	BatchValues        [][]Expr      // Para batch insert: VALUES (...), (...), (...)
	UpdateColumns      []ColumnValue // Columnas para ON DUPLICATE KEY UPDATE
	Pos                Position
	DuplicateKeyUpdate bool
	Ignore             bool
}

func (q *InsertQuery) Position() Position {
	return q.Pos
}

func (q *InsertQuery) Parameters(c *clock.Clock) []interface{} {
	return getParameters(q, c)
}

func (q *InsertQuery) queryNode() {}

type UpdateQuery struct {
	Table       *Table
	WherePart   *WherePart
	OrderByPart []*OrderColumn
	LimitPart   *Limit
	Columns     []ColumnValue
	Pos         Position
}

func (q *UpdateQuery) Parameters(c *clock.Clock) []interface{} {
	return getParameters(q, c)
}

func (q *UpdateQuery) Position() Position {
	return q.Pos
}

func (q *UpdateQuery) queryNode() {}

type DeleteQuery struct {
	Table     *Table
	WherePart *WherePart
	LimitPart *Limit
	Alias     []string
	Pos       Position
}

func (q *DeleteQuery) Position() Position {
	return q.Pos
}

func (q *DeleteQuery) Parameters(c *clock.Clock) []interface{} {
	return getParameters(q, c)
}

func (q *DeleteQuery) queryNode() {}

func (q *SelectQuery) exprNode() {}

type ColumnNameExpr struct {
	Name  string
	Table string
	Alias string
	Pos   Position
}

func (i *ColumnNameExpr) FullName() string {
	if i.Table == "" {
		return i.Name
	}
	return i.Table + "." + i.Name
}

func (i *ColumnNameExpr) Position() Position {
	return i.Pos
}
func (i *ColumnNameExpr) exprNode() {}

type WindowFuncExpr struct {
	Expr       *CallExpr
	Over       []*ColumnNameExpr
	OrderExprs []*OrderColumn
	Alias      string
	Pos        Position
}

func (i *WindowFuncExpr) Position() Position {
	return i.Pos
}
func (i *WindowFuncExpr) exprNode() {}

type CaseExpr struct {
	WhenExprs []*ThenExpr
	Else      Expr
	Pos       Position
}

func (i *CaseExpr) Position() Position {
	return i.Pos
}
func (i *CaseExpr) exprNode() {}

type ThenExpr struct {
	Expr Expr
	Then Expr
	Pos  Position
}

func (i *ThenExpr) Position() Position {
	return i.Pos
}
func (i *ThenExpr) exprNode() {}

type BetweenExpr struct {
	LExpr Expr
	RExpr Expr
}

func (i *BetweenExpr) Position() Position {
	return i.LExpr.Position()
}
func (i *BetweenExpr) exprNode() {}

type InExpr struct {
	Values []Expr
	LParen Position
	RParen Position
}

func (i *InExpr) Position() Position {
	return i.LParen
}
func (i *InExpr) exprNode() {}

type IdentExpr struct {
	Name string
	Pos  Position
}

func (i *IdentExpr) Position() Position {
	return i.Pos
}
func (i *IdentExpr) exprNode() {}

type ConstantExpr struct {
	Value string
	Pos   Position
	Kind  Type
}

func (i *ConstantExpr) Position() Position {
	return i.Pos
}
func (i *ConstantExpr) exprNode() {}

type UnaryExpr struct {
	Operand  Expr
	Pos      Position
	Operator Type
}

func (i *UnaryExpr) Position() Position {
	return i.Pos
}
func (i *UnaryExpr) exprNode() {}

type ParenExpr struct {
	X      Expr
	LParen Position
	RParen Position
}

func (i *ParenExpr) Position() Position {
	return i.X.Position()
}
func (i *ParenExpr) exprNode() {}
func (q *ParenExpr) fromNode() {}

type BinaryExpr struct {
	Left     Expr
	Right    Expr
	Operator Type
}

func (i *BinaryExpr) Position() Position {
	return i.Left.Position()
}
func (i *BinaryExpr) exprNode() {}

type CallExpr struct {
	Name string
	Args []Expr
	Pos  Position
}

func (i *CallExpr) Position() Position {
	return i.Pos
}
func (i *CallExpr) exprNode() {}

type GroupConcatExpr struct {
	Separator   Expr
	Expressions []Expr
	OrderByPart []*OrderColumn
	Pos         Position
	Distinct    bool
}

func (i *GroupConcatExpr) Position() Position {
	return i.Pos
}
func (i *GroupConcatExpr) exprNode() {}

type CountExpr struct {
	Expressions []Expr
	Pos         Position
	Distinct    bool
}

func (i *CountExpr) Position() Position {
	return i.Pos
}
func (i *CountExpr) exprNode() {}

type DateIntervalExpr struct {
	Type      string
	Pos       Position
	Value     int
	ValueExpr Expr // For parameterized intervals like INTERVAL ? DAY
}

func (i *DateIntervalExpr) Position() Position {
	return i.Pos
}
func (i *DateIntervalExpr) exprNode() {}

type ValuesExpr struct {
	Column *ColumnNameExpr
	Pos    Position
}

func (i *ValuesExpr) Position() Position {
	return i.Pos
}
func (i *ValuesExpr) exprNode() {}

func getParameters(q Query, c *clock.Clock) []interface{} {
	_, params, _ := NewWriter(q, "", "", "", "", c).Write()
	return params
}

var reservedWords = map[string]Type{
	"CREATE":     CREATE,
	"SHOW":       SHOW,
	"ALTER":      ALTER,
	"TRUNCATE":   TRUNCATE,
	"RENAME":     RENAME,
	"DROP":       DROP,
	"TABLE":      TABLE,
	"DATABASE":   DATABASE,
	"NOT":        NOT,
	"EXISTS":     EXISTS,
	"CONSTRAINT": CONSTRAINT,
	"INDEX":      INDEX,
	"PRIMARY":    PRIMARY,
	"INT":        INTEGER,
	"INTEGER":    INTEGER,
	"BIGINT":     BIGINT,
	"DECIMAL":    DECIMAL,
	"CHAR":       CHAR,
	"VARCHAR":    VARCHAR,
	"TEXT":       TEXT,
	"MEDIUMTEXT": MEDIUMTEXT,
	"BOOL":       BOOL,
	"BLOB":       BLOB,
	"MEDIUMBLOB": MEDIUMBLOB,
	"DATETIME":   DATETIME,
	"DEFAULT":    DEFAULT,
	"UNSIGNED":   UNSIGNED,
	"SELECT":     SELECT,
	"WITH":       WITH,
	"DISTINCT":   DISTINCT,
	"INSERT":     INSERT,
	"INTO":       INTO,
	"VALUES":     VALUES,
	"UPDATE":     UPDATE,
	"SET":        SET,
	"DELETE":     DELETE,
	"FROM":       FROM,
	"WHERE":      WHERE,
	"GROUP":      GROUP,
	"HAVING":     HAVING,
	"JOIN":       JOIN,
	"LEFT":       LEFT,
	"RIGHT":      RIGHT,
	"INNER":      INNER,
	"OUTER":      OUTER,
	"CROSS":      CROSS,
	"ON":         ON,
	"AS":         AS,
	"IN":         IN,
	"BETWEEN":    BETWEEN,
	"IS":         IS,
	"LIKE":       LIKE,
	"NOTLIKE":    NOTLIKE,
	"ORDER":      ORDER,
	"BY":         BY,
	"ASC":        ASC,
	"DESC":       DESC,
	"RANDOM":     RANDOM,
	"LIMIT":      LIMIT,
	"AND":        AND,
	"OR":         OR,
	"NULL":       NULL,
	"TRUE":       TRUE,
	"FALSE":      FALSE,
	"FOR":        FOR,
	"UNION":      UNION,
	"CASE":       CASE,
	"WHEN":       WHEN,
	"ELSE":       ELSE,
	"THEN":       THEN,
}

type Type byte

const (
	NOTSET Type = iota
	ERROR
	EOF
	COMMENT // --

	// Keywords
	CREATE
	SHOW
	DROP
	TRUNCATE
	ALTER
	RENAME
	TABLE
	DATABASE
	NOT
	EXISTS
	CONSTRAINT
	INDEX
	PRIMARY
	INTEGER
	BIGINT
	DECIMAL
	CHAR
	VARCHAR
	TEXT
	MEDIUMTEXT
	BOOL
	BLOB
	MEDIUMBLOB
	DATETIME
	DEFAULT
	UNSIGNED

	SELECT
	WITH
	DISTINCT
	INSERT
	INTO
	VALUES
	UPDATE
	SET
	DELETE
	FROM
	WHERE
	GROUP
	HAVING
	JOIN
	LEFT
	RIGHT
	INNER
	OUTER
	CROSS
	ON
	AS
	IN
	NOTIN
	BETWEEN
	LIKE
	IS
	ISNOT
	NOTLIKE
	NOTEXISTS
	ORDER
	BY
	ASC
	DESC
	RANDOM
	LIMIT
	UNION
	AND
	OR
	NULL
	TRUE
	FALSE

	FOR

	CASE
	WHEN
	ELSE
	THEN

	IDENT  //  fields, tables...
	INT    // 12345
	FLOAT  // 123.45
	HEX    // 0x1F
	STRING // "abc"

	// Operators and delimiters
	ADD // +
	SUB // -
	MUL // *
	DIV // /
	MOD // %

	LSF // << left shift
	RSF // >> right shift
	ANB // &  binary AND

	EQL // =
	LSS // <
	GTR // >
	NT  // !

	NEQ // !=
	LEQ // <=
	GEQ // >=

	LPAREN // (
	LBRACK // [
	LBRACE // {
	COMMA  // ,
	PERIOD // .

	RPAREN    // )
	COLON     // ;
	SEMICOLON // ;
	QUESTION  // ?
	AT        // @
)
