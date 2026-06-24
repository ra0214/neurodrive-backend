package application

import (
	"fmt"

	"neurodrive/src/feedback/domain"
)

// ViewFeedback encapsula el caso de uso de listado de todas las reseñas.
type ViewFeedback struct {
	db domain.IFeedback
}

func NewViewFeedback(db domain.IFeedback) *ViewFeedback {
	return &ViewFeedback{db: db}
}

// Execute retorna todas las reseñas comunitarias del sistema.
func (uc *ViewFeedback) Execute() ([]domain.Feedback, error) {
	feedback, err := uc.db.GetAllFeedback()
	if err != nil {
		return nil, fmt.Errorf("error al obtener feedback: %w", err)
	}
	return feedback, nil
}
