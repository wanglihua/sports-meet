package core

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestClosure(t *testing.T) {
	// first round
	var addInt1 = func(n int) func() int {
		var i = 0
		return func() int {
			i += n
			return i
		}
	}

	var add1 = addInt1(1)
	var add2 = addInt1(1)

	var a = add1()
	var b = add2()

	assert.Equal(t, 1, a)
	assert.Equal(t, 1, b)

	// second round
	var i = 0
	var addInt2 = func(n int) func() int {
		return func() int {
			i += n
			return i
		}
	}

	add1 = addInt2(1)
	add2 = addInt2(1)

	a = add1()
	b = add2()

	assert.Equal(t, 1, a)
	assert.Equal(t, 2, b)
}
