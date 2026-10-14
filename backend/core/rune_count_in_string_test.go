package core

import (
	"fmt"
	"testing"
	"unicode/utf8"
)

func TestRuneCountInString(t *testing.T) {
	fmt.Println("Hello, 世界", len("世界"), utf8.RuneCountInString("世界"))
}
