package main

import (
	"bufio"
	"crypto/sha1"
	"encoding/base64"
	"encoding/binary"
	"errors"
	"io"
	"net"
	"net/http"
	"strings"
	"sync"
	"time"
)

// socket is the server's side of a WebSocket, only what the remote needs: short text messages.
type socket struct {
	connection net.Conn
	reader     *bufio.Reader
	mutex      sync.Mutex
}

const (
	opText  = 1
	opClose = 8
	opPing  = 9
	opPong  = 10

	socketGone = 40 * time.Second // The page sends something every few seconds
)

func openSocket(w http.ResponseWriter, r *http.Request) (*socket, error) {
	key := r.Header.Get("Sec-WebSocket-Key")
	if !strings.EqualFold(r.Header.Get("Upgrade"), "websocket") || r.Header.Get("Sec-WebSocket-Version") != "13" || key == "" {
		http.Error(w, "This is for the remote", http.StatusUpgradeRequired)
		return nil, errors.New("not a WebSocket")
	}
	connection, buffer, err := http.NewResponseController(w).Hijack()
	if err != nil {
		http.Error(w, "error", http.StatusInternalServerError)
		return nil, err
	}
	connection.SetDeadline(time.Now().Add(socketGone))
	sum := sha1.Sum([]byte(key + "258EAFA5-E914-47DA-95CA-C5AB0DC85B11"))
	_, err = connection.Write([]byte("HTTP/1.1 101 Switching Protocols\r\nUpgrade: websocket\r\nConnection: Upgrade\r\nSec-WebSocket-Accept: " +
		base64.StdEncoding.EncodeToString(sum[:]) + "\r\n\r\n"))
	if err != nil {
		connection.Close()
		return nil, err
	}
	return &socket{connection: connection, reader: buffer.Reader}, nil
}

func (s *socket) write(op byte, content []byte) error {
	header := []byte{0x80 | op, byte(len(content))}
	if len(content) > 125 {
		header = binary.BigEndian.AppendUint16([]byte{0x80 | op, 126}, uint16(len(content)))
	}
	if len(content) > largestFrame {
		return errors.New("too long")
	}
	s.mutex.Lock()
	defer s.mutex.Unlock()
	s.connection.SetWriteDeadline(time.Now().Add(5 * time.Second))
	_, err := s.connection.Write(append(header, content...))
	return err
}

// read returns the next text message.
func (s *socket) read() ([]byte, error) {
	for {
		s.connection.SetReadDeadline(time.Now().Add(socketGone))
		var header [2]byte
		if _, err := io.ReadFull(s.reader, header[:]); err != nil {
			return nil, err
		}
		op, length := header[0]&15, int(header[1]&127)
		if length == 126 {
			var long [2]byte
			if _, err := io.ReadFull(s.reader, long[:]); err != nil {
				return nil, err
			}
			length = int(binary.BigEndian.Uint16(long[:]))
		}
		if header[0]&0x80 == 0 || header[1]&0x80 == 0 || length > largestFrame { // 127 is for longer ones
			return nil, errors.New("not a message from the page")
		}
		message := make([]byte, 4+length)
		if _, err := io.ReadFull(s.reader, message); err != nil {
			return nil, err
		}
		mask, content := message[:4], message[4:]
		for i := range content {
			content[i] ^= mask[i%4]
		}
		switch op {
		case opText:
			return content, nil
		case opPing:
			if err := s.write(opPong, content); err != nil {
				return nil, err
			}
		case opPong:
		default:
			s.write(opClose, nil)
			return nil, io.EOF
		}
	}
}
