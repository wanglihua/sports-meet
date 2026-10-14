COMMENT ON TABLE {{ entity.TableName }} IS '{{ entity.Comment }}';
{% for field in fieldList %}
COMMENT ON COLUMN {{ entity.TableName }}.{{ field.ColumnName }} IS '{{ field.Comment }}';{% endfor %}