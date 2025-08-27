package main

import (
	"context"
	"crypto/sha1"
	"encoding/hex"
	"fmt"
	"log"

	"github.com/gofiber/fiber/v2"
	"github.com/redis/go-redis/v9"
)

var rdb *redis.Client
var ctx = context.Background()

func main() {
	// coba connect redis
	rdb = redis.NewClient(&redis.Options{
		Addr: "localhost:6379", // default redis
		// Password: "", // klo ada password isi disini
		DB: 0,
	})

	// fiber app
	app := fiber.New()

	// endpoint login
	app.Post("/login", func(c *fiber.Ctx) error {
		var body map[string]string
		if err := c.BodyParser(&body); err != nil {
			fmt.Println("gagal parse body", err)
			return c.Status(400).SendString("bad request")
		}

		username := body["username"]
		pass := body["password"]

		if username == "" || pass == "" {
			return c.Status(400).JSON(fiber.Map{"err": "username/password kosong"})
		}

		key := "login_" + username
		data, err := rdb.HGetAll(ctx, key).Result()
		if err != nil {
			fmt.Println("redis error:", err)
			return c.Status(500).JSON(fiber.Map{"err": "server err"})
		}

		if len(data) == 0 {
			return c.Status(404).JSON(fiber.Map{"err": "user ga ada"})
		}

		// hash pass pake sha1
		h := sha1.New()
		h.Write([]byte(pass))
		passHash := hex.EncodeToString(h.Sum(nil))

		if passHash != data["password"] {
			return c.Status(401).JSON(fiber.Map{"err": "password salah"})
		}

		// sukses login
		return c.JSON(fiber.Map{
			"msg":      "login ok",
			"realname": data["realname"],
			"email":    data["email"],
		})
	})

	fmt.Println("server jalan di :3000 ...")
	log.Fatal(app.Listen(":3000"))
}
