package sqx

import (
	"strings"
	"testing"
)

func TestRenameTable(t *testing.T) {
	q, err := Parse("rename table foo to bar")
	if err != nil {
		t.Fatal(err)
	}

	s, _, err := toSQL(false, q, "", "mysql")
	if err != nil {
		t.Fatal(err)
	}

	if s != "RENAME TABLE foo TO bar" {
		t.Fatal(s)
	}
}

func TestFirst(t *testing.T) {
	q, err := Parse("alter table foo modify desc varchar(6) null first")
	if err != nil {
		t.Fatal(err)
	}

	s, _, err := toSQL(false, q, "", "mysql")
	if err != nil {
		t.Fatal(err)
	}

	if s != "ALTER TABLE foo MODIFY desc varchar(6) NULL FIRST" {
		t.Fatal(s)
	}
}

func TestAfter(t *testing.T) {
	q, err := Parse("alter table foo modify desc varchar(6) null after bar")
	if err != nil {
		t.Fatal(err)
	}

	s, _, err := toSQL(false, q, "", "mysql")
	if err != nil {
		t.Fatal(err)
	}

	if s != "ALTER TABLE foo MODIFY desc varchar(6) NULL AFTER bar" {
		t.Fatal(s)
	}
}

func TestChangeDesc(t *testing.T) {
	q, err := Parse("alter table foo change desc desc varchar(6) null")
	if err != nil {
		t.Fatal(err)
	}

	s, _, err := toSQL(false, q, "", "mysql")
	if err != nil {
		t.Fatal(err)
	}

	if s != "ALTER TABLE foo CHANGE desc desc varchar(6) NULL" {
		t.Fatal(s)
	}
}

func TestIndex(t *testing.T) {
	q, err := Parse("create table foo (id int not null, name text, index (name))")
	if err != nil {
		t.Fatal(err)
	}

	s, _, err := toSQL(false, q, "", "mysql")
	if err != nil {
		t.Fatal(err)
	}

	if strings.HasPrefix(s, "CREATE TABLE foo (id int not null, name text, index (name))") {
		t.Fatal(s)
	}
}

func TestAddColumn(t *testing.T) {
	q, err := Parse("alter table foo add bar varchar(6) null")
	if err != nil {
		t.Fatal(err)
	}

	s, _, err := toSQL(false, q, "", "mysql")
	if err != nil {
		t.Fatal(err)
	}

	if s != "ALTER TABLE foo ADD COLUMN bar varchar(6) NULL" {
		t.Fatal(s)
	}
}

func TestAddColumn1(t *testing.T) {
	q, err := Parse("alter table foo add bar mediumblob null")
	if err != nil {
		t.Fatal(err)
	}

	s, _, err := toSQL(false, q, "", "mysql")
	if err != nil {
		t.Fatal(err)
	}

	if s != "ALTER TABLE foo ADD COLUMN bar mediumblob NULL" {
		t.Fatal(s)
	}
}

func TestAddColumn2(t *testing.T) {
	q, err := Parse("alter table foo add column bar varchar(6) null")
	if err != nil {
		t.Fatal(err)
	}

	s, _, err := toSQL(false, q, "", "mysql")
	if err != nil {
		t.Fatal(err)
	}

	if s != "ALTER TABLE foo ADD COLUMN bar varchar(6) NULL" {
		t.Fatal(s)
	}
}

func TestDropColumn(t *testing.T) {
	q, err := Parse("alter table foo drop column bar")
	if err != nil {
		t.Fatal(err)
	}

	s, _, err := toSQL(false, q, "", "mysql")
	if err != nil {
		t.Fatal(err)
	}

	if s != "ALTER TABLE foo DROP COLUMN bar" {
		t.Fatal(s)
	}
}

