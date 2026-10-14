package gen

type FieldInfo struct {
	NameCamelCase  string
	NamePascalCase string
	NameSnakeCase  string
	ColumnName     string
	UDTName        string
	Type           string
	Length         int
	Precision      int
	Scale          int
	Nullable       bool
	Comment        string
	DefaultValue   string
}
