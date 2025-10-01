package squirrel

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestInsertBuilderToSql(t *testing.T) {
	b := Insert("").
		Prefix("WITH prefix AS ?", 0).
		Into("a").
		Options("DELAYED", "IGNORE").
		Columns("b", "c").
		Values(1, 2).
		Values(3, Expr("? + 1", 4)).
		Suffix("RETURNING ?", 5)

	sql, args, err := b.ToSql()
	assert.NoError(t, err)

	expectedSQL :=
		"WITH prefix AS ? " +
			"INSERT DELAYED IGNORE INTO a (b,c) VALUES (?,?),(?,? + 1) " +
			"RETURNING ?"
	assert.Equal(t, expectedSQL, sql)

	expectedArgs := []interface{}{0, 1, 2, 3, 4, 5}
	assert.Equal(t, expectedArgs, args)
}

func TestInsertBuilderToSqlErr(t *testing.T) {
	_, _, err := Insert("").Values(1).ToSql()
	assert.Error(t, err)

	_, _, err = Insert("x").ToSql()
	assert.Error(t, err)
}

func TestInsertBuilderMustSql(t *testing.T) {
	defer func() {
		if r := recover(); r == nil {
			t.Errorf("TestInsertBuilderMustSql should have panicked!")
		}
	}()
	Insert("").MustSql()
}

func TestInsertBuilderPlaceholders(t *testing.T) {
	b := Insert("test").Values(1, 2)

	sql, _, _ := b.PlaceholderFormat(Question).ToSql()
	assert.Equal(t, "INSERT INTO test VALUES (?,?)", sql)

	sql, _, _ = b.PlaceholderFormat(Dollar).ToSql()
	assert.Equal(t, "INSERT INTO test VALUES ($1,$2)", sql)
}

func TestInsertBuilderRunners(t *testing.T) {
	db := &DBStub{}
	b := Insert("test").Values(1).RunWith(db)

	expectedSQL := "INSERT INTO test VALUES (?)"

	b.Exec()
	assert.Equal(t, expectedSQL, db.LastExecSql)
}

func TestInsertBuilderNoRunner(t *testing.T) {
	b := Insert("test").Values(1)

	_, err := b.Exec()
	assert.Equal(t, RunnerNotSet, err)
}

func TestInsertBuilderSetMap(t *testing.T) {
	b := Insert("table").SetMap(Eq{"field1": 1, "field2": 2, "field3": 3})

	sql, args, err := b.ToSql()
	assert.NoError(t, err)

	expectedSQL := "INSERT INTO table (field1,field2,field3) VALUES (?,?,?)"
	assert.Equal(t, expectedSQL, sql)

	expectedArgs := []interface{}{1, 2, 3}
	assert.Equal(t, expectedArgs, args)
}

func TestInsertBuilderSelect(t *testing.T) {
	sb := Select("field1").From("table1").Where(Eq{"field1": 1})
	ib := Insert("table2").Columns("field1").Select(sb)

	sql, args, err := ib.ToSql()
	assert.NoError(t, err)

	expectedSQL := "INSERT INTO table2 (field1) SELECT field1 FROM table1 WHERE field1 = ?"
	assert.Equal(t, expectedSQL, sql)

	expectedArgs := []interface{}{1}
	assert.Equal(t, expectedArgs, args)
}

func TestInsertBuilderReplace(t *testing.T) {
	b := Replace("table").Values(1)

	expectedSQL := "REPLACE INTO table VALUES (?)"

	sql, _, err := b.ToSql()
	assert.NoError(t, err)

	assert.Equal(t, expectedSQL, sql)
}

func TestInsertBuilderValuesFromStruct(t *testing.T) {
	type User struct {
		ID    int    `db:"id"`
		Name  string `db:"name"`
		Email string `db:"email"`
		Age   int    `db:"age"`
	}

	user := User{
		ID:    1,
		Name:  "John Doe",
		Email: "john@example.com",
		Age:   30,
	}

	b := Insert("users").Columns("id", "name", "email", "age").ValuesFromStruct(user)

	sql, args, err := b.ToSql()
	assert.NoError(t, err)

	expectedSQL := "INSERT INTO users (id,name,email,age) VALUES (?,?,?,?)"
	assert.Equal(t, expectedSQL, sql)

	expectedArgs := []interface{}{1, "John Doe", "john@example.com", 30}
	assert.Equal(t, expectedArgs, args)
}