func TestChangeColumn(t *testing.T) {
	q, err := Parse("alter table foo change fizz bar varchar(6) null")
	if err != nil {
		t.Fatal(err)
	}

	s, _, err := toSQL(false, q, "", "mysql")
	if err != nil {
		t.Fatal(err)
	}

	if s != "ALTER TABLE foo CHANGE fizz bar varchar(6) NULL" {
		t.Fatal(s)
	}
}

func TestChangeColumn2(t *testing.T) {
	q, err := Parse("alter table foo change fizz bar varchar(6) null first")
	if err != nil {
		t.Fatal(err)
	}

	s, _, err := toSQL(false, q, "", "mysql")
	if err != nil {
		t.Fatal(err)
	}

	if s != "ALTER TABLE foo CHANGE fizz bar varchar(6) NULL FIRST" {
		t.Fatal(s)
	}
}

func TestChangeColumn3(t *testing.T) {
	q, err := Parse("alter table foo change fizz bar varchar(6) null after id")
	if err != nil {
		t.Fatal(err)
	}

	s, _, err := toSQL(false, q, "", "mysql")
	if err != nil {
		t.Fatal(err)
	}

	if s != "ALTER TABLE foo CHANGE fizz bar varchar(6) NULL AFTER id" {
		t.Fatal(s)
	}
}

func TestChangeColumnWithKeyword(t *testing.T) {
	q, err := Parse("alter table bookingType change column price customPrice decimal(15,6) null")
	if err != nil {
		t.Fatal(err)
	}

	s, _, err := toSQL(false, q, "", "mysql")
	if err != nil {
		t.Fatal(err)
	}

	if s != "ALTER TABLE bookingType CHANGE price customPrice decimal(15,6) NULL" {
		t.Fatal(s)
	}
}

func TestChangeColumnWithKeywordFirst(t *testing.T) {
	q, err := Parse("alter table foo change column oldCol newCol varchar(50) not null first")
	if err != nil {
		t.Fatal(err)
	}

	s, _, err := toSQL(false, q, "", "mysql")
	if err != nil {
		t.Fatal(err)
	}

	if s != "ALTER TABLE foo CHANGE oldCol newCol varchar(50) NOT NULL FIRST" {
		t.Fatal(s)
	}
}

func TestChangeColumnWithKeywordAfter(t *testing.T) {
	q, err := Parse("alter table users change column email emailAddress varchar(255) null after name")
	if err != nil {
		t.Fatal(err)
	}

	s, _, err := toSQL(false, q, "", "mysql")
	if err != nil {
		t.Fatal(err)
	}

	if s != "ALTER TABLE users CHANGE email emailAddress varchar(255) NULL AFTER name" {
		t.Fatal(s)
	}
}

func TestRenameColumn(t *testing.T) {
	q, err := Parse("alter table foo rename column old_name to new_name")
	if err != nil {
		t.Fatal(err)
	}

	s, _, err := toSQL(false, q, "", "mysql")
	if err != nil {
		t.Fatal(err)
	}

	if s != "ALTER TABLE foo RENAME COLUMN old_name TO new_name" {
		t.Fatal(s)
	}
}

func TestRenameColumnWithDatabase(t *testing.T) {
	q, err := Parse("alter table mydb.foo rename column old_col to new_col")
	if err != nil {
		t.Fatal(err)
	}

	s, _, err := toSQL(false, q, "", "mysql")
	if err != nil {
		t.Fatal(err)
	}

	if s != "ALTER TABLE mydb.foo RENAME COLUMN old_col TO new_col" {
		t.Fatal(s)
	}
}

func TestRenameColumnRealCase(t *testing.T) {
	q, err := Parse("ALTER TABLE bookingType RENAME COLUMN price TO customPrice")
	if err != nil {
		t.Fatal(err)
	}

	s, _, err := toSQL(false, q, "", "mysql")
	if err != nil {
		t.Fatal(err)
	}

	if s != "ALTER TABLE bookingType RENAME COLUMN price TO customPrice" {
		t.Fatal(s)
	}
}

