package be

import "go-sqlite/shared"

func ExecuteInsert(statement *shared.Statement, table *shared.Table) shared.ExecuteResult {
	if table.NumRows >= uint32(shared.TABLE_MAX_ROWS) {
		return shared.EXECUTE_TABLE_FULL
	}

	rowToInsert := &statement.RowToInsert
	slot := RowSlot(table, table.NumRows)
	SerializeRow(rowToInsert, slot)
	table.NumRows += 1

	return shared.EXECUTE_SUCCESS
}

func ExecuteSelect(statement *shared.Statement, table *shared.Table) shared.ExecuteResult {
	var row shared.Row
	for i := uint32(0); i < table.NumRows; i++ {
		slot := RowSlot(table, i)
		DeserializeRow(slot, &row)
		PrintRow(&row)
	}
	return shared.EXECUTE_SUCCESS
}
