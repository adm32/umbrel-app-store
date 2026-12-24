package main

import (
	"bufio"
	"bytes"
	"encoding/binary"
	"encoding/json"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

// pcStream connects like the program on the PC.
func pcStream(t *testing.T, address string, key, hello []byte) (*stream, int) {
	t.Helper()
	connection, err := net.Dial("tcp", address)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { connection.Close() })
	connection.SetDeadline(time.Now().Add(5 * time.Second))
	request, _ := http.NewRequest("POST", "http://"+address+"/remote", bytes.NewReader(hello))
	request.Header.Set("Connection", "Upgrade")
	request.Header.Set("Upgrade", remoteUpgrade)
	request.Write(connection)
	reader := bufio.NewReader(connection)
	response, err := http.ReadResponse(reader, request)
	if err != nil {
		t.Fatal(err)
	}
	if response.StatusCode != http.StatusSwitchingProtocols {
		return nil, response.StatusCode
	}
	answer := make([]byte, 40)
	io.ReadFull(reader, answer)
	nonce, err := open(key, answer, hello[:12])
	if err != nil {
		t.Fatal(err)
	}
	s, err := newStream(connection, reader, key, hello[:12], nonce, true)
	if err != nil {
		t.Fatal(err)
	}
	s.write(nil)
	return s, 101
}

func hello(key []byte, at time.Time) []byte {
	content, _ := json.Marshal(map[string]int64{"time": at.Unix()})
	sealed, _ := seal(key, content, []byte(remoteInfo))
	return sealed
}

type testPhone struct {
	net.Conn
	reader *bufio.Reader
}

func openPhone(t *testing.T, address, ticket string) (*testPhone, int) {
	t.Helper()
	connection, err := net.Dial("tcp", address)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { connection.Close() })
	connection.SetDeadline(time.Now().Add(5 * time.Second))
	io.WriteString(connection, "GET /api/remote/"+ticket+" HTTP/1.1\r\nHost: x\r\nConnection: Upgrade\r\nUpgrade: websocket\r\nSec-WebSocket-Version: 13\r\nSec-WebSocket-Key: dGhlIHNhbXBsZSBub25jZQ==\r\n\r\n")
	reader := bufio.NewReader(connection)
	response, err := http.ReadResponse(reader, nil)
	if err != nil {
		t.Fatal(err)
	}
	if response.StatusCode == 101 && response.Header.Get("Sec-WebSocket-Accept") != "s3pPLMBiTxaQ9kYGzzhZRbK+xOo=" { // The example of RFC 6455
		t.Error("wrong answer for the browser")
	}
	return &testPhone{connection, reader}, response.StatusCode
}

func (p *testPhone) send(text string) {
	frame := []byte{0x81, 0x80 | byte(len(text)), 1, 2, 3, 4}
	if len(text) > 125 {
		frame = append(binary.BigEndian.AppendUint16([]byte{0x81, 0x80 | 126}, uint16(len(text))), 1, 2, 3, 4)
	}
	for i := range len(text) {
		frame = append(frame, text[i]^byte(i%4+1))
	}
	p.Write(frame)
}

func (p *testPhone) hear(t *testing.T) string {
	t.Helper()
	header := make([]byte, 2)
	if _, err := io.ReadFull(p.reader, header); err != nil {
		t.Fatal(err)
	}
	content := make([]byte, header[1])
	io.ReadFull(p.reader, content)
	return string(content)
}