func TestModifyColumn(t *testing.T) {
	q, err := Parse("alter table foo modify bar varchar(6) null")
	if err != nil {
		t.Fatal(err)
	}

	s, _, err := toSQL(false, q, "", "mysql")
	if err != nil {
		t.Fatal(err)
	}

	if s != "ALTER TABLE foo MODIFY bar varchar(6) NULL" {
		t.Fatal(s)
	}
}

func TestAddUniqueConstraint(t *testing.T) {
	q, err := Parse("alter table foo add constraint c unique (col1, col2)")
	if err != nil {
		t.Fatal(err)
	}

	s, _, err := toSQL(false, q, "", "mysql")
	if err != nil {
		t.Fatal(err)
	}

	if s != "ALTER TABLE foo ADD CONSTRAINT c UNIQUE (col1, col2)" {
		t.Fatal(s)
	}
}

func TestAddFKConstraint(t *testing.T) {
	q, err := Parse("alter table foo add constraint c foreign key (jj) references bar(id) on delete cascade")
	if err != nil {
		t.Fatal(err)
	}

	s, _, err := toSQL(false, q, "", "mysql")
	if err != nil {
		t.Fatal(err)
	}

	if s != "ALTER TABLE foo ADD CONSTRAINT c FOREIGN KEY(jj) REFERENCES bar(id) ON DELETE CASCADE" {
		t.Fatal(s)
	}
}

func TestAddFKConstraintSetNull(t *testing.T) {
	q, err := Parse("alter table foo add constraint c foreign key (jj) references bar(id) on delete set null")
	if err != nil {
		t.Fatal(err)
	}

	s, _, err := toSQL(false, q, "", "mysql")
	if err != nil {
		t.Fatal(err)
	}

	if s != "ALTER TABLE foo ADD CONSTRAINT c FOREIGN KEY(jj) REFERENCES bar(id) ON DELETE SET NULL" {
		t.Fatal(s)
	}
}

func TestAddFKConstraintAll(t *testing.T) {
	q, err := Parse("alter table foo add constraint c foreign key (jj) references bar(id) on delete set null on update cascade")
	if err != nil {
		t.Fatal(err)
	}

	s, _, err := toSQL(false, q, "", "mysql")
	if err != nil {
		t.Fatal(err)
	}

	if s != "ALTER TABLE foo ADD CONSTRAINT c FOREIGN KEY(jj) REFERENCES bar(id) ON DELETE SET NULL ON UPDATE CASCADE" {
		t.Fatal(s)
	}
}

func TestDeleteCascade(t *testing.T) {
	q, err := Parse(`CREATE TABLE foo (bar int null, CONSTRAINT fk_system_noteAttachment_note FOREIGN KEY(note) REFERENCES system_note(id) ON DELETE CASCADE)`)
	if err != nil {
		t.Fatal(err)
	}

	s, _, err := toSQL(false, q, "", "")
	if err != nil {
		t.Fatal(err)
	}

	if !strings.Contains(s, "ON DELETE CASCADE") {
		t.Fatal(s)
	}
}

func TestDeleteSetNull(t *testing.T) {
	q, err := Parse(`CREATE TABLE foo (bar int null, CONSTRAINT fk_bar FOREIGN KEY(bar) REFERENCES fizz(id) ON DELETE SET NULL)`)
	if err != nil {
		t.Fatal(err)
	}

	s, _, err := toSQL(false, q, "", "")
	if err != nil {
		t.Fatal(err)
	}

	if !strings.Contains(s, "ON DELETE SET NULL") {
		t.Fatal(s)
	}
}

func TestDropDatabase(t *testing.T) {
	q, err := Parse("drop database foo")
	if err != nil {
		t.Fatal(err)
	}

	s, _, err := toSQL(false, q, "", "mysql")
	if err != nil {
		t.Fatal(err)
	}

	if s != "DROP DATABASE foo" {
		t.Fatal(s)
	}
}

