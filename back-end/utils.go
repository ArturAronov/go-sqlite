package be

import (
	"fmt"
	"go-sqlite/shared"
	"strings"
)

func stringToString(b []byte) string {
	return strings.TrimRight(string(b), "\x00")
}

func PrintRow(row *shared.Row) {
	fmt.Printf("(%d, %s, %s)\n", row.Id, stringToString(row.Username[:]), stringToString(row.Email[:]))
}
