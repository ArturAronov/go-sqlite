package fe

import (
	"bufio"
	"go-sqlite/shared"
)

func NewInputBuffer() *shared.InputBuffer {
	return &shared.InputBuffer{
		Buffer:       "",
		BufferLength: 0,
	}
}

func ReadInput(scanner *bufio.Scanner, inputBuffer *shared.InputBuffer) {
	if scanner.Scan() {
		inputBuffer.Buffer = scanner.Text()
		inputBuffer.BufferLength = len(inputBuffer.Buffer)
	}
}

func CloseInputBuffer(inputBuffer *shared.InputBuffer) {
	inputBuffer.Buffer = ""
	inputBuffer.BufferLength = 0
}