func TestDropTable(t *testing.T) {
	q, err := Parse("drop table foo")
	if err != nil {
		t.Fatal(err)
	}

	s, _, err := toSQL(false, q, "", "mysql")
	if err != nil {
		t.Fatal(err)
	}

	if s != "DROP TABLE foo" {
		t.Fatal(s)
	}
}

func TestDropTable2(t *testing.T) {
	q, err := Parse("drop table foo.bar")
	if err != nil {
		t.Fatal(err)
	}

	s, _, err := toSQL(false, q, "", "mysql")
	if err != nil {
		t.Fatal(err)
	}

	if s != "DROP TABLE foo.bar" {
		t.Fatal(s)
	}
}

func TestShowTables(t *testing.T) {
	q, err := Parse("show tables")
	if err != nil {
		t.Fatal(err)
	}

	s, _, err := toSQL(false, q, "", "mysql")
	if err != nil {
		t.Fatal(err)
	}

	if s != "SHOW TABLES" {
		t.Fatal(s)
	}
}

func TestShowTables2(t *testing.T) {
	q, err := Parse("show tables from foo")
	if err != nil {
		t.Fatal(err)
	}

	s, _, err := toSQL(false, q, "", "mysql")
	if err != nil {
		t.Fatal(err)
	}

	if s != "SHOW TABLES FROM foo" {
		t.Fatal(s)
	}
}

func TestShowColumns(t *testing.T) {
	q, err := Parse("show columns from foo")
	if err != nil {
		t.Fatal(err)
	}

	s, _, err := toSQL(false, q, "", "mysql")
	if err != nil {
		t.Fatal(err)
	}

	if s != "SHOW COLUMNS FROM foo" {
		t.Fatal(s)
	}
}

func TestShowIndex(t *testing.T) {
	q, err := Parse("show index from foo")
	if err != nil {
		t.Fatal(err)
	}

	s, _, err := toSQL(false, q, "", "mysql")
	if err != nil {
		t.Fatal(err)
	}

	if s != "SHOW INDEX FROM foo" {
		t.Fatal(s)
	}
}

func TestShowProcesslist(t *testing.T) {
	q, err := Parse("show processlist")
	if err != nil {
		t.Fatal(err)
	}

	s, _, err := toSQL(false, q, "", "mysql")
	if err != nil {
		t.Fatal(err)
	}

	if s != "SHOW PROCESSLIST" {
		t.Fatal(s)
	}
}

func TestShowFullProcesslist(t *testing.T) {
	q, err := Parse("show full processlist")
	if err != nil {
		t.Fatal(err)
	}

	s, _, err := toSQL(false, q, "", "mysql")
	if err != nil {
		t.Fatal(err)
	}

	if s != "SHOW FULL PROCESSLIST" {
		t.Fatal(s)
	}
}

func TestShowProcesslistSQLite(t *testing.T) {
	q, err := Parse("show processlist")
	if err != nil {
		t.Fatal(err)
	}

	_, _, err = toSQL(false, q, "", "sqlite3")
	if err == nil {
		t.Fatal("Expected error for SHOW PROCESSLIST in SQLite")
	}
	
	if !strings.Contains(err.Error(), "SHOW PROCESSLIST is not supported in SQLite") {
		t.Fatal("Expected specific error message, got:", err.Error())
	}
}

func TestShowFullProcesslistSQLite(t *testing.T) {
	q, err := Parse("show full processlist")
	if err != nil {
		t.Fatal(err)
	}

	_, _, err = toSQL(false, q, "", "sqlite3")
	if err == nil {
		t.Fatal("Expected error for SHOW FULL PROCESSLIST in SQLite")
	}
	
	if !strings.Contains(err.Error(), "SHOW FULL PROCESSLIST is not supported in SQLite") {
		t.Fatal("Expected specific error message, got:", err.Error())
	}
}

