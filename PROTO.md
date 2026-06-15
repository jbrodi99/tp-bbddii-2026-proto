# tp-bbddii-2026-proto

Librería compartida de framing TCP para el TP de Base de Datos II (UNLu, 2026).

## Protocolo

Todos los mensajes usan el mismo framing sobre TCP:

```
[ 4 bytes uint32 BE ][ payload JSON ]
  longitud del payload
```

Los 4 bytes iniciales indican la longitud del payload en big-endian. El receptor lee primero esos 4 bytes, luego lee exactamente esa cantidad de bytes como JSON.

## Envelope JSON

```json
{
  "type":    "request | response | error",
  "id":      "uuid-v4",
  "domain":  "facturacion | personal | recursos",
  "entity":  "facturas | clientes | empleados | ...",
  "action":  "list | get | create | update | delete",
  "fields":  ["id", "nombre"],
  "filters": { "campo": "valor" },
  "payload": { "campo": "valor" },
  "data":    null,
  "error":   ""
}
```

| Campo     | Usado en          | Descripción                                      |
|-----------|-------------------|--------------------------------------------------|
| `type`    | todos             | `request` del cliente, `response` o `error` del servicio |
| `id`      | todos             | UUID que correlaciona request y response         |
| `domain`  | request           | A qué servicio enrutar (`facturacion`, `personal`, `recursos`) |
| `entity`  | request           | Entidad sobre la que operar                      |
| `action`  | request           | Operación CRUD a ejecutar                        |
| `fields`  | request (list/get)| Proyección: columnas a devolver. Si se omite, devuelve todas |
| `filters` | request (list/get)| Filtros opcionales de búsqueda                   |
| `payload` | request (create/update) | Datos de la entidad a persistir            |
| `data`    | response          | Resultado devuelto por el servicio               |
| `error`   | error             | Mensaje de error legible                         |

## API

```go
import "github.com/jbrodi99/tp-bbddii-2026-proto/proto"
```

### `ReadMessage(conn net.Conn) (*Message, []byte, error)`

Lee un frame del conn, lo parsea y devuelve el mensaje y los bytes crudos.
Útil cuando el receptor necesita reenviar el frame sin reprocesarlo (caso gateway).

### `WriteMessage(conn net.Conn, msg *Message) error`

Serializa el mensaje a JSON, lo enmarca y lo escribe en el conn.

### `ReadRaw(conn net.Conn) ([]byte, error)`

Lee un frame y devuelve los bytes crudos sin parsear.

### `WriteRaw(conn net.Conn, buf []byte) error`

Enmarca bytes crudos con el prefijo de longitud y los escribe en el conn.

## Uso típico

**Servicio (lee request, ignora raw):**
```go
msg, _, err := proto.ReadMessage(conn)
```

**Gateway (reenvía el frame sin reprocesar):**
```go
msg, raw, err := proto.ReadMessage(client)
// usa msg para enrutar, raw para reenviar al servicio
proto.WriteRaw(serviceConn, raw)
```

## Instalación

```bash
go get github.com/jbrodi99/tp-bbddii-2026-proto@v1.0.0
```
