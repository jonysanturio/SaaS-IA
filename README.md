# Support Tickets AI (Go)

Mini API tipo **SaaS de tickets de soporte** escrita en **Go** que integra una capa de **IA** para:

- Clasificar tickets (bug / feature / support).
- Asignar prioridad (high / medium / low).
- Generar un resumen y una respuesta sugerida para el usuario.

El objetivo del proyecto es mostrar cómo llevar la **inteligencia artificial al corazón del producto**, desde el backend.


## Stacks Utilizados

- **Lenguaje:** Go 1.22 (compatible 1.21+)
- **Framework HTTP:** [chi](https://github.com/go-chi/chi)
- **Almacenamiento:** in-memory store (struct con mutex)  
- **En caso de mejora:** podría reemplazarse por SQLite/Postgres sin cambiar los handlers.
- **Arquitectura básica:**
  - `main.go` → arranque de la app y ruteo.
  - `handlers.go` → endpoints HTTP (API REST).
  - `models.go` → modelos y store en memoria.
  - `ai.go` → lógica de clasificación y contenido “inteligente”.


## Arranque de la API
-   **REQUISITOS**

`Version de Go 1.21+0`

- **Clonar**

`Clonar el repositorio`
`go mod tidy`

- **Ejecutarlo**

`go run .`

- **Entrar al HOST**

`http://localhost:8080`

- **Crear Tickets**

- **Desde otra terminal ejecutar:**
`curl http://localhost:8080/health`
`{`
  `"title": "Error al generar reporte",`
  `"description": "La pantalla se queda en blanco y tira error al generar el ``reporte mensual",`
  `"use_ai": true`
`}`

- **Listar los Tickets**
`curl http://localhost:8080/tickets`

## A MEJORAR

El archivo ai.go implementa:

- **Clasificación de tickets según el texto (bug, feature, support)**

- **Priorización (high, medium, low) según palabras clave**

- **Resumen del ticket y respuesta sugerida para el usuario final**

- **Hoy está hecho con reglas simples para que el proyecto sea auto-contenible, pero el diseño deja listo el hook para:**

- `Reemplazar la lógica por una llamada a un LLM real (por ejemplo, usando la API de OpenAI o cualquier otro proveedor).`

- `Enriquecer el análisis con contexto del producto, usuario, SLA, etc.`

