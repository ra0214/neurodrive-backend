package domain

import "time"

// IFeedback define el contrato del repositorio para las reseñas comunitarias del sistema.
type IFeedback interface {
	CreateFeedback(idChofer int32, calificacionEstrellas int32, comentario string, fecha time.Time) (int32, error)
	GetFeedbackByID(id int32) (*Feedback, error)
	GetFeedbackByChofer(idChofer int32) ([]Feedback, error)
	GetAllFeedback() ([]Feedback, error)
	DeleteFeedback(id int32) error
}

// Feedback representa una reseña comunitaria del sistema NeuroDrive.
// CalificacionEstrellas debe estar entre 1 y 5.
type Feedback struct {
	ID                   int32     `json:"id"`
	IDChofer             int32     `json:"id_chofer"`
	CalificacionEstrellas int32    `json:"calificacion_estrellas"` // 1-5
	Comentario           string    `json:"comentario"`
	Fecha                time.Time `json:"fecha"`
}

// NewFeedback es el constructor para crear una entidad Feedback pura de dominio.
func NewFeedback(idChofer int32, calificacionEstrellas int32, comentario string, fecha time.Time) *Feedback {
	return &Feedback{
		IDChofer:             idChofer,
		CalificacionEstrellas: calificacionEstrellas,
		Comentario:           comentario,
		Fecha:                fecha,
	}
}
