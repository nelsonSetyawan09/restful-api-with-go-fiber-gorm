package tests

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"math/rand"
	"net/http"
	"os"
	"strconv"
	"testing"
	"time"
)

// ProductReq sama persis dengan request di API.
type ProductReq struct {
	Name        string   `json:"name" validate:"required,notblank,max=100"`
	Description string   `json:"description" validate:"required,notblank,min=5,max=500"`
	Price       int64    `json:"price" validate:"required,gt=0"`
	Stock       *int     `json:"stock" validate:"required,gte=0"`
	ImageURL    []string `json:"image_url" validate:"required,dive,url"`
}

// ====== Konfigurasi (bisa di-override lewat env) ======
//
//	BASE_URL      default http://localhost:8080/api
//	USER_COUNT    default 3   (jumlah user yang dibuat)
//	REGISTER_PATH default /auth/register
//	LOGIN_PATH    default /auth/login
//	PRODUCT_PATH  default /products
func env(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

var (
	baseURL      = env("BASE_URL", "http://localhost:8080/api")
	registerPath = env("REGISTER_PATH", "/auth/register")
	loginPath    = env("LOGIN_PATH", "/auth/login")
	productPath  = env("PRODUCT_PATH", "/products")
	client       = &http.Client{Timeout: 15 * time.Second}
	rng          = rand.New(rand.NewSource(time.Now().UnixNano()))
)

type testUser struct {
	Name     string `json:"name"`
	Email    string `json:"email"`
	Password string `json:"password"`
	Phone    string `json:"phone"`
	Address  string `json:"address"`
}

// ====== Helper HTTP ======

func doJSON(method, path, token string, body any) (int, []byte, error) {
	var payload []byte
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			return 0, nil, err
		}
		payload = b
	}

	for attempt := 1; ; attempt++ {
		req, err := http.NewRequest(method, baseURL+path, bytes.NewReader(payload))
		if err != nil {
			return 0, nil, err
		}
		req.Header.Set("Content-Type", "application/json")
		if token != "" {
			req.Header.Set("Authorization", "Bearer "+token)
		}

		res, err := client.Do(req)
		if err != nil {
			return 0, nil, err
		}
		data, _ := io.ReadAll(res.Body)
		res.Body.Close()

		// Kena rate limit: tunggu sesuai header Retry-After lalu coba lagi
		if res.StatusCode == http.StatusTooManyRequests && attempt < 5 {
			wait, err := strconv.Atoi(res.Header.Get("Retry-After"))
			if err != nil || wait <= 0 {
				wait = 60
			}
			fmt.Printf("rate limit, menunggu %d detik...\n", wait+1)
			time.Sleep(time.Duration(wait+1) * time.Second)
			continue
		}

		return res.StatusCode, data, nil
	}
}

// findToken mencari access token di response JSON dengan bentuk apa pun
// (mis. {"data":{"access_token":"..."}} atau {"token":"..."}).
func findToken(v any) string {
	switch t := v.(type) {
	case map[string]any:
		for _, k := range []string{"access_token", "accessToken", "token"} {
			if s, ok := t[k].(string); ok && s != "" {
				return s
			}
		}
		for _, child := range t {
			if s := findToken(child); s != "" {
				return s
			}
		}
	case []any:
		for _, child := range t {
			if s := findToken(child); s != "" {
				return s
			}
		}
	}
	return ""
}

// ====== Generator data acak ======

var (
	adjectives = []string{"Premium", "Classic", "Modern", "Compact", "Deluxe", "Eco", "Ultra", "Smart", "Portable", "Elegant"}
	nouns      = []string{"Kaos", "Sepatu", "Tas", "Jaket", "Topi", "Jam Tangan", "Botol Minum", "Headset", "Lampu Meja", "Dompet"}
)

func randomProduct() ProductReq {
	name := fmt.Sprintf("%s %s %d", adjectives[rng.Intn(len(adjectives))], nouns[rng.Intn(len(nouns))], rng.Intn(9000)+1000)
	stock := rng.Intn(500) // 0..499 (gte=0)

	imgCount := rng.Intn(3) + 1 // 1..3 gambar
	images := make([]string, imgCount)
	for i := range images {
		images[i] = fmt.Sprintf("https://picsum.photos/seed/%d/600/600", rng.Intn(1_000_000))
	}

	return ProductReq{
		Name:        name,
		Description: fmt.Sprintf("Deskripsi untuk %s. Kualitas bagus dan bergaransi.", name),
		Price:       int64(rng.Intn(990)+10) * 1000, // 10.000 .. 999.000
		Stock:       &stock,
		ImageURL:    images,
	}
}

func randomUser(i int) testUser {
	suffix := fmt.Sprintf("%d%d", time.Now().UnixNano()%1_000_000, i)
	return testUser{
		Name:     "Seed User " + suffix,
		Email:    fmt.Sprintf("seed_%s@test.com", suffix),
		Password: "Password123!",
		Phone:    "0812" + fmt.Sprintf("%08d", rng.Intn(100_000_000)),
		Address:  "Jl. Contoh No. " + strconv.Itoa(rng.Intn(200)+1) + ", Dumai",
	}
}

// ====== Test ======

// Jalankan dengan:
//
//	go test ./test -run TestSeedProductsPerUser -v
//	USER_COUNT=10 go test ./test -run TestSeedProductsPerUser -v
func TestSeedProductsPerUser(t *testing.T) {
	userCount := 20
	if v := os.Getenv("USER_COUNT"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil || n <= 0 {
			t.Fatalf("USER_COUNT tidak valid: %q", v)
		}
		userCount = n
	}

	for i := 1; i <= userCount; i++ {
		u := randomUser(i)

		t.Run(fmt.Sprintf("user_%d", i), func(t *testing.T) {
			// 1. Register
			status, body, err := doJSON(http.MethodPost, registerPath, "", u)
			if err != nil {
				t.Fatalf("register error: %v", err)
			}
			if status < 200 || status >= 300 {
				t.Fatalf("register gagal (%d): %s", status, body)
			}

			// 2. Login -> ambil token
			status, body, err = doJSON(http.MethodPost, loginPath, "", map[string]string{
				"email":    u.Email,
				"password": u.Password,
			})
			if err != nil {
				t.Fatalf("login error: %v", err)
			}
			if status < 200 || status >= 300 {
				t.Fatalf("login gagal (%d): %s", status, body)
			}
			var parsed any
			if err := json.Unmarshal(body, &parsed); err != nil {
				t.Fatalf("response login bukan JSON: %v", err)
			}
			token := findToken(parsed)
			if token == "" {
				t.Fatalf("token tidak ditemukan di response login: %s", body)
			}

			// 3. Buat 5..10 produk acak
			total := rng.Intn(6) + 5
			for p := 1; p <= total; p++ {
				prod := randomProduct()
				status, body, err := doJSON(http.MethodPost, productPath, token, prod)
				if err != nil {
					t.Fatalf("create product %d error: %v", p, err)
				}
				if status != http.StatusCreated && status != http.StatusOK {
					t.Fatalf("create product %d gagal (%d): %s", p, status, body)
				}
			}
			t.Logf("%s -> %d produk dibuat", u.Email, total)
		})
	}
}
