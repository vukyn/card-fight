package network

import (
	"encoding/json"
	"net"
	"time"
)

const (
	// DefaultTimeout for network operations
	DefaultTimeout = 30 * time.Second
	// ReadTimeout for reading messages
	ReadTimeout = 60 * time.Second
)

// Connection wraps a TCP connection with JSON message handling
type Connection struct {
	conn   net.Conn
	enc    *json.Encoder
	dec    *json.Decoder
	closed bool
}

// NewConnection creates a new connection wrapper
func NewConnection(conn net.Conn) *Connection {
	conn.SetReadDeadline(time.Now().Add(ReadTimeout))
	return &Connection{
		conn:   conn,
		enc:    json.NewEncoder(conn),
		dec:    json.NewDecoder(conn),
		closed: false,
	}
}

// SendMessage sends a message over the connection
func (c *Connection) SendMessage(msg *Message) error {
	if c.closed {
		return ErrConnectionClosed
	}

	// Reset write deadline
	c.conn.SetWriteDeadline(time.Now().Add(DefaultTimeout))

	if err := c.enc.Encode(msg); err != nil {
		c.closed = true
		return err
	}
	return nil
}

// ReceiveMessage receives a message from the connection
func (c *Connection) ReceiveMessage() (*Message, error) {
	if c.closed {
		return nil, ErrConnectionClosed
	}

	// Reset read deadline
	c.conn.SetReadDeadline(time.Now().Add(ReadTimeout))

	var msg Message
	if err := c.dec.Decode(&msg); err != nil {
		c.closed = true
		return nil, err
	}
	return &msg, nil
}

// Close closes the connection
func (c *Connection) Close() error {
	if c.closed {
		return nil
	}
	c.closed = true
	return c.conn.Close()
}

// IsClosed returns whether the connection is closed
func (c *Connection) IsClosed() bool {
	return c.closed
}

// GetRemoteAddr returns the remote address
func (c *Connection) GetRemoteAddr() net.Addr {
	return c.conn.RemoteAddr()
}

// SetReadDeadline sets the read deadline
func (c *Connection) SetReadDeadline(t time.Time) error {
	return c.conn.SetReadDeadline(t)
}

// SetWriteDeadline sets the write deadline
func (c *Connection) SetWriteDeadline(t time.Time) error {
	return c.conn.SetWriteDeadline(t)
}

// Connection errors
var (
	ErrConnectionClosed = &ConnectionError{Message: "connection is closed"}
)

// ConnectionError represents a connection error
type ConnectionError struct {
	Message string
}

func (e *ConnectionError) Error() string {
	return e.Message
}
