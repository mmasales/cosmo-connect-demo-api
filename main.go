package main

import (
	"encoding/json"
	"log"
	"net/http"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"
)

type Product struct {
	ID          int     `json:"id"`
	Name        string  `json:"name"`
	Price       float64 `json:"price"`
	Description string  `json:"description"`
	Inventory   int     `json:"inventory"`
}

var (
	mu       sync.RWMutex
	nextID   = 6
	products = map[int]Product{
		1: {ID: 1, Name: "Wireless Headphones", Price: 99.99, Description: "Over-ear noise cancelling headphones", Inventory: 250},
		2: {ID: 2, Name: "Mechanical Keyboard", Price: 149.99, Description: "TKL layout with Cherry MX switches", Inventory: 120},
		3: {ID: 3, Name: "USB-C Hub", Price: 49.99, Description: "7-in-1 hub with 4K HDMI and 100W PD", Inventory: 430},
		4: {ID: 4, Name: "Webcam 4K", Price: 199.99, Description: "4K 30fps webcam with built-in mic", Inventory: 85},
		5: {ID: 5, Name: "Desk Mat XL", Price: 34.99, Description: "900x400mm stitched-edge desk mat", Inventory: 600},
	}
)

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("/products", productsHandler)
	mux.HandleFunc("/products/", productHandler)
	mux.HandleFunc("/health", healthHandler)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("Cosmo Connect demo API running on :%s", port)
	if err := http.ListenAndServe(":"+port, withCORS(withLogger(mux))); err != nil {
		log.Fatal(err)
	}
}

func productsHandler(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		mu.RLock()
		list := make([]Product, 0, len(products))
		for _, p := range products {
			list = append(list, p)
		}
		mu.RUnlock()
		writeJSON(w, http.StatusOK, list)

	case http.MethodPost:
		var input struct {
			Name        string  `json:"name"`
			Price       float64 `json:"price"`
			Description string  `json:"description"`
			Inventory   int     `json:"inventory"`
		}
		if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
			writeError(w, http.StatusBadRequest, "invalid request body")
			return
		}
		if input.Name == "" {
			writeError(w, http.StatusBadRequest, "name is required")
			return
		}
		mu.Lock()
		p := Product{
			ID:          nextID,
			Name:        input.Name,
			Price:       input.Price,
			Description: input.Description,
			Inventory:   input.Inventory,
		}
		products[nextID] = p
		nextID++
		mu.Unlock()
		writeJSON(w, http.StatusCreated, p)

	default:
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
	}
}

func productHandler(w http.ResponseWriter, r *http.Request) {
	idStr := strings.TrimPrefix(r.URL.Path, "/products/")
	id, err := strconv.Atoi(idStr)
	if err != nil || id < 1 {
		writeError(w, http.StatusBadRequest, "invalid product id")
		return
	}

	switch r.Method {
	case http.MethodGet:
		mu.RLock()
		p, ok := products[id]
		mu.RUnlock()
		if !ok {
			writeError(w, http.StatusNotFound, "product not found")
			return
		}
		writeJSON(w, http.StatusOK, p)

	case http.MethodPut:
		var input struct {
			Name        string  `json:"name"`
			Price       float64 `json:"price"`
			Description string  `json:"description"`
			Inventory   int     `json:"inventory"`
		}
		if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
			writeError(w, http.StatusBadRequest, "invalid request body")
			return
		}
		if input.Name == "" {
			writeError(w, http.StatusBadRequest, "name is required")
			return
		}
		mu.Lock()
		if _, ok := products[id]; !ok {
			mu.Unlock()
			writeError(w, http.StatusNotFound, "product not found")
			return
		}
		p := Product{ID: id, Name: input.Name, Price: input.Price, Description: input.Description, Inventory: input.Inventory}
		products[id] = p
		mu.Unlock()
		writeJSON(w, http.StatusOK, p)

	case http.MethodPatch:
		mu.Lock()
		p, ok := products[id]
		if !ok {
			mu.Unlock()
			writeError(w, http.StatusNotFound, "product not found")
			return
		}
		var patch map[string]interface{}
		if err := json.NewDecoder(r.Body).Decode(&patch); err != nil {
			mu.Unlock()
			writeError(w, http.StatusBadRequest, "invalid request body")
			return
		}
		if v, ok := patch["name"].(string); ok {
			p.Name = v
		}
		if v, ok := patch["price"].(float64); ok {
			p.Price = v
		}
		if v, ok := patch["description"].(string); ok {
			p.Description = v
		}
		if v, ok := patch["inventory"].(float64); ok {
			p.Inventory = int(v)
		}
		products[id] = p
		mu.Unlock()
		writeJSON(w, http.StatusOK, p)

	case http.MethodDelete:
		mu.Lock()
		if _, ok := products[id]; !ok {
			mu.Unlock()
			writeError(w, http.StatusNotFound, "product not found")
			return
		}
		delete(products, id)
		mu.Unlock()
		w.WriteHeader(http.StatusNoContent)

	default:
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
	}
}

func healthHandler(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok", "service": "cosmo-connect-demo-api"})
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}

func withCORS(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func withLogger(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		next.ServeHTTP(w, r)
		log.Printf("%s %s %s", r.Method, r.URL.Path, time.Since(start))
	})
}
