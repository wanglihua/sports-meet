package service{{ entity.NamePascalCase }}

type {{ entity.NamePascalCase }}Service interface {
}

var default{{ entity.NamePascalCase }}Service {{ entity.NamePascalCase }}Service = &{{ entity.NamePascalCase }}ServiceImpl{}

func Get{{ entity.NamePascalCase }}Service() {{ entity.NamePascalCase }}Service {
	return default{{ entity.NamePascalCase }}Service
}

var _ {{ entity.NamePascalCase }}Service = (*{{ entity.NamePascalCase }}ServiceImpl)(nil)

type {{ entity.NamePascalCase }}ServiceImpl struct{}
