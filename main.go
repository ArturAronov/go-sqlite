package main

import (
	"bufio"
	"fmt"
	fe "go-sqlite/front-end"
	shared "go-sqlite/shared"
	st "go-sqlite/statement"
	"os"
)

func NewTable() *shared.Table {
	table := &shared.Table{
		NumRows: 0,
	}
	for i := range shared.TABLE_MAX_PAGES {
		table.Pages[i] = nil
	}
	return table
}

func main() {
	table := NewTable()
	inputBuffer := fe.NewInputBuffer()
	scanner := bufio.NewScanner(os.Stdin)

	for {
		fmt.Print("db > ")
		fe.ReadInput(scanner, inputBuffer)

		if inputBuffer.Buffer[0] == '.' {
			switch fe.DoMetaCommand(inputBuffer, table) {
			case shared.META_COMMAND_SUCCESS:
				continue
			case shared.META_COMMAND_UNRECOGNIZED_COMMAND:
				fmt.Printf("Unrecognized command '%s'\n", inputBuffer.Buffer)
				continue
			}
		}

		var statement shared.Statement
		switch st.PrepareStatement(inputBuffer, &statement) {
		case shared.PREPARE_SUCCESS:
		case shared.PREPARE_SYNTAX_ERROR:
			fmt.Println("Syntax error. Could not parse statement.")
			continue
		case shared.PREPARE_UNRECOGNIZED_STATEMENT:
			fmt.Printf("Unrecognized keyword at start of '%s'.\n", inputBuffer.Buffer)
			continue
		}

		switch st.ExecuteStatement(&statement, table) {
		case shared.EXECUTE_SUCCESS:
			fmt.Println("Executed.")
		case shared.EXECUTE_TABLE_FULL:
			fmt.Println("Error: Table full.")
		}
	}
}
