package main

import (
	"bufio"
	"encoding/binary"
	"fmt"
	"io"
	"os"
	"unsafe"
)

type PrepareResult string
type StatementType string
type MetaCommandResult string

const (
	META_COMMAND_SUCCESS              MetaCommandResult = "success"
	META_COMMAND_UNRECOGNIZED_COMMAND MetaCommandResult = "command unrecognized"
)

const (
	PREPARE_SUCCESS                PrepareResult = "success"
	PREPARE_SYNTAX_ERROR           PrepareResult = "syntax error"
	PREPARE_UNRECOGNIZED_STATEMENT PrepareResult = "statement unrecognized"
)

const (
	STATEMENT_INSERT StatementType = "insert"
	STATEMENT_SELECT StatementType = "select"
)

func DoMetaCommand(scanner *bufio.Scanner) MetaCommandResult {
	input := scanner.Text()

	switch input {
	case ".exit":
		os.Exit(1)
		return META_COMMAND_SUCCESS
	default:
		return META_COMMAND_UNRECOGNIZED_COMMAND
	}
}

const (
	COLUMN_USERNAME = 32
	COLUMN_EMAIL    = 255
)

type Statement struct {
	statement   StatementType
	rowToInsert User
}

type User struct {
	Id       uint32
	Username [32]byte
	Email    [255]byte
}

var (
	ID_SIZE       = unsafe.Sizeof(User{}.Id)
	USERNAME_SIZE = unsafe.Sizeof(User{}.Username)
	EMAIL_SIZE    = unsafe.Sizeof(User{}.Email)

	ROW_SIZE = ID_SIZE + USERNAME_SIZE + EMAIL_SIZE

	ID_OFFSET       uintptr = 0
	USERNAME_OFFSET         = ID_OFFSET + ID_SIZE
	EMAIL_OFFSET            = USERNAME_OFFSET + USERNAME_SIZE
)

const (
	TABLE_MAX_PAGES = 100
)

var (
	PAGE_SIZE      uint32 = 4096 // 4kB, same as 1 page used by most operating systems
	ROWS_PER_PAGE  uint32 = PAGE_SIZE / uint32(ROW_SIZE)
	TABLE_MAX_ROWS uint32 = ROWS_PER_PAGE * uint32(TABLE_MAX_PAGES)
)

type Table struct {
	numRows uint32
	pages   [TABLE_MAX_PAGES][]byte
}

func RowSlot(table *Table, rowNum uint32) []byte {
	pageNum := rowNum / ROWS_PER_PAGE
	page := table.pages[pageNum]

	if page == nil {
		page = make([]byte, PAGE_SIZE)
		table.pages[pageNum] = page
	}

	rowOffset := rowNum % ROWS_PER_PAGE
	byteOffset := rowOffset * uint32(ROW_SIZE)

	return page[byteOffset:]
}

func SerializeRow(user *User, dest []byte) {
	binary.LittleEndian.PutUint32(dest[ID_OFFSET:ID_OFFSET+ID_SIZE], user.Id)
	copy(dest[USERNAME_OFFSET:EMAIL_OFFSET], user.Username[:])
	copy(dest[EMAIL_OFFSET:EMAIL_OFFSET+EMAIL_SIZE], user.Email[:])
}

func DeserializeRow(src []byte, user *User) {
	user.Id = binary.LittleEndian.Uint32(src[ID_OFFSET : ID_OFFSET+ID_SIZE])
	copy(user.Username[:], src[USERNAME_OFFSET:EMAIL_OFFSET])
	copy(user.Email[:], src[EMAIL_OFFSET:EMAIL_OFFSET+EMAIL_SIZE])
}

func PrepareStatement(scanner *bufio.Scanner) (PrepareResult, *StatementType) {
	input := scanner.Text()
	insertStmt := STATEMENT_INSERT
	selectStmt := STATEMENT_SELECT

	insertStr := string(STATEMENT_INSERT)
	selectStr := string(STATEMENT_SELECT)

	if StrNCompare(input, insertStr, len(insertStr)) {
		var user User
		argAssigned, err := fmt.Scanf(input, "insert %d %s %s", user.Id, user.Username, user.Email)
		if err != nil {
			fmt.Println(err)
			os.Exit(0)
		}

		if argAssigned < 3 {
			return PREPARE_SYNTAX_ERROR, nil
		}

		return PREPARE_SUCCESS, &insertStmt
	}
	if StrNCompare(input, selectStr, len(selectStr)) {
		return PREPARE_SUCCESS, &selectStmt
	}

	return PREPARE_UNRECOGNIZED_STATEMENT, nil
}

func ExecuteInsert(statement *Statement, table *Table) {
	if table.numRows >= TABLE_MAX_ROWS {
		// return EXECUTE_TABLE_FULL
	}

	rowToInsert := statement.rowToInsert

	rowSlot := RowSlot(table, table.numRows)
	SerializeRow(&rowToInsert, rowSlot)
	table.numRows += 1

	// return EXECUTE_SUCCESS
}

func ExecuteStatement(statement *StatementType, table *Table) {
	insertStmt := STATEMENT_INSERT
	selectStmt := STATEMENT_SELECT

	switch statement {
	case &insertStmt:
		return ExecuteInsert(statement, table)
	case &selectStmt:
		return ExecuteInsert(statement, table)
	}
}

func NewTable() *Table {
	var table Table
	table.numRows = 0

	for i := 0; i < TABLE_MAX_PAGES; i++ {
		table.pages[i] = nil
	}

	return &table
}

func ReadBuffer(scanner *bufio.Scanner) (string, error) {
	if !scanner.Scan() {
		err := scanner.Err()

		if err != nil {
			return "", err
		}

		return "", io.EOF
	}

	return scanner.Text(), nil
}

func main() {
	// bufio is prefered over fmt.Scan for longer & multiline strings
	// inputBuffer max capacity is 64K, but it can be increased if needed
	inputBuffer := bufio.NewScanner(os.Stdin)

	for {
		fmt.Print("db > ")

		input, err := ReadBuffer(inputBuffer)

		if err != nil {
			if err == io.EOF {
				fmt.Println() // new line before exit
				os.Exit(0)
			}

			fmt.Printf("Error reading buffer %v\n", err)
			os.Exit(1)
		}

		if input[0] == '.' {
			metaCommand := DoMetaCommand(inputBuffer)
			fmt.Printf(">> %s: %s\n", input, metaCommand)
		} else {
			prepareOutput, statement := PrepareStatement(inputBuffer)

			switch prepareOutput {
			case PREPARE_UNRECOGNIZED_STATEMENT:
				fmt.Printf(">> Unregcognized keyword at start of %s \n", input)
			}

			ExecuteStatement(statement)
		}

	}
}
