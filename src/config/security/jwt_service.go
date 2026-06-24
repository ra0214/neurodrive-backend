package security

import (
	"errors"
	"fmt"
	"os"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// JWTService define la interfaz para operaciones con tokens JWT.
type JWTService interface {
	GenerateToken(empresaID int32, correo string, nombre string) (string, error)
	ValidateToken(tokenString string) (*JWTClaims, error)
}

// JWTClaims estructura personalizada con información de la Empresa autenticada.
type JWTClaims struct {
	EmpresaID int32  `json:"empresa_id"`
	Correo    string `json:"correo"`
	Nombre    string `json:"nombre"`
	jwt.RegisteredClaims
}

type jwtServiceImpl struct {
	secretKey      []byte
	expiryDuration time.Duration
}

// NewJWTService crea una instancia del servicio JWT.
// Lee JWT_SECRET del .env; si no existe, usa una clave por defecto (solo desarrollo).
func NewJWTService() JWTService {
	secretKey := os.Getenv("JWT_SECRET")
	if secretKey == "" {
		secretKey = "neurodrive-default-secret-key-change-in-production"
	}
	return &jwtServiceImpl{
		secretKey:      []byte(secretKey),
		expiryDuration: 24 * time.Hour, // Token válido por 24 horas
	}
}

// GenerateToken genera un JWT firmado con HS256 que incluye los datos de la empresa.
func (s *jwtServiceImpl) GenerateToken(empresaID int32, correo string, nombre string) (string, error) {
	if empresaID <= 0 {
		return "", errors.New("empresaID debe ser mayor a 0")
	}
	if correo == "" {
		return "", errors.New("correo no puede estar vacío")
	}

	now := time.Now()
	claims := &JWTClaims{
		EmpresaID: empresaID,
		Correo:    correo,
		Nombre:    nombre,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(now.Add(s.expiryDuration)),
			IssuedAt:  jwt.NewNumericDate(now),
			NotBefore: jwt.NewNumericDate(now),
			Issuer:    "neurodrive-api",
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenString, err := token.SignedString(s.secretKey)
	if err != nil {
		return "", fmt.Errorf("error al firmar token: %w", err)
	}
	return tokenString, nil
}

// ValidateToken valida la firma y vigencia del JWT, y retorna los claims si es válido.
func (s *jwtServiceImpl) ValidateToken(tokenString string) (*JWTClaims, error) {
	if tokenString == "" {
		return nil, errors.New("token no puede estar vacío")
	}

	claims := &JWTClaims{}
	token, err := jwt.ParseWithClaims(tokenString, claims, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("método de firma inesperado: %v", token.Header["alg"])
		}
		return s.secretKey, nil
	})

	if err != nil {
		return nil, fmt.Errorf("error al parsear token: %w", err)
	}
	if !token.Valid {
		return nil, errors.New("token inválido")
	}
	return claims, nil
}
