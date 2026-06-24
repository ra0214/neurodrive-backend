package application

import (
	"fmt"
	"neurodrive/src/empresa/domain"
)

// GetEmpresa encapsula el caso de uso de consulta de una empresa por su ID.
// Se invoca desde la ruta protegida GET /api/v1/empresa, donde el ID
// proviene de los claims del JWT ya validado por el middleware de autenticación.
type GetEmpresa struct {
	db domain.IEmpresa
}

func NewGetEmpresa(db domain.IEmpresa) *GetEmpresa {
	return &GetEmpresa{db: db}
}

// Execute consulta la empresa autenticada por su ID.
// Retorna la entidad de dominio (sin PasswordHash por el tag json:"-") o un error.
func (uc *GetEmpresa) Execute(empresaID int32) (*domain.Empresa, error) {
	if empresaID <= 0 {
		return nil, fmt.Errorf("el ID de empresa no es válido: %d", empresaID)
	}

	empresa, err := uc.db.GetEmpresaByID(empresaID)
	if err != nil {
		return nil, fmt.Errorf("empresa con ID %d no encontrada: %w", empresaID, err)
	}

	return empresa, nil
}
