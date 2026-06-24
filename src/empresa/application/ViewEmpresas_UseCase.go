package application

import (
	"neurodrive/src/empresa/domain"
)

// ViewEmpresas encapsula el caso de uso de consulta de todas las empresas registradas.
type ViewEmpresas struct {
	db domain.IEmpresa
}

func NewViewEmpresas(db domain.IEmpresa) *ViewEmpresas {
	return &ViewEmpresas{db: db}
}

// Execute retorna la lista de todas las empresas (sin exponer passwords).
func (uc *ViewEmpresas) Execute() ([]domain.Empresa, error) {
	return uc.db.GetAllEmpresas()
}
