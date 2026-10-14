package util

import "testing"

func TestToCamelCase(t *testing.T) {
	var input = "hello_world"
	var expected = "helloWorld"
	var result = ToCamelCase(input)
	if result != expected {
		t.Errorf("ToCamelCase(%s) = %s; want %s", input, result, expected)
	}

	input = "HelloWorld"
	expected = "helloWorld"
	result = ToCamelCase(input)
	if result != expected {
		t.Errorf("ToCamelCase(%s) = %s; want %s", input, result, expected)
	}
}

func TestToPascalCase(t *testing.T) {
	var input = "hello_world"
	var expected = "HelloWorld"
	var result = ToPascalCase(input)
	if result != expected {
		t.Errorf("ToCamelCase(%s) = %s; want %s", input, result, expected)
	}

	input = "helloWorld"
	expected = "HelloWorld"
	result = ToPascalCase(input)
	if result != expected {
		t.Errorf("ToCamelCase(%s) = %s; want %s", input, result, expected)
	}
}

func TestToSnakeCase(t *testing.T) {
	var input = "helloWorld"
	var expected = "hello_world"
	var result = ToSnakeCase(input)
	if result != expected {
		t.Errorf("ToSnakeCase(%s) = %s; want %s", input, result, expected)
	}

	input = "HelloWorld"
	expected = "hello_world"
	result = ToSnakeCase(input)
	if result != expected {
		t.Errorf("ToSnakeCase(%s) = %s; want %s", input, result, expected)
	}

	input = "user_accounts"
	expected = "user_accounts"
	result = ToSnakeCase(input)
	if result != expected {
		t.Errorf("ToSnakeCase(%s) = %s; want %s", input, result, expected)
	}
}
