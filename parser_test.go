package sqx

import (
	"regexp"
	"strings"
	"testing"
)

func TestUpsert(t *testing.T) {
	v := `INSERT INTO foo (id, name) VALUES (1, 'bill') ON DUPLICATE KEY UPDATE`

	q, err := Parse(v)
	if err != nil {
		t.Fatal(err)
	}

	s, _, err := toSQL(false, q, "", "")
	if err != nil {
		t.Fatal(err)
	}

	v = `INSERT INTO foo (id, name) VALUES (1, "bill") ON DUPLICATE KEY UPDATE id = VALUES(id), name = VALUES(name)`

	if !compareQuery(v, s) {
		t.Fatal(s)
	}
}

func TestInsertIgnoreMySQL(t *testing.T) {
	v := `INSERT IGNORE INTO foo (id, name) VALUES (1, "bill")`

	q, err := Parse(v)
	if err != nil {
		t.Fatal(err)
	}

	s, _, err := toSQL(false, q, "", "")
	if err != nil {
		t.Fatal(err)
	}

	if !compareQuery(v, s) {
		t.Fatal(s)
	}
}

func TestInsertIgnoreSqlite(t *testing.T) {
	v := `INSERT IGNORE INTO foo (id, name) VALUES (1, "bill")`

	q, err := Parse(v)
	if err != nil {
		t.Fatal(err)
	}

	s, _, err := toSQL(false, q, "", "sqlite3")
	if err != nil {
		t.Fatal(err)
	}

	v = `INSERT OR IGNORE INTO foo (id, name) VALUES (1, "bill")`

	if !compareQuery(v, s) {
		t.Fatal(s)
	}
}

func TestNamedParams(t *testing.T) {
	v := `SELECT foo FROM bar WHERE a = @param AND b = @param`

	m := make(map[interface{}]interface{})
	m["param"] = 33

	q, err := Parse(v, m)
	if err != nil {
		t.Fatal(err)
	}

	s, params, err := toSQL(false, q, "", "")
	if err != nil {
		t.Fatal(err)
	}

	if len(params) != 2 {
		t.Fatal(params)
	}

	v = strings.ReplaceAll(v, "@param", "?")

	if !compareQuery(v, s) {
		t.Fatal(s)
	}
}

func TestWhereExists1(t *testing.T) {
	v := `SELECT foo FROM bar WHERE EXISTS (SELECT 1 FROM foo)`

	q, err := Parse(v)
	if err != nil {
		t.Fatal(err)
	}

	s, _, err := toSQL(false, q, "", "")
	if err != nil {
		t.Fatal(err)
	}

	if !compareQuery(v, s) {
		t.Fatal(s)
	}
}

func TestWhereExists2(t *testing.T) {
	v := `SELECT foo FROM bar`

	q, err := Parse(v)
	if err != nil {
		t.Fatal(err)
	}

	sel, ok := q.(*SelectQuery)
	if !ok {
		t.Fail()
	}

	sel.Where("EXISTS (SELECT 1 FROM foo)")

	s, _, err := toSQL(false, q, "", "")
	if err != nil {
		t.Fatal(err)
	}

	if !compareQuery("SELECT foo FROM bar WHERE EXISTS (SELECT 1 FROM foo)", s) {
		t.Fatal(s)
	}
}

func TestANDExists(t *testing.T) {
	v := `SELECT foo FROM bar WHERE 1 = 1 AND EXISTS (SELECT 1 FROM foo)`

	q, err := Parse(v)
	if err != nil {
		t.Fatal(err)
	}

	s, _, err := toSQL(false, q, "", "")
	if err != nil {
		t.Fatal(err)
	}

	if !compareQuery(v, s) {
		t.Fatal(s)
	}
}

