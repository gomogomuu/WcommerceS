package main

import (
	"bytes"
	"embed"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"mime/multipart"
	"net/http"
	"os"
	"strconv"
	"strings"

	"github.com/joho/godotenv"
)

//go:embed assets/*.jpg
var productImages embed.FS

type demoProduct struct {
	Name        string
	Description string
	Category    string
	Price       int64
	Stock       int

	Image string
}

var demoProducts = []demoProduct{
	{
		Name:        "Kipas Angin Berdiri 16 Inci",
		Description: "Kipas angin berdiri dengan 3 tingkat kecepatan, kepala berputar otomatis dan tinggi yang bisa diatur.\nHemat listrik, hanya 45 watt.",
		Category:    "elektronik",
		Price:       285000,
		Stock:       24,
		Image:       "kipas-angin.jpg",
	},
	{
		Name:        "Rice Cooker 1.8 Liter",
		Description: "Penanak nasi 1.8 liter dengan panci anti lengket dan fungsi penghangat otomatis. Cukup untuk 6-8 porsi.",
		Category:    "elektronik",
		Price:       349000,
		Stock:       15,
		Image:       "rice-cooker.jpg",
	},
	{
		Name:        "Headset Bluetooth Over Ear",
		Description: "Headset nirkabel dengan peredam bising pasif dan baterai tahan 30 jam. Termasuk kabel audio 3.5mm untuk mode kabel.",
		Category:    "elektronik",
		Price:       459000,
		Stock:       9,
		Image:       "headset.jpg",
	},
	{
		Name:        "Kaos Polos Katun Combed 30s",
		Description: "Kaos polos bahan katun combed 30s, jahitan rantai, tidak mudah melar. Tersedia ukuran M sampai XXL.",
		Category:    "fashion",
		Price:       79000,
		Stock:       60,
		Image:       "kaos.jpg",
	},
	{
		Name:        "Jaket Hoodie Fleece Basic",
		Description: "Hoodie bahan fleece tebal dengan kantong depan dan tali serut. Nyaman dipakai harian maupun olahraga ringan.",
		Category:    "fashion",
		Price:       189000,
		Stock:       32,
		Image:       "hoodie.jpg",
	},
	{
		Name:        "Sunscreen SPF 50 PA++++",
		Description: "Tabir surya ringan tanpa whitecast, cocok untuk kulit berminyak. Isi 40ml, sudah teruji dermatologis.",
		Category:    "kecantikan",
		Price:       89000,
		Stock:       48,
		Image:       "sunscreen.jpg",
	},
	{
		Name:        "Serum Vitamin C 20ml",
		Description: "Serum pencerah dengan 10% vitamin C stabil dan hyaluronic acid. Membantu menyamarkan noda bekas jerawat.",
		Category:    "kecantikan",
		Price:       129000,
		Stock:       27,
		Image:       "serum.jpg",
	},
	{
		Name:        "Kopi Arabika Gayo 200 gram",
		Description: "Biji kopi arabika Gayo single origin, sangrai medium. Tersedia dalam bentuk biji utuh maupun bubuk.",
		Category:    "makanan",
		Price:       68000,
		Stock:       40,
		Image:       "kopi.jpg",
	},
	{
		Name:        "Madu Hutan Murni 500ml",
		Description: "Madu hutan asli tanpa campuran gula, dipanen dari lebah liar. Cocok untuk menjaga daya tahan tubuh.",
		Category:    "makanan",
		Price:       115000,
		Stock:       18,
		Image:       "madu.jpg",
	},
	{
		Name:        "Matras Yoga Anti Slip 6mm",
		Description: "Matras yoga tebal 6mm dengan permukaan anti slip di kedua sisi. Sudah termasuk tali pengikat.",
		Category:    "olahraga",
		Price:       135000,
		Stock:       21,
		Image:       "matras-yoga.jpg",
	},
	{
		Name:        "Botol Minum Stainless 1 Liter",
		Description: "Botol minum stainless steel dinding ganda, menjaga suhu dingin 24 jam dan panas 12 jam. Bebas BPA.",
		Category:    "olahraga",
		Price:       98000,
		Stock:       35,
		Image:       "botol.jpg",
	},
	{
		Name:        "Set Toples Kedap Udara 5 Pcs",
		Description: "Lima toples penyimpanan dengan tutup kunci kedap udara. Aman untuk makanan kering seperti kopi, gula dan sereal.",
		Category:    "rumah-tangga",
		Price:       119000,
		Stock:       26,
		Image:       "toples.jpg",
	},
	{
		Name:        "Lampu Meja LED Dimmable",
		Description: "Lampu belajar LED dengan tiga tingkat kecerahan dan leher fleksibel. Sudah termasuk port USB untuk mengisi daya ponsel.",
		Category:    "rumah-tangga",
		Price:       165000,
		Stock:       14,
		Image:       "lampu-meja.jpg",
	},
}

func main() {
	if err := run(); err != nil {
		log.Fatalf("seed failed: %s", err)
	}
}

