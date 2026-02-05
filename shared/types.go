package shared

type PrepareResult int
type ExecuteResult int
type StatementType int
type MetaCommandResult int

type Row struct {
	Id       uint32
	Username [COLUMN_USERNAME_SIZE]byte
	Email    [COLUMN_EMAIL_SIZE]byte
}

type Statement struct {
	Type        StatementType
	RowToInsert Row
}

type Table struct {
	NumRows uint32
	Pages   [TABLE_MAX_PAGES][]byte
}

type InputBuffer struct {
	Buffer       string
	BufferLength int
}