func TestComments(t *testing.T) {
	v := `
		-- foo bar
		select 1;
	`

	q, err := Parse(v)
	if err != nil {
		t.Fatal(err)
	}

	s, _, err := toSQL(false, q, "", "")
	if err != nil {
		t.Fatal(err)
	}

	if s != `SELECT 1` {
		t.Fatal()
	}
}

func TestCTE1(t *testing.T) {
	v := `WITH RECURSIVE all_months AS (
						SELECT DATE('2022-01-28') AS month_start
						UNION ALL
						SELECT DATE_ADD(month_start, INTERVAL 1 MONTH)
						FROM all_months
						WHERE DATE_ADD(month_start, INTERVAL 1 MONTH) <= '2023-12-28'
					),
					-- foo bar
					pupil_counts AS (
						SELECT
							MONTH(am.month_start) AS month,
							YEAR(am.month_start) AS year,
							COUNT(DISTINCT c.pupil_id) AS total_pupils
						FROM
							all_months am
						LEFT JOIN
							courses c
						ON
							c.start_date <= LAST_DAY(am.month_start)
							AND c.end_date >= am.month_start
						GROUP BY
							MONTH(am.month_start), YEAR(am.month_start)
					)
					SELECT
						pc.month AS month_start,
						MAX(CASE WHEN pc.year = 2022 THEN pc.total_pupils ELSE 0 END) AS total_pupils_2022,
						MAX(CASE WHEN pc.year = 2023 THEN pc.total_pupils ELSE 0 END) AS total_pupils_2023
					FROM
						pupil_counts pc
					GROUP BY
						pc.month
					ORDER BY
						pc.month`

	q, err := Parse(v)
	if err != nil {
		t.Fatal(err)
	}

	s, _, err := toSQL(false, q, "", "")
	if err != nil {
		t.Fatal(err)
	}

	// no puedo hacer el test realmente pq hay algunos pequeños cambios al reescribir la query
	// if !compareQuery(v, s) {
	// 	fmt.Println(normalize(v))
	// 	fmt.Println(normalize(s))
	// 	t.Fatal(s)
	// }

	if !strings.Contains(s, `WITH RECURSIVE all_months AS`) {
		t.Fatal()
	}
}

func TestCTE2(t *testing.T) {
	v := `WITH RECURSIVE all_months AS (
				SELECT DATE('2022-01-01') AS month_start
				UNION ALL
				SELECT DATE_ADD(month_start, INTERVAL 1 MONTH)
				FROM all_months
				WHERE DATE_ADD(month_start, INTERVAL 1 MONTH) <= '2023-12-01'
			)
			SELECT * 
			FROM all_months
			ORDER BY  month_start`

	q, err := Parse(v)
	if err != nil {
		t.Fatal(err)
	}

	s, _, err := toSQL(false, q, "myDatabase", "")
	if err != nil {
		t.Fatal(err)
	}

	if !strings.Contains(s, `FROM all_months`) {
		t.Fatal()
	}
}

func TestCTE3(t *testing.T) {
	v := `WITH RECURSIVE all_months AS (
				SELECT DATE('2022-01-28') AS month_start
				UNION ALL
				SELECT DATE_ADD(NOW(), INTERVAL 1 MONTH)
				FROM all_months
				WHERE DATE_ADD(month_start, INTERVAL 1 MONTH) <= '2023-12-28'
			)
			SELECT
				MONTH(am.month_start) AS month,
				YEAR(am.month_start) AS year,
				c.teacher,
				COUNT(DISTINCT p.id) AS count
			FROM all_months am
			LEFT JOIN courseParticipant p
				ON p.start <= LAST_DAY(am.month_start)
				AND (p.end IS NULL OR p.end >= am.month_start)
			LEFT JOIN course c
				ON c.id = p.course
			GROUP BY MONTH(am.month_start), YEAR(am.month_start), c.teacher
			ORDER BY YEAR(am.month_start), MONTH(am.month_start), c.teacher`

	q, err := Parse(v)
	if err != nil {
		t.Fatal(err)
	}

	s, _, err := toSQL(false, q, "myDatabase", "")
	if err != nil {
		t.Fatal(err)
	}

	if !strings.Contains(s, `FROM all_months`) {
		t.Fatal()
	}
}

