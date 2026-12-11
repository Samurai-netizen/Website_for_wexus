// Команда loadtest — простой нагрузочный тест для проверки NFR-01
// (время ответа API < 300 мс для 95 % запросов).
//
//	go run ./cmd/loadtest -base http://localhost:8080 -n 2000 -c 20 \
//	    -admin admin@wexus.local -password '...'
package main

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"net/http"
	"net/http/cookiejar"
	"os"
	"sort"
	"sync"
	"time"
)

func main() {
	base := flag.String("base", "http://localhost:8080", "адрес API")
	n := flag.Int("n", 2000, "запросов на каждый сценарий")
	c := flag.Int("c", 20, "одновременных клиентов")
	admin := flag.String("admin", "", "e-mail администратора (для сценария списка заявок)")
	pass := flag.String("password", "", "пароль администратора")
	flag.Parse()

	jar, _ := cookiejar.New(nil)
	client := &http.Client{Jar: jar, Timeout: 10 * time.Second, Transport: &http.Transport{MaxIdleConnsPerHost: *c}}

	scenarios := []struct{ name, path string }{
		{"GET /api/public/config", "/api/public/config"},
		{"GET /api/health", "/api/health"},
	}
	if *admin != "" {
		body, _ := json.Marshal(map[string]string{"email": *admin, "password": *pass})
		res, err := client.Post(*base+"/api/auth/login", "application/json", bytes.NewReader(body))
		if err != nil || res.StatusCode != 200 {
			fmt.Fprintln(os.Stderr, "вход не удался:", err, res)
			os.Exit(1)
		}
		res.Body.Close()
		scenarios = append(scenarios,
			struct{ name, path string }{"GET /api/admin/requests (поиск, страница)", "/api/admin/requests?q=test&per_page=20"},
			struct{ name, path string }{"GET /api/admin/stats", "/api/admin/stats?days=30"})
	}

	fmt.Printf("%-44s %6s %8s %8s %8s %8s %6s\n", "Сценарий", "N", "p50, мс", "p95, мс", "p99, мс", "max, мс", "ошибок")
	for _, s := range scenarios {
		lat := make([]time.Duration, 0, *n)
		var mu sync.Mutex
		errs := 0
		jobs := make(chan struct{})
		var wg sync.WaitGroup
		for w := 0; w < *c; w++ {
			wg.Add(1)
			go func() {
				defer wg.Done()
				for range jobs {
					t0 := time.Now()
					res, err := client.Get(*base + s.path)
					d := time.Since(t0)
					mu.Lock()
					if err != nil || res.StatusCode != 200 {
						errs++
					} else {
						lat = append(lat, d)
					}
					mu.Unlock()
					if err == nil {
						res.Body.Close()
					}
				}
			}()
		}
		for i := 0; i < *n; i++ {
			jobs <- struct{}{}
		}
		close(jobs)
		wg.Wait()
		sort.Slice(lat, func(i, j int) bool { return lat[i] < lat[j] })
		pct := func(p float64) float64 {
			if len(lat) == 0 {
				return 0
			}
			return float64(lat[int(float64(len(lat)-1)*p)].Microseconds()) / 1000
		}
		fmt.Printf("%-44s %6d %8.1f %8.1f %8.1f %8.1f %6d\n", s.name, *n, pct(0.5), pct(0.95), pct(0.99), pct(1), errs)
	}
}
