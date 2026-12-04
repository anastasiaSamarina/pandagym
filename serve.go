// Локальный сервер для разработки: `go run serve.go` (порт по умолчанию 8000, можно `go run serve.go 8080`).
// Нужен, потому что браузер не запускает ES-модули с file://. Никаких зависимостей — только стандартная библиотека.
package main

import (
	"fmt"
	"log"
	"mime"
	"net"
	"net/http"
	"os"
)

func main() {
	port := "8000"
	if len(os.Args) > 1 {
		port = os.Args[1]
	}
	mime.AddExtensionType(".webmanifest", "application/manifest+json")
	mime.AddExtensionType(".ico", "image/x-icon")

	dir, _ := os.Getwd()
	fmt.Printf("Тренировки: http://localhost:%s  (папка: %s)\n", port, dir)
	for _, ip := range lanIPs() {
		fmt.Printf("  с телефона (тот же Wi-Fi): http://%s:%s\n", ip, port)
	}
	fmt.Println("Ctrl+C — остановить")

	log.Fatal(http.ListenAndServe(":"+port, noCache(http.FileServer(http.Dir(dir)))))
}

// При разработке кэш не нужен: правишь файл — обновляешь страницу, всегда свежая версия.
func noCache(h http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		h.ServeHTTP(w, r)
	})
}

func lanIPs() []string {
	var out []string
	ifaces, err := net.Interfaces()
	if err != nil {
		return out
	}
	for _, i := range ifaces {
		if i.Flags&net.FlagUp == 0 || i.Flags&net.FlagLoopback != 0 {
			continue
		}
		addrs, _ := i.Addrs()
		for _, a := range addrs {
			if ipn, ok := a.(*net.IPNet); ok && ipn.IP.To4() != nil {
				out = append(out, ipn.IP.String())
			}
		}
	}
	return out
}
