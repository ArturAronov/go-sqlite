package fe

import (
	"go-sqlite/shared"
	"os"
)

func DoMetaCommand(inputBuffer *shared.InputBuffer, table *shared.Table) shared.MetaCommandResult {
	if inputBuffer.Buffer == ".exit" {
		CloseInputBuffer(inputBuffer)
		table.Pages = [shared.TABLE_MAX_PAGES][]byte{}
		os.Exit(0)
		return shared.META_COMMAND_SUCCESS
	}
	return shared.META_COMMAND_UNRECOGNIZED_COMMAND
}
