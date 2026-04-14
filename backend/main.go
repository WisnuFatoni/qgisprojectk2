package main

import (
	"fmt"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/golang-jwt/jwt/v5"
)

// Secret key buat JWT (Sebenernya harus disimpen di .env, tapi buat contoh kito taruh sini dulu)
var jwtSecret = []byte("rahasia-webgis-qgis")

func main() {
	app := fiber.New()

	// 1. Rute Publik (Siapapun pacak akses)
	app.Get("/", func(c *fiber.Ctx) error {
		return c.SendString("Wahh gila, backendku udah bisa auto reload nian GILAKKKK BOSSSS  HEMMMMMMMMM KELAZZZ BANGETT CIII!")
	})

	// 2. Rute Login buat dapetin Token JWT
	app.Post("/login", loginHandler)

	// 3. Rute Rahasia (Harus bawa Token JWT buat liat data kebun sawit)
	app.Get("/data-kebun", verifyToken, protectedHandler)

	fmt.Println("Server Fiber jalan di port 8080...")
	app.Listen(":8080")
}

// Fungsi untuk nge-generate JWT (Simulasi Login)
func loginHandler(c *fiber.Ctx) error {
	// Kagek di sini kamu tambahin logika ngecek username & password ke PostGIS

	// Bikin token JWT v5
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"username": "ptoni_devops",
		"role":     "admin",
		"exp":      time.Now().Add(time.Hour * 72).Unix(), // Expired dalam 3 hari
	})

	// Tanda tangani pake secret key
	t, err := token.SignedString(jwtSecret)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Gagal bikin token"})
	}

	return c.JSON(fiber.Map{"token": t})
}

// Middleware untuk ngecek validitas Token JWT v5
func verifyToken(c *fiber.Ctx) error {
	tokenString := c.Get("Authorization")

	if tokenString == "" {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "Akses ditolak! Token dak katek."})
	}

	// Buang tulisan "Bearer " di depan token (kalau ado)
	if len(tokenString) > 7 && tokenString[:7] == "Bearer " {
		tokenString = tokenString[7:]
	}

	// Parsing dan validasi token
	token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("metode enkripsi salah")
		}
		return jwtSecret, nil
	})

	if err != nil || !token.Valid {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "Token dak valid atau lah expired!"})
	}

	return c.Next() // Kalau valid, lanjut ke fungsi selanjutnyo
}

// Fungsi yang cuma pacak diakses kalau tokennyo valid
func protectedHandler(c *fiber.Ctx) error {
	return c.JSON(fiber.Map{
		"status": "Sukses",
		"data":   "Ini data koordinat rahasia kebun sawit dari PostGIS",
	})
}
