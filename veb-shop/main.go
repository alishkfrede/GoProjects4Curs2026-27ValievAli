package main

import (
	"context"
	"embed"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"sync"
	"time"
)

//go:embed index.html style.css
var content embed.FS

type Product struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Price string `json:"price"`
	Img   string `json:"img"`
}

type Store struct {
	mu          sync.Mutex
	cart        map[string]Product
	// Теперь мы храним не таймеры, а функции отмены контекста
	cancelFuncs map[string]context.CancelFunc 
}

var (
	store = Store{
		cart:        make(map[string]Product),
		cancelFuncs: make(map[string]context.CancelFunc),
	}
	catalog = []Product{
		{ID: "1", Name: "Смартфон", Price: "49 990 ₽", Img: "https://placehold.co/150x150/EEE/31343C?text=Phone"},
		{ID: "2", Name: "Ноутбук", Price: "89 990 ₽", Img: "https://placehold.co/150x150/EEE/31343C?text=Laptop"},
		{ID: "3", Name: "Наушники", Price: "12 990 ₽", Img: "https://placehold.co/150x150/EEE/31343C?text=Headphones"},
		{ID: "4", Name: "Клавиатура", Price: "5 990 ₽", Img: "https://placehold.co/150x150/EEE/31343C?text=Keyboard"},
	}
)

// Вспомогательная функция для поиска товара
func getProduct(id string) Product {
	for _, p := range catalog {
		if p.ID == id {
			return p
		}
	}
	return Product{}
}

func handleCatalog(w http.ResponseWriter, r *http.Request) {
	type CatalogResponse struct {
		Product
		InCart  bool `json:"inCart"`
		Pending bool `json:"pending"`
	}

	store.mu.Lock()
	defer store.mu.Unlock()

	res := make([]CatalogResponse, 0)
	for _, p := range catalog {
		_, inCart := store.cart[p.ID]
		_, pending := store.cancelFuncs[p.ID] // Проверяем, есть ли активная функция отмены
		res = append(res, CatalogResponse{
			Product: p,
			InCart:  inCart,
			Pending: pending,
		})
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(res)
}

func handleCart(w http.ResponseWriter, r *http.Request) {
	store.mu.Lock()
	defer store.mu.Unlock()
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(store.cart)
}

// --- ГЛАВНОЕ ИСПРАВЛЕНИЕ ЗДЕСЬ ---
func handleAdd(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("id")
	product := getProduct(id)
	if product.ID == "" {
		http.Error(w, "Товар не найден", 404)
		return
	}

	store.mu.Lock()
	// Проверки на дубликаты
	if _, exists := store.cart[id]; exists {
		store.mu.Unlock()
		w.WriteHeader(http.StatusConflict)
		return
	}
	if _, exists := store.cancelFuncs[id]; exists {
		store.mu.Unlock()
		w.WriteHeader(http.StatusTooManyRequests)
		return
	}

	// СОЗДАЕМ НЕЗАВИСИМЫЙ КОНТЕКСТ (а не берем r.Context())
	// context.Background() означает, что горутина будет жить, пока мы ее сами не остановим
	ctx, cancel := context.WithCancel(context.Background())
	
	// Сохраняем функцию отмены, чтобы можно было прервать горутину вручную
	store.cancelFuncs[id] = cancel
	store.mu.Unlock()

	go func() {
		defer func() {
			store.mu.Lock()
			delete(store.cancelFuncs, id) // Убираем флаг pending
			store.mu.Unlock()
			cancel() // Освобождаем ресурсы контекста
		}()

		// Ждем 5 секунд или отмены
		select {
		case <-time.After(5 * time.Second):
			// Время вышло - добавляем
			store.mu.Lock()
			store.cart[id] = product
			store.mu.Unlock()
			log.Printf("✅ Товар %s УСПЕШНО добавлен в корзину\n", product.Name)

		case <-ctx.Done():
			// Горутину прервали (например, через /api/clear)
			log.Printf("🛑 Горутина для %s ПРЕРВАНА\n", product.Name)
		}
	}()

	w.WriteHeader(http.StatusAccepted)
	w.Write([]byte("Таймер запущен"))
}

// Очистка корзины (и отмена всех активных горутин)
func handleClear(w http.ResponseWriter, r *http.Request) {
	store.mu.Lock()
	defer store.mu.Unlock()
	
	// Отменяем все активные горутины
	for id, cancel := range store.cancelFuncs {
		cancel() // Вызываем функцию отмены
		delete(store.cancelFuncs, id)
	}
	
	store.cart = make(map[string]Product)
	w.WriteHeader(http.StatusOK)
}

func main() {
	http.Handle("/", http.FileServer(http.FS(content)))
	http.HandleFunc("/api/catalog", handleCatalog)
	http.HandleFunc("/api/cart", handleCart)
	http.HandleFunc("/api/add", handleAdd)
	http.HandleFunc("/api/clear", handleClear)

	fmt.Println("🚀 Магазин запущен: http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}