func TestShowProcesslistCaseInsensitive(t *testing.T) {
	q, err := Parse("SHOW PROCESSLIST")
	if err != nil {
		t.Fatal(err)
	}

	s, _, err := toSQL(false, q, "", "mysql")
	if err != nil {
		t.Fatal(err)
	}

	if s != "SHOW PROCESSLIST" {
		t.Fatal(s)
	}
}

func TestShowFullProcesslistCaseInsensitive(t *testing.T) {
	q, err := Parse("SHOW FULL PROCESSLIST")
	if err != nil {
		t.Fatal(err)
	}

	s, _, err := toSQL(false, q, "", "mysql")
	if err != nil {
		t.Fatal(err)
	}

	if s != "SHOW FULL PROCESSLIST" {
		t.Fatal(s)
	}
}

func TestShowFullInvalidSyntax(t *testing.T) {
	_, err := Parse("show full tables")
	if err == nil {
		t.Fatal("Expected error for invalid syntax 'show full tables'")
	}
	
	if !strings.Contains(err.Error(), "Expected 'processlist' after 'full'") {
		t.Fatal("Expected specific error message, got:", err.Error())
	}
}

func TestSetInnodbLockWaitTimeout(t *testing.T) {
	q, err := Parse("SET innodb_lock_wait_timeout = 5")
	if err != nil {
		t.Fatal(err)
	}

	s, _, err := toSQL(false, q, "", "mysql")
	if err != nil {
		t.Fatal(err)
	}

	if s != "SET innodb_lock_wait_timeout = 5" {
		t.Fatal(s)
	}
}

func TestSetStringValue(t *testing.T) {
	q, err := Parse("SET sql_mode = 'STRICT_TRANS_TABLES'")
	if err != nil {
		t.Fatal(err)
	}

	s, _, err := toSQL(false, q, "", "mysql")
	if err != nil {
		t.Fatal(err)
	}

	if s != `SET sql_mode = "STRICT_TRANS_TABLES"` {
		t.Fatal(s)
	}
}

func TestSetVariable(t *testing.T) {
	q, err := Parse("SET @user_var = 100")
	if err != nil {
		t.Fatal(err)
	}

	s, _, err := toSQL(false, q, "", "mysql")
	if err != nil {
		t.Fatal(err)
	}

	if s != "SET @user_var = 100" {
		t.Fatal(s)
	}
}

func TestSetSQLiteError(t *testing.T) {
	q, err := Parse("SET innodb_lock_wait_timeout = 5")
	if err != nil {
		t.Fatal(err)
	}

	_, _, err = toSQL(false, q, "", "sqlite3")
	if err == nil {
		t.Fatal("Expected error for SET in SQLite")
	}
	
	if !strings.Contains(err.Error(), "SET innodb_lock_wait_timeout is not supported in SQLite") {
		t.Fatal("Expected specific error message, got:", err.Error())
	}
}

func TestSetCaseInsensitive(t *testing.T) {
	q, err := Parse("set INNODB_LOCK_WAIT_TIMEOUT = 10")
	if err != nil {
		t.Fatal(err)
	}

	s, _, err := toSQL(false, q, "", "mysql")
	if err != nil {
		t.Fatal(err)
	}

	if s != "SET INNODB_LOCK_WAIT_TIMEOUT = 10" {
		t.Fatal(s)
	}
}

func TestCreateIndex(t *testing.T) {
	q, err := Parse("CREATE INDEX idx_sale_model_id_status_link_id ON foo.sale (fkModel, fkId)")
	if err != nil {
		t.Fatal(err)
	}

	s, _, err := toSQL(false, q, "", "mysql")
	if err != nil {
		t.Fatal(err)
	}

	if s != "CREATE INDEX idx_sale_model_id_status_link_id ON foo.sale (fkModel, fkId)" {
		t.Fatal(s)
	}
}