func TestInsertBuilderValuesFromStructWithPointer(t *testing.T) {
	type User struct {
		ID    int    `db:"id"`
		Name  string `db:"name"`
		Email string `db:"email"`
	}

	user := &User{
		ID:    2,
		Name:  "Jane Doe",
		Email: "jane@example.com",
	}

	b := Insert("users").Columns("id", "name", "email").ValuesFromStruct(user)

	sql, args, err := b.ToSql()
	assert.NoError(t, err)

	expectedSQL := "INSERT INTO users (id,name,email) VALUES (?,?,?)"
	assert.Equal(t, expectedSQL, sql)

	expectedArgs := []interface{}{2, "Jane Doe", "jane@example.com"}
	assert.Equal(t, expectedArgs, args)
}

func TestInsertBuilderValuesFromStructWithMissingFields(t *testing.T) {
	type User struct {
		ID   int    `db:"id"`
		Name string `db:"name"`
	}

	user := User{
		ID:   3,
		Name: "Bob Smith",
	}

	// Include a column that doesn't exist in the struct
	b := Insert("users").Columns("id", "name", "email", "age").ValuesFromStruct(user)

	sql, args, err := b.ToSql()
	assert.NoError(t, err)

	expectedSQL := "INSERT INTO users (id,name,email,age) VALUES (?,?,?,?)"
	assert.Equal(t, expectedSQL, sql)

	// Missing fields should be nil
	expectedArgs := []interface{}{3, "Bob Smith", nil, nil}
	assert.Equal(t, expectedArgs, args)
}

func TestInsertBuilderValuesFromStructWithSkippedFields(t *testing.T) {
	type User struct {
		ID       int    `db:"id"`
		Name     string `db:"name"`
		Password string `db:"-"` // Skip this field
		Internal string // No db tag, use field name
	}

	user := User{
		ID:       4,
		Name:     "Alice Johnson",
		Password: "secret123",
		Internal: "internal_value",
	}

	b := Insert("users").Columns("id", "name", "internal").ValuesFromStruct(user)

	sql, args, err := b.ToSql()
	assert.NoError(t, err)

	expectedSQL := "INSERT INTO users (id,name,internal) VALUES (?,?,?)"
	assert.Equal(t, expectedSQL, sql)

	// Password should be skipped due to db:"-", Internal should use field name
	expectedArgs := []interface{}{4, "Alice Johnson", "internal_value"}
	assert.Equal(t, expectedArgs, args)
}

func TestInsertBuilderValuesFromStructWithNoDbTags(t *testing.T) {
	type User struct {
		ID    int
		Name  string
		Email string
	}

	user := User{
		ID:    5,
		Name:  "Charlie Brown",
		Email: "charlie@example.com",
	}

	// Use field names as column names when no db tags are present
	b := Insert("users").Columns("id", "name", "email").ValuesFromStruct(user)

	sql, args, err := b.ToSql()
	assert.NoError(t, err)

	expectedSQL := "INSERT INTO users (id,name,email) VALUES (?,?,?)"
	assert.Equal(t, expectedSQL, sql)

	expectedArgs := []interface{}{5, "Charlie Brown", "charlie@example.com"}
	assert.Equal(t, expectedArgs, args)
}

func TestInsertBuilderValuesFromStructWithDifferentColumnOrder(t *testing.T) {
	type User struct {
		ID    int    `db:"id"`
		Name  string `db:"name"`
		Email string `db:"email"`
		Age   int    `db:"age"`
	}

	user := User{
		ID:    6,
		Name:  "David Wilson",
		Email: "david@example.com",
		Age:   25,
	}

	// Use different column order than struct field order
	b := Insert("users").Columns("email", "age", "name", "id").ValuesFromStruct(user)

	sql, args, err := b.ToSql()
	assert.NoError(t, err)

	expectedSQL := "INSERT INTO users (email,age,name,id) VALUES (?,?,?,?)"
	assert.Equal(t, expectedSQL, sql)

	// Values should be in the same order as columns
	expectedArgs := []interface{}{"david@example.com", 25, "David Wilson", 6}
	assert.Equal(t, expectedArgs, args)
}

