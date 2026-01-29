package main

import (
	"bufio"
	"encoding/binary"
	"fmt"
	"os"
	"strings"
)

type PrepareResult int
type ExecuteResult int
type StatementType int
type MetaCommandResult int

const (
	PREPARE_SUCCESS PrepareResult = iota
	PREPARE_SYNTAX_ERROR
	PREPARE_UNRECOGNIZED_STATEMENT
)

const (
	EXECUTE_SUCCESS ExecuteResult = iota
	EXECUTE_TABLE_FULL
)

const (
	META_COMMAND_SUCCESS MetaCommandResult = iota
	META_COMMAND_UNRECOGNIZED_COMMAND
)

const (
	STATEMENT_INSERT StatementType = iota
	STATEMENT_SELECT
)

const (
	COLUMN_USERNAME_SIZE = 32
	COLUMN_EMAIL_SIZE    = 255
)

type Row struct {
	Id       uint32
	Username [COLUMN_USERNAME_SIZE]byte
	Email    [COLUMN_EMAIL_SIZE]byte
}

type Statement struct {
	Type        StatementType
	RowToInsert Row
}

const (
	ID_SIZE         = 4
	USERNAME_SIZE   = 32
	EMAIL_SIZE      = 255
	ROW_SIZE        = ID_SIZE + USERNAME_SIZE + EMAIL_SIZE
	ID_OFFSET       = 0
	USERNAME_OFFSET = ID_OFFSET + ID_SIZE
	EMAIL_OFFSET    = USERNAME_OFFSET + USERNAME_SIZE
)

const (
	PAGE_SIZE       = 4096
	TABLE_MAX_PAGES = 100
)

var (
	ROWS_PER_PAGE  = PAGE_SIZE / ROW_SIZE
	TABLE_MAX_ROWS = ROWS_PER_PAGE * TABLE_MAX_PAGES
)

type Table struct {
	NumRows uint32
	Pages   [TABLE_MAX_PAGES][]byte
}

func PrintRow(row *Row) {
	fmt.Printf("(%d, %s, %s)\n", row.Id, stringToString(row.Username[:]), stringToString(row.Email[:]))
}

func stringToString(b []byte) string {
	return strings.TrimRight(string(b), "\x00")
}

func SerializeRow(source *Row, destination []byte) {
	binary.LittleEndian.PutUint32(destination[ID_OFFSET:], source.Id)
	copy(destination[USERNAME_OFFSET:], source.Username[:])
	copy(destination[EMAIL_OFFSET:], source.Email[:])
}

func DeserializeRow(source []byte, destination *Row) {
	destination.Id = binary.LittleEndian.Uint32(source[ID_OFFSET:])
	copy(destination.Username[:], source[USERNAME_OFFSET:USERNAME_OFFSET+USERNAME_SIZE])
	copy(destination.Email[:], source[EMAIL_OFFSET:EMAIL_OFFSET+EMAIL_SIZE])
}

func RowSlot(table *Table, rowNum uint32) []byte {
	pageNum := rowNum / uint32(ROWS_PER_PAGE)
	page := table.Pages[pageNum]

	if page == nil {
		page = make([]byte, PAGE_SIZE)
		table.Pages[pageNum] = page
	}

	rowOffset := rowNum % uint32(ROWS_PER_PAGE)
	byteOffset := rowOffset * uint32(ROW_SIZE)

	return page[byteOffset : byteOffset+uint32(ROW_SIZE)]
}

func NewTable() *Table {
	table := &Table{
		NumRows: 0,
	}
	for i := range TABLE_MAX_PAGES {
		table.Pages[i] = nil
	}
	return table
}

type InputBuffer struct {
	Buffer       string
	BufferLength int
}

func NewInputBuffer() *InputBuffer {
	return &InputBuffer{
		Buffer:       "",
		BufferLength: 0,
	}
}

func PrintPrompt() {
	fmt.Print("db > ")
}

