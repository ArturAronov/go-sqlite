package statement

import (
	"fmt"
	be "go-sqlite/back-end"
	"go-sqlite/shared"
	"strings"
)

func PrepareStatement(inputBuffer *shared.InputBuffer, statement *shared.Statement) shared.PrepareResult {
	if strings.HasPrefix(inputBuffer.Buffer, "insert") {
		statement.Type = shared.STATEMENT_INSERT

		var id int
		var username, email string

		argsAssigned, err := fmt.Sscanf(
			inputBuffer.Buffer,
			"insert %d %s %s",
			&id,
			&username,
			&email,
		)

		if err != nil {
			return shared.PREPARE_SYNTAX_ERROR
		}

		if argsAssigned < 3 {
			return shared.PREPARE_SYNTAX_ERROR
		}

		statement.RowToInsert.Id = uint32(id)
		copy(statement.RowToInsert.Username[:], username)
		copy(statement.RowToInsert.Email[:], email)
		return shared.PREPARE_SUCCESS
	}

	if strings.HasPrefix(inputBuffer.Buffer, "select") {
		statement.Type = shared.STATEMENT_SELECT
		return shared.PREPARE_SUCCESS
	}

	return shared.PREPARE_UNRECOGNIZED_STATEMENT
}

func ExecuteStatement(statement *shared.Statement, table *shared.Table) shared.ExecuteResult {
	switch statement.Type {
	case shared.STATEMENT_INSERT:
		return be.ExecuteInsert(statement, table)
	case shared.STATEMENT_SELECT:
		return be.ExecuteSelect(statement, table)
	}
	return shared.EXECUTE_SUCCESS
}
