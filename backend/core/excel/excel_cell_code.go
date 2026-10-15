package excel

import (
	"fmt"
	"strconv"
	"strings"
)

// CellCodeToIndex converts an Excel cell code to a zero-based (row, col) index.
// For example "A1" returns (0, 0) and "B2" returns (1, 1). The code is
// case-insensitive, leading and trailing spaces are ignored.
func CellCodeToIndex(code string) (row int, col int, err error) {
	code = strings.ToUpper(strings.TrimSpace(code))

	// Column letters run first, row digits follow.
	split := 0
	for split < len(code) && code[split] >= 'A' && code[split] <= 'Z' {
		split++
	}
	if split == 0 || split == len(code) {
		return -1, -1, fmt.Errorf("excel 单元格编码无效：%q", code)
	}

	// Columns are a bijective base-26 number: A=1, Z=26, AA=27, ...
	for i := 0; i < split; i++ {
		col = col*26 + int(code[i]-'A') + 1
	}

	n, convErr := strconv.Atoi(code[split:])
	if convErr != nil || n <= 0 {
		return -1, -1, fmt.Errorf("excel 单元格编码无效：%q", code)
	}

	return n - 1, col - 1, nil
}

// CellIndexToCode converts a zero-based (row, col) index to an Excel cell code.
// For example (0, 0) returns "A1" and (1, 1) returns "B2".
func CellIndexToCode(row int, col int) (string, error) {
	if row < 0 || col < 0 {
		return "", fmt.Errorf("excel单元格索引无效：(%d, %d)", row, col)
	}

	// Columns are a bijective base-26 number: 0->A, 25->Z, 26->AA, ...
	letters := make([]byte, 0, 3)
	for col++; col > 0; col /= 26 {
		col--
		letters = append(letters, byte('A'+col%26))
	}
	for i, j := 0, len(letters)-1; i < j; i, j = i+1, j-1 {
		letters[i], letters[j] = letters[j], letters[i]
	}

	return string(letters) + strconv.Itoa(row+1), nil
}
