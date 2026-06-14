# NeuroDrive - Backend API

Este repositorio aloja el código fuente del servidor backend y la API REST encargada del procesamiento concurrente de datos y la persistencia de información para **NeuroDrive: Sistema Inteligente de Monitoreo de Fatiga e Integración IoT**.

## Stack Tecnológico
* **Lenguaje:** Go (Golang)
* **Base de Datos:** PostgreSQL
* **Protocolo Base:** HTTP / REST (con soporte futuro para mensajería IoT via MQTT)

## Estructura de Arquitectura Limpia (Clean Architecture)
```text
cmd/
 └── server/       # Punto de entrada de la aplicación (main.go)
internal/
 ├── database/     # Configuración y scripts del pool de PostgreSQL
 ├── domain/       # Modelos de datos del dominio y lógica pura
 └── handlers/     # Controladores HTTP y definición de endpoints
```

##Políticas de Contribución
Para asegurar la estabilidad del servidor, el flujo de Git está protegido:
1. La rama main se encuentra bloqueada contra escrituras directas.
2. Cada endpoint o ajuste en la base de datos debe desarrollarse en su rama correspondiente (feature/ o fix/).
3. Se requiere la apertura de un Pull Request (PR) y la respectiva revisión de código obligatoria antes de realizar el merge definitivo a producción.

InnovaTech - 2026
