package domain

// IFamiliar define el contrato del repositorio para la entidad Familiar.
// Los familiares registrados reciben alertas push automáticas via Firebase
// cuando se detecta un nivel de fatiga crítico (Rojo) en el chofer.
type IFamiliar interface {
	CreateFamiliar(idChofer int32, nombre, telefonoEmergencia, tokenFirebasePush string) (int32, error)
	GetFamiliarByID(id int32) (*Familiar, error)
	GetFamiliaresByChofer(idChofer int32) ([]Familiar, error)
	UpdateFamiliar(id int32, nombre, telefonoEmergencia, tokenFirebasePush string) error
	DeleteFamiliar(id int32) error
}

// Familiar representa el contacto de emergencia de un chofer.
// El TokenFirebasePush es el token del dispositivo móvil del familiar
// para envío de notificaciones push mediante Firebase Cloud Messaging (FCM).
type Familiar struct {
	ID                 int32  `json:"id"`
	IDChofer           int32  `json:"id_chofer"`
	Nombre             string `json:"nombre"`
	TelefonoEmergencia string `json:"telefono_emergencia"`
	TokenFirebasePush  string `json:"token_firebase_push,omitempty"` // omitempty por seguridad
}

// NewFamiliar es el constructor para crear una entidad Familiar pura de dominio.
func NewFamiliar(idChofer int32, nombre, telefonoEmergencia, tokenFirebasePush string) *Familiar {
	return &Familiar{
		IDChofer:           idChofer,
		Nombre:             nombre,
		TelefonoEmergencia: telefonoEmergencia,
		TokenFirebasePush:  tokenFirebasePush,
	}
}
