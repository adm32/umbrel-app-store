// LED Control – control Lotus Lantern (ELK-BLEDOM) LED strips from any browser.
//
// One program on a PC with Bluetooth: it talks to the strips over Bluetooth Low Energy and serves
// the control page to every phone and computer at home (PORT, no password) and, with the app's
// password, from anywhere through a tunnel (REMOTE_PORT). Settings live in strips.json and
// auth.json in the data folder (Windows: %AppData%\LED Control).
package main

import (
	"bufio"
	"context"
	"errors"
	"flag"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"runtime"
	"syscall"
	"time"
)

const version = "1.1.0"

func main() {
	demo := flag.Bool("demo", false, "pretend radio with two strips, to try the page without Bluetooth")
	noBrowser := flag.Bool("no-browser", false, "don't open the browser on start")
	port := flag.String("port", env("PORT", "4820"), "home-network port (no password)")
	remotePort := flag.String("remote-port", env("REMOTE_PORT", "4821"), "port with the app's password, for a tunnel; 0 turns it off")
	dataDir := flag.String("data", env("DATA_DIR", ""), "data folder")
	flag.Parse()

	if *dataDir == "" {
		*dataDir = defaultDataDir(*demo)
	}
	if *remotePort == "0" || *remotePort == "off" || *remotePort == *port {
		*remotePort = ""
	}

	// The home port doubles as a "already running?" check.
	ln, err := net.Listen("tcp", ":"+*port)
	if err != nil {
		if errors.Is(err, syscall.EADDRINUSE) || isAddrInUse(err) {
			fmt.Println("LED Control is already running. Opening it in your browser...")
			openBrowser("http://localhost:" + *port)
			time.Sleep(2 * time.Second)
			return
		}
		fatal("can't open port %s: %v", *port, err)
	}

	store, err := openStore(*dataDir)
	if err != nil {
		fatal("data folder: %v", err)
	}
	auth, err := openAuth(*dataDir)
	if err != nil {
		fatal("password file: %v", err)
	}
	var radio Radio
	if *demo {
		radio = newDemoRadio()
	} else {
		radio = newRadio()
	}
	s := &server{m: newManager(radio, store), auth: auth, port: *port, remotePort: *remotePort}

	mux := http.NewServeMux()
	s.routes(mux)
	mux.Handle("/", staticHandler())
	handler := secure(s.guard(mux))

	servers := []*http.Server{newServer(*port, handler)}
	listeners := []net.Listener{ln}
	if *remotePort != "" {
		rl, err := net.Listen("tcp", ":"+*remotePort)
		if err != nil {
			log.Printf("remote port %s: %v (remote access is off)", *remotePort, err)
			s.remotePort = ""
		} else {
			servers = append(servers, newServer(*remotePort, handler))
			listeners = append(listeners, rl)
		}
	}

	go func() {
		ch := make(chan os.Signal, 1)
		signal.Notify(ch, syscall.SIGTERM, os.Interrupt)
		<-ch
		store.flush()
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		for _, srv := range servers {
			srv.Shutdown(ctx)
		}
		os.Exit(0)
	}()

	banner(*port, *dataDir, *demo, s.m.btErr)
	errc := make(chan error, len(servers))
	for i, srv := range servers {
		go func(srv *http.Server, l net.Listener) { errc <- srv.Serve(l) }(srv, listeners[i])
	}
	if !*noBrowser {
		openBrowser("http://localhost:" + *port)
	}
	if err := <-errc; err != nil && err != http.ErrServerClosed {
		fatal("%v", err)
	}
}

func banner(port, dataDir string, demo bool, btErr string) {
	fmt.Printf("\n  LED Control %s\n\n", version)
	if demo {
		fmt.Println("  DEMO MODE: no real Bluetooth, two pretend strips.")
	}
	if btErr != "" {
		fmt.Printf("  Bluetooth problem: %s\n", btErr)
	}
	fmt.Printf("  On this PC:        http://localhost:%s\n", port)
	for _, u := range lanURLs(port) {
		fmt.Printf("  On your phone:     %s\n", u)
	}
	fmt.Printf("  Settings folder:   %s\n\n", dataDir)
	fmt.Println("  Keep this window open (you can minimise it). Close it to stop LED Control.")
	fmt.Println()
}

func defaultDataDir(demo bool) string {
	if demo {
		return filepath.Join(os.TempDir(), "led-control-demo")
	}
	if d, err := os.UserConfigDir(); err == nil {
		return filepath.Join(d, "LED Control")
	}
	return "led-control-data"
}

func isAddrInUse(err error) bool {
	var se *os.SyscallError
	if errors.As(err, &se) {
		// WSAEADDRINUSE on Windows
		if errno, ok := se.Err.(syscall.Errno); ok && errno == 10048 {
			return true
		}
	}
	return false
}

// fatal prints the problem; on Windows it waits, so a double-clicked window doesn't vanish.
func fatal(format string, a ...any) {
	fmt.Printf("\n  LED Control could not start: "+format+"\n", a...)
	if runtime.GOOS == "windows" {
		fmt.Println("\n  Press Enter to close.")
		done := make(chan struct{})
		go func() { bufio.NewReader(os.Stdin).ReadString('\n'); close(done) }()
		select {
		case <-done:
		case <-time.After(5 * time.Minute):
		}
	}
	os.Exit(1)
}

func newServer(port string, h http.Handler) *http.Server {
	return &http.Server{
		Addr:              ":" + port,
		Handler:           h,
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      60 * time.Second,
		IdleTimeout:       120 * time.Second,
	}
}

func secure(h http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hd := w.Header()
		hd.Set("X-Content-Type-Options", "nosniff")
		hd.Set("Referrer-Policy", "no-referrer")
		hd.Set("X-Frame-Options", "DENY")
		hd.Set("Content-Security-Policy", "default-src 'self'; img-src 'self' data:; style-src 'self' 'unsafe-inline'; script-src 'self'; connect-src 'self'; base-uri 'none'; form-action 'self'; frame-ancestors 'none'")
		h.ServeHTTP(w, r)
	})
}

func env(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}