func ReadInput(scanner *bufio.Scanner, inputBuffer *InputBuffer) {
	if scanner.Scan() {
		inputBuffer.Buffer = scanner.Text()
		inputBuffer.BufferLength = len(inputBuffer.Buffer)
	}
}

func CloseInputBuffer(inputBuffer *InputBuffer) {
	inputBuffer.Buffer = ""
	inputBuffer.BufferLength = 0
}

func DoMetaCommand(inputBuffer *InputBuffer, table *Table) MetaCommandResult {
	if inputBuffer.Buffer == ".exit" {
		CloseInputBuffer(inputBuffer)
		table.Pages = [TABLE_MAX_PAGES][]byte{}
		os.Exit(0)
		return META_COMMAND_SUCCESS
	}
	return META_COMMAND_UNRECOGNIZED_COMMAND
}

func PrepareStatement(inputBuffer *InputBuffer, statement *Statement) PrepareResult {
	if strings.HasPrefix(inputBuffer.Buffer, "insert") {
		statement.Type = STATEMENT_INSERT
		var id int
		var username, email string
		argsAssigned, err := fmt.Sscanf(inputBuffer.Buffer, "insert %d %s %s", &id, &username, &email)
		if err != nil {
			return PREPARE_SYNTAX_ERROR
		}
		if argsAssigned < 3 {
			return PREPARE_SYNTAX_ERROR
		}
		statement.RowToInsert.Id = uint32(id)
		copy(statement.RowToInsert.Username[:], username)
		copy(statement.RowToInsert.Email[:], email)
		return PREPARE_SUCCESS
	}
	if inputBuffer.Buffer == "select" {
		statement.Type = STATEMENT_SELECT
		return PREPARE_SUCCESS
	}
	return PREPARE_UNRECOGNIZED_STATEMENT
}

func ExecuteInsert(statement *Statement, table *Table) ExecuteResult {
	if table.NumRows >= uint32(TABLE_MAX_ROWS) {
		return EXECUTE_TABLE_FULL
	}

	rowToInsert := &statement.RowToInsert
	slot := RowSlot(table, table.NumRows)
	SerializeRow(rowToInsert, slot)
	table.NumRows += 1

	return EXECUTE_SUCCESS
}

func ExecuteSelect(statement *Statement, table *Table) ExecuteResult {
	var row Row
	for i := uint32(0); i < table.NumRows; i++ {
		slot := RowSlot(table, i)
		DeserializeRow(slot, &row)
		PrintRow(&row)
	}
	return EXECUTE_SUCCESS
}

func ExecuteStatement(statement *Statement, table *Table) ExecuteResult {
	switch statement.Type {
	case STATEMENT_INSERT:
		return ExecuteInsert(statement, table)
	case STATEMENT_SELECT:
		return ExecuteSelect(statement, table)
	}
	return EXECUTE_SUCCESS
}

func main() {
	table := NewTable()
	inputBuffer := NewInputBuffer()
	scanner := bufio.NewScanner(os.Stdin)

	for {
		PrintPrompt()
		ReadInput(scanner, inputBuffer)

		if inputBuffer.Buffer[0] == '.' {
			switch DoMetaCommand(inputBuffer, table) {
			case META_COMMAND_SUCCESS:
				continue
			case META_COMMAND_UNRECOGNIZED_COMMAND:
				fmt.Printf("Unrecognized command '%s'\n", inputBuffer.Buffer)
				continue
			}
		}

		var statement Statement
		switch PrepareStatement(inputBuffer, &statement) {
		case PREPARE_SUCCESS:
		case PREPARE_SYNTAX_ERROR:
			fmt.Println("Syntax error. Could not parse statement.")
			continue
		case PREPARE_UNRECOGNIZED_STATEMENT:
			fmt.Printf("Unrecognized keyword at start of '%s'.\n", inputBuffer.Buffer)
			continue
		}

		switch ExecuteStatement(&statement, table) {
		case EXECUTE_SUCCESS:
			fmt.Println("Executed.")
		case EXECUTE_TABLE_FULL:
			fmt.Println("Error: Table full.")
		}
	}
}
