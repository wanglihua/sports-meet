package excel

import "testing"

func TestCellCodeToIndex(t *testing.T) {
	tests := []struct {
		code    string
		row     int
		col     int
		invalid bool
	}{
		{code: "A1", row: 0, col: 0},
		{code: "B2", row: 1, col: 1},
		{code: "Z1", row: 0, col: 25},
		{code: "AA1", row: 0, col: 26},
		{code: "AZ10", row: 9, col: 51},
		{code: "BA100", row: 99, col: 52},
		{code: "a1", row: 0, col: 0},
		{code: "  b2  ", row: 1, col: 1},
		{code: "", invalid: true},
		{code: "A", invalid: true},
		{code: "1", invalid: true},
		{code: "A0", invalid: true},
		{code: "A-1", invalid: true},
		{code: "A1B", invalid: true},
	}

	for _, tt := range tests {
		row, col := CellCodeToIndex(tt.code)
		if tt.invalid {
			if row != -1 || col != -1 {
				t.Errorf("CellCodeToIndex(%q) = (%d, %d), want (-1, -1)", tt.code, row, col)
			}
			continue
		}
		if row != tt.row || col != tt.col {
			t.Errorf("CellCodeToIndex(%q) = (%d, %d), want (%d, %d)", tt.code, row, col, tt.row, tt.col)
		}
	}
}

func TestCellIndexToCode(t *testing.T) {
	tests := []struct {
		row  int
		col  int
		code string
	}{
		{row: 0, col: 0, code: "A1"},
		{row: 1, col: 1, code: "B2"},
		{row: 0, col: 25, code: "Z1"},
		{row: 0, col: 26, code: "AA1"},
		{row: 9, col: 51, code: "AZ10"},
		{row: 99, col: 52, code: "BA100"},
		{row: -1, col: 0, code: ""},
		{row: 0, col: -1, code: ""},
	}

	for _, tt := range tests {
		if got := CellIndexToCode(tt.row, tt.col); got != tt.code {
			t.Errorf("CellIndexToCode(%d, %d) = %q, want %q", tt.row, tt.col, got, tt.code)
		}
	}
}

func TestCellCodeRoundTrip(t *testing.T) {
	for row := 0; row < 200; row++ {
		for col := 0; col < 200; col++ {
			code := CellIndexToCode(row, col)
			gotRow, gotCol := CellCodeToIndex(code)
			if gotRow != row || gotCol != col {
				t.Fatalf("round trip for (%d, %d) via %q = (%d, %d)", row, col, code, gotRow, gotCol)
			}
		}
	}
}
