package main

// Remote mode: attach this terminal to a console server over HTTPS, so the
// same app that runs in the browser runs in the terminal you already have open.
// The server side is ttyd; this file speaks its small WebSocket protocol.

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"os/signal"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/gorilla/websocket"
	"golang.org/x/term"
)

const demoServer = "https://so.sm4rt.one"

// Sent by the client: input and resize. Sent by the server: output.
const (
	msgInput  = '0'
	msgResize = '1'
	msgOutput = '0'
)

// Leaves the alternate screen, shows the cursor and turns mouse reporting off,
// in case the connection drops before the remote app can do it itself.
const resetScreen = "\x1b[?1049l\x1b[?25h\x1b[?1000l\x1b[?1002l\x1b[?1003l\x1b[?1006l\x1b[0m"

func runRemote(server string) error {
	if !strings.Contains(server, "://") {
		server = "https://" + server
	}
	base, err := url.Parse(strings.TrimRight(server, "/"))
	if err != nil || base.Host == "" || (base.Scheme != "https" && base.Scheme != "http") {
		return fmt.Errorf("%q is not a server address, expected something like %s", server, demoServer)
	}
	in, out := int(os.Stdin.Fd()), int(os.Stdout.Fd())
	if !term.IsTerminal(in) || !term.IsTerminal(out) {
		return errors.New("this needs an interactive terminal")
	}

	token, err := fetchToken(base.String())
	if err != nil {
		return fmt.Errorf("cannot reach %s: %w", base.Host, err)
	}
	ws := *base
	ws.Scheme = map[string]string{"https": "wss", "http": "ws"}[base.Scheme]
	ws.Path += "/ws"
	dialer := websocket.Dialer{
		Subprotocols:     []string{"tty"},
		HandshakeTimeout: 15 * time.Second,
		Proxy:            http.ProxyFromEnvironment,
	}
	conn, _, err := dialer.Dial(ws.String(), nil)
	if err != nil {
		return fmt.Errorf("cannot open the console on %s: %w", base.Host, err)
	}
	defer conn.Close()

	cols, rows, err := term.GetSize(out)
	if err != nil {
		cols, rows = 120, 40
	}
	saved, err := term.MakeRaw(in)
	if err != nil {
		return err
	}
	defer func() {
		term.Restore(in, saved)
		os.Stdout.WriteString(resetScreen)
	}()

	// gorilla/websocket allows one writer at a time; everything goes through here.
	var mu sync.Mutex
	write := func(kind int, payload []byte) error {
		mu.Lock()
		defer mu.Unlock()
		return conn.WriteMessage(kind, payload)
	}
	frame := func(kind byte, payload []byte) error {
		return write(websocket.BinaryMessage, append([]byte{kind}, payload...))
	}

	hello, _ := json.Marshal(map[string]any{"AuthToken": token, "columns": cols, "rows": rows})
	if err := write(websocket.BinaryMessage, hello); err != nil {
		return err
	}

	resized := make(chan os.Signal, 1)
	signal.Notify(resized, syscall.SIGWINCH)
	defer signal.Stop(resized)
	go func() {
		for range resized {
			if c, r, err := term.GetSize(out); err == nil {
				size, _ := json.Marshal(map[string]int{"columns": c, "rows": r})
				frame(msgResize, size)
			}
		}
	}()

	go func() {
		buf := make([]byte, 4096)
		for {
			n, err := os.Stdin.Read(buf)
			if n > 0 && frame(msgInput, buf[:n]) != nil {
				return
			}
			if err != nil {
				return
			}
		}
	}()

	go func() {
		for range time.Tick(25 * time.Second) {
			if write(websocket.PingMessage, nil) != nil {
				return
			}
		}
	}()

	for {
		_, msg, err := conn.ReadMessage()
		if err != nil {
			if websocket.IsCloseError(err, websocket.CloseNormalClosure, websocket.CloseGoingAway) {
				return nil
			}
			return fmt.Errorf("connection to %s lost: %w", base.Host, err)
		}
		if len(msg) > 1 && msg[0] == msgOutput {
			os.Stdout.Write(msg[1:])
		}
	}
}

func fetchToken(base string) (string, error) {
	client := http.Client{Timeout: 15 * time.Second}
	resp, err := client.Get(base + "/token")
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("server answered %s", resp.Status)
	}
	var body struct {
		Token string `json:"token"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		return "", errors.New("this address is not a Smooth Operator console")
	}
	return body.Token, nil
}
