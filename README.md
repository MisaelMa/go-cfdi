# cfdi-go — Monorepo Go para facturación electrónica SAT

Réplica en Go de los **34 paquetes** de [cfdi-node](../cfdi-node), que es la **fuente de verdad** de la API y el comportamiento. Este repositorio es un **Go workspace** (`go.work`): cada paquete publicable es un **módulo independiente** con su propio `go.mod`, agrupado por dominio bajo `packages/<grupo>/<nombre>/`, alineado con el layout de Node.

## Requisitos

- **Go 1.22 o superior**

### Instalar Go

- **macOS** (Homebrew): `brew install go`
- **Otros sistemas**: descargas oficiales en [https://go.dev/dl/](https://go.dev/dl/)

Comprueba la instalación:

```bash
go version
```

## Inicio rápido

```bash
cd cfdi-go
go work sync
go test ./...
```

## Estructura del proyecto

La raíz define un workspace en `go.work` que lista todos los módulos. Cada paquete vive en `packages/<grupo>/<nombre>/` con `go.mod`, código fuente y tests propios — el equivalente Go del monorepo por scopes (`@cfdi/*`, `@sat/*`, etc.).

```
cfdi-go/
├── go.work                 ← workspace: enlaza los 34 módulos
├── packages/
│   ├── cfdi/               ← @cfdi/* en Node
│   │   ├── cancelacion/
│   │   ├── catalogos/
│   │   └── ...
│   ├── sat/                ← @sat/*
│   ├── clir/               ← @clir/* y herramientas tipo Saxon
│   └── renapo/             ← @renapo/*
└── README.md
```

- **Ruta de módulo**: `github.com/recreando/cfdi-go/packages/<grupo>/<nombre>`
- **Nombre del paquete Go**: suele ser el último segmento del path (por ejemplo `rfc`, `cancelacion`)

## Paquetes (34 módulos)

### CFDI (`packages/cfdi/`)

| Módulo | Descripción breve |
|--------|-------------------|
| `cancelacion` | Cancelación de CFDI y flujos ante el SAT |
| `catalogos` | Catálogos oficiales (claves, descripciones) |
| `cleaner` | Normalización y limpieza de datos en CFDI |
| `complementos` | Complementos fiscales (timbre, pagos, nómina, etc.) |
| `csd` | Certificado de Sello Digital (CSD) |
| `csf` | Constancia de Situación Fiscal |
| `descarga` | Descarga y consulta masiva de CFDI |
| `designs` | Diseños / plantillas para salidas (p. ej. PDF) |
| `elements` | Construcción y modelo de elementos XML CFDI |
| `estado` | Consulta de estado de comprobantes |
| `expresiones` | Expresiones de identificación ante el SAT |
| `pdf` | Generación o utilidades sobre PDF |
| `retenciones` | Retenciones e información relacionada |
| `rfc` | Validación, dígito verificador y utilidades de RFC |
| `schema` | Esquemas y validación estructural |
| `transform` | Transformaciones de documentos XML/CFDI |
| `types` | Tipos compartidos del dominio CFDI |
| `utils` | Utilidades transversales |
| `validador` | Validación de CFDI contra reglas del SAT |
| `xml` | Lectura, escritura y manipulación XML CFDI |
| `xml2json` | Conversión entre XML y JSON |
| `xsd` | XSD del SAT y validación contra esquemas |

### SAT (`packages/sat/`)

| Módulo | Descripción breve |
|--------|-------------------|
| `auth` | Autenticación con el SAT (FIEL, tokens, sesiones) |
| `banxico` | Integración con datos/servicios tipo Banxico |
| `captcha` | Manejo de captchas en flujos del portal |
| `contabilidad` | Contabilidad electrónica |
| `diot` | Declaración Informativa de Operaciones con Terceros |
| `opinion` | Opinión de cumplimiento |
| `pacs` | PACs y contexto de timbrado |
| `recursos` | URLs, constantes y recursos del ecosistema SAT |
| `scraper` | Extracción automatizada desde portales del SAT |

### CLIR (`packages/clir/`)

| Módulo | Descripción breve |
|--------|-------------------|
| `openssl` | Integración con OpenSSL para operaciones criptográficas |
| `saxonhe` | Saxon-HE / XSLT para transformaciones XML |

### RENAPO (`packages/renapo/`)

| Módulo | Descripción breve |
|--------|-------------------|
| `curp` | Generación, validación y utilidades de CURP |

## Cómo usar un paquete

En tu proyecto, añade el módulo con la ruta completa del repo:

```bash
go get github.com/recreando/cfdi-go/packages/cfdi/rfc
```

Ejemplo mínimo de validación de RFC (el paquete se importa como `rfc`):

```go
package main

import (
	"fmt"
	"log"

	"github.com/recreando/cfdi-go/packages/cfdi/rfc"
)

func main() {
	res := rfc.Validate("XAXX010101000")
	fmt.Println(res.IsValid, res.Type, res.Rfc) // RFC genérico del SAT

	parsed, err := rfc.Of("XAXX010101000")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(parsed.String())
}
```

## Tests

Desde la raíz del monorepo (con `go.work`):

```bash
go test ./...
```

En un módulo concreto:

```bash
go test ./packages/cfdi/rfc/
```

## Versionamiento

En Go el versionado sigue el modelo de **módulos** y **etiquetas Git** en el repositorio (semver vía tags como `v1.2.3` en la rama del módulo o en convenciones de monorepo, según cómo publiques). **No hay aún** una herramienta tipo Rush/`mix bump` integrada en este repo; puedes gestionar el identificador de cada módulo con:

```bash
go mod edit -module=github.com/recreando/cfdi-go/packages/cfdi/rfc
```

(ajusta la ruta al módulo que quieras) y luego etiquetar y publicar según tu flujo de releases.

## Diferencias con Node.js (cfdi-node)

| Aspecto | Node (cfdi-node) | Go (cfdi-go) |
|--------|------------------|--------------|
| Estilo OO | Clases y prototipos | **Interfaces** y tipos con métodos; composición en lugar de jerarquías de clase |
| Errores | Excepciones (`throw` / `try` / `catch`) | **Valores de error** explícitos (`error`); se comprueban con `if err != nil` |
| Enumeraciones | Objetos o uniones de strings | **Constantes tipadas** (`const` con tipo definido); no hay `enum` nativo |
| Ecosistema | npm, muchas dependencias pequeñas | Enfoque **stdlib primero** (`net/http`, `encoding/xml`, etc.) y módulos puntuales cuando hace falta |

## Fuente de verdad y estado

- **Referencia Node**: `cfdi-node/packages/...` (por ejemplo entradas `src/index.ts` por paquete).
- **Estado del port**: varios paquetes replican la API pública de cfdi-node con lógica completa o parcial (destacan entre otros **cancelacion**, **catalogos**, **rfc**, **sat/auth**, **sat/banxico**, **renapo/curp**). Otros exponen tipos y firmas con implementación mínima para que el código cliente compile mientras se completa el comportamiento.