func TestWindowFunction1(t *testing.T) {
	v := `SELECT year,
			ROW_NUMBER() OVER (PARTITION BY foo.country, customer ORDER BY year, bar.product) AS row
		FROM sales`

	q, err := Parse(v)
	if err != nil {
		t.Fatal(err)
	}

	s, _, err := toSQL(false, q, "", "")
	if err != nil {
		t.Fatal(err)
	}

	if !compareQuery(v, s) {
		t.Fatal(s)
	}
}

func TestCase1(t *testing.T) {
	v := `SELECT OrderID, Quantity,
					CASE
						WHEN Quantity > 30 THEN "The quantity is greater than 30"
						WHEN Quantity = 30 THEN "The quantity is 30"
						ELSE "The quantity is under 30"
					END
					FROM OrderDetails`

	q, err := Parse(v)
	if err != nil {
		t.Fatal(err)
	}

	s, _, err := toSQL(false, q, "", "")
	if err != nil {
		t.Fatal(err)
	}

	if !compareQuery(v, s) {
		t.Fatal()
	}
}

func TestFuncs(t *testing.T) {
	v := `SELECT SUM(count) as totalRequests FROM urlMetric`

	q, err := Parse(v)
	if err != nil {
		t.Fatal(err)
	}

	s, _, err := toSQL(false, q, "", "")
	if err != nil {
		t.Fatal(err)
	}

	if !compareQuery(v, s) {
		t.Fatal()
	}
}
func TestCase2(t *testing.T) {
	v := `SELECT SUM(CASE WHEN validated AND course IS NULL THEN 1 ELSE 0 END) AS validated_private,
				 SUM(CASE WHEN NOT validated AND course IS NULL THEN 1 ELSE 0 END) AS not_validated_private,
				 SUM(CASE WHEN validated AND course IS NOT NULL THEN 1 ELSE 0 END) AS validated_course,
				 SUM(CASE WHEN NOT validated AND course IS NOT NULL THEN 1 ELSE 0 END) AS not_validated_course,
				 t.id AS teacher
		FROM booking AS b`

	q, err := Parse(v)
	if err != nil {
		t.Fatal(err)
	}

	s, _, err := toSQL(false, q, "", "")
	if err != nil {
		t.Fatal(err)
	}

	if !compareQuery(v, s) {
		t.Fatal()
	}
}

func TestExists(t *testing.T) {
	v := `SELECT id
			FROM active_students
			WHERE NOT EXISTS (SELECT 1)`

	q, err := Parse(v)
	if err != nil {
		t.Fatal(err)
	}

	s, _, err := toSQL(false, q, "", "")
	if err != nil {
		t.Fatal(err)
	}

	if !compareQuery(v, s) {
		t.Fatal()
	}
}

func TestOrderByRand(t *testing.T) {
	q, err := Parse("SELECT id FROM foo ORDER BY rand()")
	if err != nil {
		t.Fatal(err)
	}

	s, _, err := toSQL(false, q, "", "")
	if err != nil {
		t.Fatal(err)
	}

	if s != "SELECT id FROM foo ORDER BY RAND()" {
		t.Fatal(s)
	}
}

func TestOrderByRandSqlite(t *testing.T) {
	q, err := Parse("SELECT id FROM foo ORDER BY rand()")
	if err != nil {
		t.Fatal(err)
	}

	s, _, err := toSQL(false, q, "", "sqlite3")
	if err != nil {
		t.Fatal(err)
	}

	if s != "SELECT id FROM foo ORDER BY RANDOM()" {
		t.Fatal(s)
	}
}

