package config

import (
	"fmt"
	"testing"
	"time"
)

func TestVersionGen(t *testing.T) {
	var ver = time.Now().Format("200601021504")
	fmt.Println(ver)
}
