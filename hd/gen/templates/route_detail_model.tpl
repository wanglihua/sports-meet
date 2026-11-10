package {{ entity.NameSnakeCase }}_route

type {{ entity.NamePascalCase }}DetailModel struct { {% for field in fieldListWithoutCreateUpdateTime %}
	{{ field.NamePascalCase }} {{ field.Type }}  `json:"{{ field.NameCamelCase }}"`{% endfor %}
}