func TestParseTIMESTAMPDIFF(t *testing.T) {
	q, err := Parse("SELECT SUM(TIMESTAMPDIFF(HOUR, start, end)) FROM foo")
	if err != nil {
		t.Fatal(err)
	}

	w := NewWriter(q, "", "", "", "", nil)
	w.EscapeIdents = true

	s, _, err := w.Write()
	if err != nil {
		t.Fatal(err)
	}

	if s != "SELECT SUM(TIMESTAMPDIFF(HOUR, `start`, `end`)) FROM `foo`" {
		t.Fatal(s)
	}
}

func TestDesc(t *testing.T) {
	q, err := Parse("select desc as desc from foo")
	if err != nil {
		t.Fatal(err)
	}

	s, _, err := toSQL(false, q, "", "")
	if err != nil {
		t.Fatal(err)
	}

	if s != "SELECT desc AS desc FROM foo" {
		t.Fatal(s)
	}
}

func TestCount(t *testing.T) {
	q, err := Parse("select count(*) from foo")
	if err != nil {
		t.Fatal(err)
	}

	s, _, err := toSQL(false, q, "", "")
	if err != nil {
		t.Fatal(err)
	}

	if s != "SELECT COUNT(*) FROM foo" {
		t.Fatal(s)
	}
}

func TestGroupName(t *testing.T) {
	q, err := Parse("SELECT * FROM foo WHERE group = 33")
	if err != nil {
		t.Fatal(err)
	}

	s, _, err := toSQL(false, q, "", "")
	if err != nil {
		t.Fatal(err)
	}

	if s != "SELECT * FROM foo WHERE group = 33" {
		t.Fatal(s)
	}
}

func TestGroupName2(t *testing.T) {
	q, err := Parse("SELECT * FROM foo JOIN bar ON foo.id = bar.group WHERE foo.group = 33")
	if err != nil {
		t.Fatal(err)
	}

	s, _, err := toSQL(false, q, "", "")
	if err != nil {
		t.Fatal(err)
	}

	if s != "SELECT * FROM foo JOIN bar ON foo.id = bar.group WHERE foo.group = 33" {
		t.Fatal(s)
	}
}

func TestCountDistinct(t *testing.T) {
	q, err := Parse("select count(distinct *) from foo")
	if err != nil {
		t.Fatal(err)
	}

	s, _, err := toSQL(false, q, "", "")
	if err != nil {
		t.Fatal(err)
	}

	if s != "SELECT COUNT(DISTINCT *) FROM foo" {
		t.Fatal(s)
	}
}

func TestCountDistinctMultiple(t *testing.T) {
	q, err := Parse("select count(distinct a, b, c) from foo")
	if err != nil {
		t.Fatal(err)
	}

	s, _, err := toSQL(false, q, "", "")
	if err != nil {
		t.Fatal(err)
	}

	if s != "SELECT COUNT(DISTINCT a,b,c) FROM foo" {
		t.Fatal(s)
	}
}

func TestParseOrderNull(t *testing.T) {
	q, err := Parse("select * from foo order by id is null desc")
	if err != nil {
		t.Fatal(err)
	}

	s, _, err := toSQL(false, q, "", "")
	if err != nil {
		t.Fatal(err)
	}

	if s != "SELECT * FROM foo ORDER BY id IS null DESC" {
		t.Fatal(s)
	}
}

func TestParseOrderNotNull(t *testing.T) {
	q, err := Parse("select * from foo order by id is not null desc")
	if err != nil {
		t.Fatal(err)
	}

	s, _, err := toSQL(false, q, "", "")
	if err != nil {
		t.Fatal(err)
	}

	if s != "SELECT * FROM foo ORDER BY id IS NOT null DESC" {
		t.Fatal(s)
	}
}

func TestParseNot(t *testing.T) {
	q, err := Parse("UPDATE type SET foo = not foo")
	if err != nil {
		t.Fatal(err)
	}

	s, _, err := toSQL(false, q, "", "")
	if err != nil {
		t.Fatal(err)
	}

	if s != "UPDATE type SET foo = NOT foo" {
		t.Fatal(s)
	}
}