func TestDropIndex(t *testing.T) {
	q, err := Parse("alter table foo drop index bar")
	if err != nil {
		t.Fatal(err)
	}

	s, _, err := toSQL(false, q, "", "mysql")
	if err != nil {
		t.Fatal(err)
	}

	if s != "ALTER TABLE foo DROP INDEX bar" {
		t.Fatal(s)
	}
}

func TestParseCreateDatabaseMysql(t *testing.T) {
	q, err := Parse("create database if not exists foo")
	if err != nil {
		t.Fatal(err)
	}

	s, _, err := toSQL(false, q, "", "mysql")
	if err != nil {
		t.Fatal(err)
	}

	if s != "CREATE DATABASE IF NOT EXISTS foo" {
		t.Fatal(s)
	}
}

func TestAlterAutoIncrementMysql(t *testing.T) {
	q, err := Parse("alter table foo AUTO_INCREMENT=1001")
	if err != nil {
		t.Fatal(err)
	}

	s, _, err := toSQL(false, q, "", "mysql")
	if err != nil {
		t.Fatal(err)
	}

	if s != "ALTER TABLE foo AUTO_INCREMENT=1001" {
		t.Fatal(s)
	}
}

func TestParseCreateMysql(t *testing.T) {
	q, err := Parse("create table if not exists cars (id key, name varchar(10))")
	if err != nil {
		t.Fatal(err)
	}

	s, _, err := toSQL(false, q, "", "mysql")
	if err != nil {
		t.Fatal(err)
	}

	if s != "CREATE TABLE IF NOT EXISTS cars ("+
		"id int UNSIGNED AUTO_INCREMENT NOT NULL, "+
		"name varchar(10) NOT NULL, "+
		"PRIMARY KEY(id))"+
		" ENGINE=InnoDb"+
		" DEFAULT CHARACTER SET = utf8"+
		" DEFAULT COLLATE = utf8_general_ci" {
		t.Fatal(s)
	}
}

func TestParseCreateKeyNotNullMysql(t *testing.T) {
	q, err := Parse("CREATE TABLE IF NOT EXISTS profile (id key not null)")
	if err != nil {
		t.Fatal(err)
	}

	s, _, err := toSQL(false, q, "", "mysql")
	if err != nil {
		t.Fatal(err)
	}

	if s != "CREATE TABLE IF NOT EXISTS profile ("+
		"id int UNSIGNED AUTO_INCREMENT NOT NULL, "+
		"PRIMARY KEY(id))"+
		" ENGINE=InnoDb"+
		" DEFAULT CHARACTER SET = utf8"+
		" DEFAULT COLLATE = utf8_general_ci" {
		t.Fatal(s)
	}
}

func TestGroupReorder(t *testing.T) {
	q, err := Parse("ALTER TABLE foo CHANGE rule rule int unsigned not null AFTER group")
	if err != nil {
		t.Fatal(err)
	}

	s, _, err := toSQL(false, q, "", "")
	if err != nil {
		t.Fatal(err)
	}

	if s != `ALTER TABLE foo CHANGE rule rule int UNSIGNED NOT NULL AFTER group` {
		t.Fatal(s)
	}
}

func TestAddIndex(t *testing.T) {
	q, err := Parse("alter table foo add index idx_name (col1, col2)")
	if err != nil {
		t.Fatal(err)
	}

	s, _, err := toSQL(false, q, "", "mysql")
	if err != nil {
		t.Fatal(err)
	}

	if s != "ALTER TABLE foo ADD INDEX idx_name (col1, col2)" {
		t.Fatal(s)
	}
}

func TestAddKey(t *testing.T) {
	q, err := Parse("alter table foo add key (col1)")
	if err != nil {
		t.Fatal(err)
	}

	s, _, err := toSQL(false, q, "", "mysql")
	if err != nil {
		t.Fatal(err)
	}

	if s != "ALTER TABLE foo ADD INDEX (col1)" {
		t.Fatal(s)
	}
}

