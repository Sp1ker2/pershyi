package main

import (
	"context"
	"embed"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io/fs"
	"log"
	"math/rand/v2"
	"net"
	"net/http"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"pershyi/server/internal/brain"
	"pershyi/server/internal/pack"
	"pershyi/server/internal/room"
)

//go:embed all:web
var site embed.FS

func main() {
	addr := flag.String("addr", ":8240", "address to listen on")
	flag.Parse()
	base, err := pack.Load()
	if err != nil {
		log.Fatal(err)
	}
	network, err := brain.Load()
	if err != nil {
		log.Fatal(err)
	}
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	rooms := room.New(base, think(ctx, network))
	go rooms.Run(ctx)
	server := &http.Server{Addr: *addr, Handler: routes(rooms), ReadHeaderTimeout: 5 * time.Second, IdleTimeout: 2 * time.Minute, MaxHeaderBytes: 16 << 10}
	go func() {
		<-ctx.Done()
		limit, done := context.WithTimeout(context.Background(), 3*time.Second)
		defer done()
		server.Shutdown(limit)
	}()
	_, port, _ := strings.Cut(*addr, ":")
	fmt.Println("Гра: http://localhost:" + port)
	for _, a := range addresses() {
		fmt.Println("Для телефонів у цьому Wi-Fi: http://" + a + ":" + port)
		fmt.Println("Для телевізора:              http://" + a + ":" + port + "/tv")
	}
	if err := server.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) {
		log.Fatal(err)
	}
}

// think keeps a stock of made-up words, so that nobody waits for the network.
func think(ctx context.Context, n *brain.Net) func() (brain.Joke, bool) {
	stock := make(chan brain.Joke, 40)
	go func() {
		r := rand.New(rand.NewPCG(rand.Uint64(), rand.Uint64()))
		for ctx.Err() == nil {
			if j, ok := n.Joke(r); ok {
				select {
				case stock <- j:
				case <-ctx.Done():
				}
			}
		}
	}()
	return func() (brain.Joke, bool) {
		select {
		case j := <-stock:
			return j, true
		case <-time.After(1500 * time.Millisecond):
			return brain.Joke{}, false
		}
	}
}

// addresses are those of this computer in the home network.
func addresses() []string {
	out, all := []string{}, []net.Addr{}
	if list, err := net.InterfaceAddrs(); err == nil {
		all = list
	}
	for _, a := range all {
		if ip, ok := a.(*net.IPNet); ok && ip.IP.IsPrivate() && ip.IP.To4() != nil {
			out = append(out, ip.IP.String())
		}
	}
	return out
}

func routes(rooms *room.Rooms) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/rooms", rooms.Create)
	mux.HandleFunc("POST /api/rooms/{code}/players", rooms.Join)
	mux.HandleFunc("POST /api/rooms/{code}/pack", rooms.Pack)
	mux.HandleFunc("GET /api/rooms/{code}/ws", rooms.Socket)
	mux.HandleFunc("GET /api/rooms/{code}/screens", rooms.Waiting)
	mux.HandleFunc("POST /api/rooms/{code}/screens", rooms.Let)
	mux.HandleFunc("POST /api/screens", rooms.Wait)
	mux.HandleFunc("GET /api/screens", rooms.Ask)
	mux.Handle("GET /tv", http.RedirectHandler("/#/tv", http.StatusFound)) // short, to be typed with a remote control
	mux.HandleFunc("GET /api/here", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]any{"addresses": addresses()})
	})
	files, _ := fs.Sub(site, "web")
	mux.Handle("GET /", http.FileServerFS(files))
	guard := http.NewCrossOriginProtection()
	return guard.Handler(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("Content-Security-Policy", "default-src 'self'; style-src 'self' 'unsafe-inline'; img-src 'self' data:; connect-src 'self'; object-src 'none'; base-uri 'none'; form-action 'none'; frame-ancestors 'none'")
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("Referrer-Policy", "no-referrer")
		if strings.HasPrefix(r.URL.Path, "/assets/") {
			h.Set("Cache-Control", "public, max-age=31536000, immutable")
		} else {
			h.Set("Cache-Control", "no-cache")
		}
		mux.ServeHTTP(w, r)
	}))
}