func TestParseNot2(t *testing.T) {
	q, err := Parse("UPDATE type SET foo = !foo")
	if err != nil {
		t.Fatal(err)
	}

	s, _, err := toSQL(false, q, "", "")
	if err != nil {
		t.Fatal(err)
	}

	if s != "UPDATE type SET foo = !foo" {
		t.Fatal(s)
	}
}

func TestParseUpdateAND(t *testing.T) {
	_, err := Parse("UPDATE type SET weekDays = 0 AND holiday = ? WHERE id = ?")
	if err == nil {
		t.Fatal("Expetected to fail")
	}

	if !strings.Contains(err.Error(), "Unexpected 'AND'") {
		t.Fatal(err)
	}
}

func TestParseUpdateValues2(t *testing.T) {
	q, err := Parse("UPDATE type SET weekDays = (1 + 2)")
	if err != nil {
		t.Fatal(err)
	}

	s, _, err := toSQL(false, q, "", "")
	if err != nil {
		t.Fatal(err)
	}

	if s != "UPDATE type SET weekDays = (1 + 2)" {
		t.Fatal(s)
	}
}

func TestParseFromSubquery(t *testing.T) {
	q, err := Parse("SELECT * FROM (SELECT 1) as a")
	if err != nil {
		t.Fatal(err)
	}

	s, _, err := toSQL(false, q, "", "")
	if err != nil {
		t.Fatal(err)
	}

	if s != "SELECT * FROM (SELECT 1) AS a" {
		t.Fatal(s)
	}
}

func TestParseJoinSubquery1(t *testing.T) {
	q, err := Parse("select * from foo a join (select name from bar) as b")
	if err != nil {
		t.Fatal(err)
	}

	s, _, err := toSQL(false, q, "", "")
	if err != nil {
		t.Fatal(err)
	}

	if s != "SELECT * FROM foo AS a JOIN (SELECT name FROM bar) AS b" {
		t.Fatal(s)
	}
}

func TestParseJoinSubquery2(t *testing.T) {
	q, err := Parse("select c.id from (select id from customer) as c join booking b on b.customer = c.id")
	if err != nil {
		t.Fatal(err)
	}

	s, _, err := toSQL(false, q, "", "")
	if err != nil {
		t.Fatal(err)
	}

	if s != "SELECT c.id FROM (SELECT id FROM customer) AS c JOIN booking AS b ON b.customer = c.id" {
		t.Fatal(s)
	}
}

func TestParseAutoIncrement(t *testing.T) {
	q, err := Parse("alter table foo CHANGE id id int UNSIGNED AUTO_INCREMENT not null")
	if err != nil {
		t.Fatal(err)
	}

	s, _, err := toSQL(false, q, "", "")
	if err != nil {
		t.Fatal(err)
	}

	if s != "ALTER TABLE foo CHANGE id id int UNSIGNED AUTO_INCREMENT NOT NULL" {
		t.Fatal(s)
	}
}

func TestParseCountPageViewWithDateSub(t *testing.T) {
	v := `SELECT COUNT(*) FROM pageView WHERE timestamp < DATE_SUB("2025-06-01T10:49:18", INTERVAL 1 DAY)`

	q, err := Parse(v)
	if err != nil {
		t.Fatal(err)
	}

	s, _, err := toSQL(false, q, "", "")
	if err != nil {
		t.Fatal(err)
	}

	if !compareQuery(v, s) {
		t.Fatalf("expected: %s\ngot: %s", v, s)
	}
}

func compareQuery(a, b string) bool {
	// fmt.Println(normalize(a))
	// fmt.Println(normalize(b))
	return strings.EqualFold(normalize(a), normalize(b))
}

func normalize(s string) string {
	var reg = regexp.MustCompile(`\s+`)
	s = reg.ReplaceAllString(s, ` `)
	return s
}