func TestAddUniqueIndex(t *testing.T) {
	q, err := Parse("alter table foo add unique index idx_unique (email)")
	if err != nil {
		t.Fatal(err)
	}

	s, _, err := toSQL(false, q, "", "mysql")
	if err != nil {
		t.Fatal(err)
	}

	if s != "ALTER TABLE foo ADD UNIQUE INDEX idx_unique (email)" {
		t.Fatal(s)
	}
}

func TestAddUniqueKey(t *testing.T) {
	q, err := Parse("alter table foo add unique key (email)")
	if err != nil {
		t.Fatal(err)
	}

	s, _, err := toSQL(false, q, "", "mysql")
	if err != nil {
		t.Fatal(err)
	}

	if s != "ALTER TABLE foo ADD UNIQUE INDEX (email)" {
		t.Fatal(s)
	}
}

func TestAddPrimaryKey(t *testing.T) {
	q, err := Parse("alter table foo add primary key (id)")
	if err != nil {
		t.Fatal(err)
	}

	s, _, err := toSQL(false, q, "", "mysql")
	if err != nil {
		t.Fatal(err)
	}

	if s != "ALTER TABLE foo ADD CONSTRAINT PRIMARY PRIMARY (id)" {
		t.Fatal(s)
	}
}

func TestDropPrimaryKey(t *testing.T) {
	q, err := Parse("alter table foo drop primary key")
	if err != nil {
		t.Fatal(err)
	}

	s, _, err := toSQL(false, q, "", "mysql")
	if err != nil {
		t.Fatal(err)
	}

	if s != "ALTER TABLE foo DROP PRIMARY KEY" {
		t.Fatal(s)
	}
}

func TestCreateUniqueIndex(t *testing.T) {
	q, err := Parse("create unique index idx_email on users (email)")
	if err != nil {
		t.Fatal(err)
	}

	s, _, err := toSQL(false, q, "", "mysql")
	if err != nil {
		t.Fatal(err)
	}

	if s != "CREATE UNIQUE INDEX idx_email ON users (email)" {
		t.Fatal(s)
	}
}

func TestDropIndexStandalone(t *testing.T) {
	q, err := Parse("drop index idx_name")
	if err != nil {
		t.Fatal(err)
	}

	s, _, err := toSQL(false, q, "", "mysql")
	if err != nil {
		t.Fatal(err)
	}

	if s != "DROP INDEX idx_name" {
		t.Fatal(s)
	}
}

func TestDropIndexWithTable(t *testing.T) {
	q, err := Parse("drop index idx_name on users")
	if err != nil {
		t.Fatal(err)
	}

	s, _, err := toSQL(false, q, "", "mysql")
	if err != nil {
		t.Fatal(err)
	}

	if s != "DROP INDEX idx_name ON users" {
		t.Fatal(s)
	}
}

func TestDropIndexSQLite(t *testing.T) {
	q, err := Parse("drop index idx_name")
	if err != nil {
		t.Fatal(err)
	}

	s, _, err := toSQL(false, q, "", "sqlite3")
	if err != nil {
		t.Fatal(err)
	}

	if s != "DROP INDEX idx_name" {
		t.Fatal(s)
	}
}