func run() error {
	if err := godotenv.Load(); err != nil {
		log.Printf(".env file not found, using system environment variables")
	}

	baseURL := strings.TrimSuffix(
		valueOrDefault("API_BASE_URL", "http://localhost:8090"),
		"/",
	)

	username := valueOrDefault("SEED_ADMIN_USERNAME", "admin")
	password := os.Getenv("SEED_ADMIN_PASSWORD")

	if password == "" {
		return fmt.Errorf(
			"SEED_ADMIN_PASSWORD is required so the seeder can sign in",
		)
	}

	token, err := login(baseURL, username, password)
	if err != nil {
		return err
	}

	existing, err := existingProductNames(baseURL)
	if err != nil {
		return err
	}

	created := 0

	for _, candidate := range demoProducts {
		if _, alreadyThere := existing[strings.ToLower(candidate.Name)]; alreadyThere {
			log.Printf("skip %q, it already exists", candidate.Name)
			continue
		}

		if err := createProduct(baseURL, token, candidate); err != nil {
			return err
		}

		log.Printf("created %q", candidate.Name)
		created++
	}

	log.Printf("done, %d product(s) created", created)

	return nil
}

func valueOrDefault(name string, fallback string) string {
	value := strings.TrimSpace(os.Getenv(name))

	if value == "" {
		return fallback
	}

	return value
}

func login(
	baseURL string,
	username string,
	password string,
) (string, error) {
	payload, err := json.Marshal(map[string]string{
		"username": username,
		"password": password,
	})
	if err != nil {
		return "", err
	}

	response, err := http.Post(
		baseURL+"/api/auth/login",
		"application/json",
		bytes.NewReader(payload),
	)
	if err != nil {
		return "", fmt.Errorf(
			"cannot reach the API at %s, is it running? %w",
			baseURL,
			err,
		)
	}
	defer response.Body.Close()

	if response.StatusCode != http.StatusOK {
		return "", fmt.Errorf(
			"login as %q failed: %s",
			username,
			readError(response.Body),
		)
	}

	var parsed struct {
		AccessToken string `json:"accessToken"`
		User        struct {
			Role string `json:"role"`
		} `json:"user"`
	}

	if err := json.NewDecoder(response.Body).Decode(&parsed); err != nil {
		return "", err
	}

	if parsed.User.Role != "admin" {
		return "", fmt.Errorf(
			"%q is not a seller account, so it cannot create products",
			username,
		)
	}

	return parsed.AccessToken, nil
}

func existingProductNames(baseURL string) (map[string]struct{}, error) {
	response, err := http.Get(baseURL + "/api/products")
	if err != nil {
		return nil, err
	}
	defer response.Body.Close()

	if response.StatusCode != http.StatusOK {
		return nil, fmt.Errorf(
			"cannot list products: %s",
			readError(response.Body),
		)
	}

	var parsed struct {
		Products []struct {
			Name string `json:"name"`
		} `json:"products"`
	}

	if err := json.NewDecoder(response.Body).Decode(&parsed); err != nil {
		return nil, err
	}

	names := make(map[string]struct{}, len(parsed.Products))

	for _, found := range parsed.Products {
		names[strings.ToLower(found.Name)] = struct{}{}
	}

	return names, nil
}

func createProduct(
	baseURL string,
	token string,
	candidate demoProduct,
) error {
	body := &bytes.Buffer{}
	form := multipart.NewWriter(body)

	fields := map[string]string{
		"name":        candidate.Name,
		"description": candidate.Description,
		"category":    candidate.Category,
		"price":       strconv.FormatInt(candidate.Price, 10),
		"stock":       strconv.Itoa(candidate.Stock),
	}

	for key, value := range fields {
		if err := form.WriteField(key, value); err != nil {
			return err
		}
	}

	photo, err := productImages.ReadFile("assets/" + candidate.Image)
	if err != nil {
		return fmt.Errorf("read bundled photo for %q: %w", candidate.Name, err)
	}

	imageWriter, err := form.CreateFormFile("image", candidate.Image)
	if err != nil {
		return err
	}

	if _, err := imageWriter.Write(photo); err != nil {
		return err
	}

	if err := form.Close(); err != nil {
		return err
	}

	request, err := http.NewRequest(
		http.MethodPost,
		baseURL+"/api/products",
		body,
	)
	if err != nil {
		return err
	}

	request.Header.Set("Authorization", "Bearer "+token)
	request.Header.Set("Content-Type", form.FormDataContentType())

	response, err := http.DefaultClient.Do(request)
	if err != nil {
		return err
	}
	defer response.Body.Close()

	if response.StatusCode != http.StatusCreated {
		return fmt.Errorf(
			"creating %q failed: %s",
			candidate.Name,
			readError(response.Body),
		)
	}

	return nil
}

func readError(body io.Reader) string {
	var parsed struct {
		Error string `json:"error"`
	}

	if err := json.NewDecoder(body).Decode(&parsed); err != nil || parsed.Error == "" {
		return "unexpected response from the API"
	}

	return parsed.Error
}