func TestRemote(t *testing.T) {
	hub, err := newHub(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	agent := httptest.NewServer(hub.pc.Handler(hub.watching, hub.remote))
	defer agent.Close()
	page := httptest.NewServer(hub.page())
	defer page.Close()
	agentAt, pageAt := strings.TrimPrefix(agent.URL, "http://"), strings.TrimPrefix(page.URL, "http://")
	getTicket := func() string {
		request, _ := http.NewRequest("POST", page.URL+"/api/remote", nil)
		request.Header.Set("X-Hub", "1")
		response, err := http.DefaultClient.Do(request)
		if err != nil {
			t.Fatal(err)
		}
		defer response.Body.Close()
		var got struct{ Ticket string }
		json.NewDecoder(response.Body).Decode(&got)
		return got.Ticket
	}
	expect := func(got, want string) {
		t.Helper()
		if got != want {
			t.Errorf("got %s instead of %s", got, want)
		}
	}

	// Who may not in
	if response, _ := http.Post(page.URL+"/api/remote", "", nil); response.StatusCode != http.StatusForbidden {
		t.Error("another website got a ticket")
	}
	if _, status := openPhone(t, pageAt, "made-up"); status != http.StatusForbidden {
		t.Error("connected with a made-up ticket")
	}
	if _, status := pcStream(t, agentAt, make([]byte, 32), hello(make([]byte, 32), time.Now())); status != http.StatusForbidden {
		t.Error("a PC connected before one was paired")
	}
	hub.pc.Pair()
	key := hub.store.Settings().AgentKey
	if _, status := pcStream(t, agentAt, key, hello(make([]byte, 32), time.Now())); status != http.StatusForbidden {
		t.Error("a PC connected with another key")
	}
	if _, status := pcStream(t, agentAt, key, hello(key, time.Now().Add(-time.Hour))); status != http.StatusForbidden {
		t.Error("an old hello worked")
	}

	ticket := getTicket()
	phone, status := openPhone(t, pageAt, ticket)
	if status != 101 {
		t.Fatal(status)
	}
	if _, status := openPhone(t, pageAt, ticket); status != http.StatusForbidden {
		t.Error("a ticket worked twice")
	}
	expect(phone.hear(t), `{"name":"","pc":"off"}`)

	first := hello(key, time.Now())
	pc, status := pcStream(t, agentAt, key, first)
	if status != 101 {
		t.Fatal(status)
	}
	if _, status := pcStream(t, agentAt, key, first); status != http.StatusForbidden {
		t.Error("the same hello worked twice")
	}
	expect(phone.hear(t), `{"name":"","pc":"ready"}`)

	listen := func() string {
		t.Helper()
		content, err := pc.read()
		if err != nil {
			t.Fatal(err)
		}
		return string(content)
	}
	phone.send(`{"m":[3,-4]}`)
	expect(listen(), `{"m":[3,-4]}`)
	long := `{"t":"` + strings.Repeat("ő", 400) + `"}`
	phone.send(long)
	expect(listen(), long)
	pc.write([]byte(`{"p":7}`))
	expect(phone.hear(t), `{"p":7}`)
	phone.send("?")
	expect(phone.hear(t), `{"name":"","pc":"ready"}`)

	phone.Close() // Lets go of everything
	expect(listen(), `{"r":true}`)

	phone, _ = openPhone(t, pageAt, getTicket())
	expect(phone.hear(t), `{"name":"","pc":"ready"}`)
	hub.pc.Pair()
	hub.remote.Forget()
	expect(phone.hear(t), `{"name":"","pc":"off"}`)
}

func TestStreamIsSafe(t *testing.T) {
	key, a, b := make([]byte, 32), make([]byte, 12), make([]byte, 12)
	var wire bytes.Buffer
	both := struct {
		io.Reader
		io.Writer
		io.Closer
	}{&wire, &wire, io.NopCloser(nil)}
	make := func(pc bool) *stream {
		s, err := newStream(both, bufio.NewReader(&wire), key, a, b, pc)
		if err != nil {
			t.Fatal(err)
		}
		return s
	}
	pc, hub := make(true), make(false)
	hub.write([]byte("one"))
	frame := append([]byte{}, wire.Bytes()...)
	if got, err := pc.read(); err != nil || string(got) != "one" {
		t.Fatal(got, err)
	}
	wire.Write(frame)
	if _, err := pc.read(); err == nil {
		t.Error("the same frame worked twice")
	}
	pc, hub = make(true), make(false)
	hub.write([]byte("two"))
	wire.Bytes()[4] ^= 1
	if _, err := pc.read(); err == nil {
		t.Error("a changed frame worked")
	}
	pc, hub = make(true), make(false)
	pc.write([]byte("back to itself"))
	if _, err := pc.read(); err == nil {
		t.Error("the PC accepted its own frame")
	}
	if hub.write(append(key, bytes.Repeat(key, 1000)...)) == nil {
		t.Error("sent too much")
	}
}
