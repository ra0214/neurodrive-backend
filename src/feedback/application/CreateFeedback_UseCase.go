package application

import (
	"errors"
	"fmt"
	"time"

	"neurodrive/src/feedback/domain"
)

// CreateFeedback encapsula el caso de uso de registro de una reseña comunitaria.
type CreateFeedback struct {
	db domain.IFeedback
}

func NewCreateFeedback(db domain.IFeedback) *CreateFeedback {
	return &CreateFeedback{db: db}
}

// Execute valida y registra una nueva reseña.
// Reglas de negocio: calificacion_estrellas entre 1 y 5.
func (uc *CreateFeedback) Execute(idChofer int32, calificacionEstrellas int32, comentario string, fecha time.Time) (int32, error) {
	if idChofer <= 0 {
		return 0, errors.New("id_chofer es obligatorio y debe ser mayor a 0")
	}
	if calificacionEstrellas < 1 || calificacionEstrellas > 5 {
		return 0, errors.New("calificacion_estrellas debe estar entre 1 y 5")
	}
	if fecha.IsZero() {
		fecha = time.Now()
	}

	id, err := uc.db.CreateFeedback(idChofer, calificacionEstrellas, comentario, fecha)
	if err != nil {
		return 0, fmt.Errorf("error al registrar feedback: %w", err)
	}
	return id, nil
}