func TestInsertBuilderValuesFromStructMultipleValues(t *testing.T) {
	type User struct {
		ID   int    `db:"id"`
		Name string `db:"name"`
	}

	user1 := User{ID: 7, Name: "User One"}
	user2 := User{ID: 8, Name: "User Two"}

	b := Insert("users").
		Columns("id", "name").
		ValuesFromStruct(user1).
		ValuesFromStruct(user2)

	sql, args, err := b.ToSql()
	assert.NoError(t, err)

	expectedSQL := "INSERT INTO users (id,name) VALUES (?,?),(?,?)"
	assert.Equal(t, expectedSQL, sql)

	expectedArgs := []interface{}{7, "User One", 8, "User Two"}
	assert.Equal(t, expectedArgs, args)
}

func TestInsertBuilderValuesFromStructWithNilPointer(t *testing.T) {
	type User struct {
		ID   int    `db:"id"`
		Name string `db:"name"`
	}

	var user *User = nil

	defer func() {
		if r := recover(); r == nil {
			t.Errorf("ValuesFromStruct with nil pointer should have panicked")
		}
	}()

	Insert("users").Columns("id", "name").ValuesFromStruct(user)
}

func TestInsertBuilderValuesFromStructWithNonStruct(t *testing.T) {
	defer func() {
		if r := recover(); r == nil {
			t.Errorf("ValuesFromStruct with non-struct should have panicked")
		}
	}()

	Insert("users").Columns("id", "name").ValuesFromStruct("not a struct")
}

func TestInsertBuilderValuesFromStructWithoutColumns(t *testing.T) {
	type User struct {
		ID   int    `db:"id"`
		Name string `db:"name"`
	}

	user := User{ID: 9, Name: "Test User"}

	defer func() {
		if r := recover(); r == nil {
			t.Errorf("ValuesFromStruct without columns should have panicked")
		}
	}()

	Insert("users").ValuesFromStruct(user)
}

func TestInsertBuilderValuesFromStructWithPostgresPlaceholders(t *testing.T) {
	type User struct {
		ID    int    `db:"id"`
		Name  string `db:"name"`
		Email string `db:"email"`
	}

	user := User{
		ID:    10,
		Name:  "Postgres User",
		Email: "postgres@example.com",
	}

	b := Insert("users").
		Columns("id", "name", "email").
		ValuesFromStruct(user).
		PlaceholderFormat(Dollar)

	sql, args, err := b.ToSql()
	assert.NoError(t, err)

	expectedSQL := "INSERT INTO users (id,name,email) VALUES ($1,$2,$3)"
	assert.Equal(t, expectedSQL, sql)

	expectedArgs := []interface{}{10, "Postgres User", "postgres@example.com"}
	assert.Equal(t, expectedArgs, args)
}

func TestInsertBuilderValuesFromStructWithComplexTypes(t *testing.T) {
	type User struct {
		ID       int     `db:"id"`
		Name     string  `db:"name"`
		Active   bool    `db:"active"`
		Score    float64 `db:"score"`
		Data     []byte  `db:"data"`
		Metadata *string `db:"metadata"`
	}

	metadata := "test metadata"
	user := User{
		ID:       11,
		Name:     "Complex User",
		Active:   true,
		Score:    95.5,
		Data:     []byte("binary data"),
		Metadata: &metadata,
	}

	b := Insert("users").
		Columns("id", "name", "active", "score", "data", "metadata").
		ValuesFromStruct(user)

	sql, args, err := b.ToSql()
	assert.NoError(t, err)

	expectedSQL := "INSERT INTO users (id,name,active,score,data,metadata) VALUES (?,?,?,?,?,?)"
	assert.Equal(t, expectedSQL, sql)

	expectedArgs := []interface{}{11, "Complex User", true, 95.5, []byte("binary data"), &metadata}
	assert.Equal(t, expectedArgs, args)
}
