package proto

import (
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
	"net"
)

// Mensaje JSON que se compartira entre todos los servicios que usen este protocolo
type Message struct {
	Type    string         `json:"type"`
	ID      string         `json:"id"`
	Domain  string         `json:"domain"`
	Entity  string         `json:"entity"`
	Action  string         `json:"action"`
	Fields  []string       `json:"fields,omitempty"`
	Filters map[string]any `json:"filters,omitempty"`
	Payload map[string]any `json:"payload,omitempty"`
	Data    any            `json:"data,omitempty"`
	Error   string         `json:"error,omitempty"`
}

// ReadMessage devuelve el mensaje tipado, el string de bytes crudo, y los posible errores.
func ReadMessage(conn net.Conn) (*Message, []byte, error) {
	raw, err := ReadRaw(conn)
	if err != nil {
		return nil, nil, err
	}
	var msg Message
	if err := json.Unmarshal(raw, &msg); err != nil {
		return nil, raw, fmt.Errorf("invalid JSON: %w", err)
	}
	return &msg, raw, nil
}

// WriteMessage serializa el json y lo encapsula y envia el string a la conexion destino.
func WriteMessage(conn net.Conn, msg *Message) error {
	buf, err := json.Marshal(msg)
	if err != nil {
		return err
	}
	return WriteRaw(conn, buf)
}

// ReadRaw lee la longitud del mensaje del primer byte y devuelve el string de bytes del mensaje.
func ReadRaw(conn net.Conn) ([]byte, error) {
	var length uint32
	if err := binary.Read(conn, binary.BigEndian, &length); err != nil {
		return nil, err
	}
	buf := make([]byte, length)
	if _, err := io.ReadFull(conn, buf); err != nil {
		return nil, err
	}
	return buf, nil
}

// WriteRaw escrite un byte como prefijo con la longitud del mensaje y luego el mensaje en binario.
func WriteRaw(conn net.Conn, buf []byte) error {
	if err := binary.Write(conn, binary.BigEndian, uint32(len(buf))); err != nil {
		return err
	}
	_, err := conn.Write(buf)
	return err
}
