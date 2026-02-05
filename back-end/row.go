package be

import (
	"encoding/binary"
	"go-sqlite/shared"
)

func SerializeRow(source *shared.Row, destination []byte) {
	binary.LittleEndian.PutUint32(destination[shared.ID_OFFSET:], source.Id)
	copy(destination[shared.USERNAME_OFFSET:], source.Username[:])
	copy(destination[shared.EMAIL_OFFSET:], source.Email[:])
}

func DeserializeRow(source []byte, destination *shared.Row) {
	destination.Id = binary.LittleEndian.Uint32(source[shared.ID_OFFSET:])
	copy(
		destination.Username[:],
		source[shared.USERNAME_OFFSET:shared.USERNAME_OFFSET+shared.USERNAME_SIZE],
	)

	copy(
		destination.Email[:],
		source[shared.EMAIL_OFFSET:shared.EMAIL_OFFSET+shared.EMAIL_SIZE],
	)
}

func RowSlot(table *shared.Table, rowNum uint32) []byte {
	pageNum := rowNum / uint32(shared.ROWS_PER_PAGE)
	page := table.Pages[pageNum]

	if page == nil {
		page = make([]byte, shared.PAGE_SIZE)
		table.Pages[pageNum] = page
	}

	rowOffset := rowNum % uint32(shared.ROWS_PER_PAGE)
	byteOffset := rowOffset * uint32(shared.ROW_SIZE)

	return page[byteOffset : byteOffset+uint32(shared.ROW_SIZE)]
}