func TestKeyShorthandVsFullSyntax(t *testing.T) {
	// Test 1: Current shorthand 'key' syntax
	q1, err := Parse("CREATE TABLE test (id key, name varchar(50))")
	if err != nil {
		t.Fatalf("Error parsing key shorthand: %v", err)
	}

	// Test 2: Full MySQL syntax
	q2, err := Parse("CREATE TABLE test (id int unsigned auto_increment not null primary key, name varchar(50))")
	if err != nil {
		t.Fatalf("Error parsing full MySQL syntax: %v", err)
	}

	// Test 3: SQLite syntax
	q3, err := Parse("CREATE TABLE test (id integer primary key autoincrement, name varchar(50))")
	if err != nil {
		t.Fatalf("Error parsing SQLite syntax: %v", err)
	}

	// Test 4: Alternative MySQL order
	q4, err := Parse("CREATE TABLE test (id int not null auto_increment primary key, name varchar(50))")
	if err != nil {
		t.Fatalf("Error parsing alternative MySQL syntax: %v", err)
	}

	// Test 5: Different order
	q5, err := Parse("CREATE TABLE test (id int primary key auto_increment not null, name varchar(50))")
	if err != nil {
		t.Fatalf("Error parsing different order syntax: %v", err)
	}

	// Verify all syntaxes produce columns with the same key properties
	checkKeyColumn := func(query Query, testName string) {
		createQuery, ok := query.(*CreateTableQuery)
		if !ok {
			t.Fatalf("%s: Expected CreateTableQuery, got %T", testName, query)
		}
		
		if len(createQuery.Columns) < 1 {
			t.Fatalf("%s: Expected at least 1 column", testName)
		}
		
		idCol := createQuery.Columns[0]
		if idCol.Name != "id" {
			t.Fatalf("%s: Expected column name 'id', got '%s'", testName, idCol.Name)
		}
		
		if !idCol.Key {
			t.Fatalf("%s: Expected Key=true", testName)
		}
		
		if !idCol.AutoIncrement {
			t.Fatalf("%s: Expected AutoIncrement=true", testName)
		}
	}

	checkKeyColumn(q1, "Shorthand 'key'")
	checkKeyColumn(q2, "Full MySQL")
	checkKeyColumn(q3, "SQLite")
	checkKeyColumn(q4, "Alternative MySQL order")
	checkKeyColumn(q5, "Different order")

	// Verify the shorthand produces the expected output
	s1, _, err := toSQL(false, q1, "", "mysql")
	if err != nil {
		t.Fatal(err)
	}

	expectedMySQL := "CREATE TABLE test (" +
		"id int UNSIGNED AUTO_INCREMENT NOT NULL, " +
		"name varchar(50) NOT NULL, " +
		"PRIMARY KEY(id))" +
		" ENGINE=InnoDb" +
		" DEFAULT CHARACTER SET = utf8" +
		" DEFAULT COLLATE = utf8_general_ci"

	if s1 != expectedMySQL {
		t.Fatalf("Expected: %s\nGot: %s", expectedMySQL, s1)
	}
}

func TestDropForeignKeyIfExists(t *testing.T) {
	q, err := Parse("ALTER TABLE profileField DROP FOREIGN KEY IF EXISTS fk_profileField_profile")
	if err != nil {
		t.Fatal(err)
	}

	s, _, err := toSQL(false, q, "", "mysql")
	if err != nil {
		t.Fatal(err)
	}

	if s != "ALTER TABLE profileField DROP FOREIGN KEY IF EXISTS fk_profileField_profile" {
		t.Fatal(s)
	}
}

func TestDropConstraintIfExists(t *testing.T) {
	q, err := Parse("ALTER TABLE foo DROP CONSTRAINT IF EXISTS c_unique")
	if err != nil {
		t.Fatal(err)
	}

	s, _, err := toSQL(false, q, "", "mysql")
	if err != nil {
		t.Fatal(err)
	}

	if s != "ALTER TABLE foo DROP CONSTRAINT IF EXISTS c_unique" {
		t.Fatal(s)
	}
}

func TestDropIndexIfExists(t *testing.T) {
	q, err := Parse("ALTER TABLE foo DROP INDEX IF EXISTS idx_name")
	if err != nil {
		t.Fatal(err)
	}

	s, _, err := toSQL(false, q, "", "mysql")
	if err != nil {
		t.Fatal(err)
	}

	if s != "ALTER TABLE foo DROP INDEX IF EXISTS idx_name" {
		t.Fatal(s)
	}
}
