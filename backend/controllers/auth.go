package controllers

import (
	"context"
	"time"

	"github.com/wespalanca/video-chat/models"

	"github.com/gofiber/fiber/v3"
	"github.com/golang-jwt/jwt/v5"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"golang.org/x/crypto/bcrypt"
)

func Register(db *mongo.Database) fiber.Handler {
	return func(c fiber.Ctx) error {
		var body models.User
		if err := c.Bind().Body(body); err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"error": "Cannot parse JSON",
			})
		}

		// Hash password
		hashedPassword, err := bcrypt.GenerateFromPassword([]byte(body.Password), bcrypt.DefaultCost)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"error": "Failed to hash password",
			})
		}
		body.Password = string(hashedPassword)

		// Check if user exists
		collection := db.Collection("users")
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()

		count, _ := collection.CountDocuments(ctx, bson.M{"email": body.Email})
		if count > 0 {
			return c.Status(fiber.StatusConflict).JSON(fiber.Map{
				"error": "Email already exists",
			})
		}

		// Insert user
		_, err = collection.InsertOne(ctx, body)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"error": "Failed to create user",
			})
		}

		body.Password = "" // don’t send password back
		return c.Status(fiber.StatusCreated).JSON(body)
	}
}
func LogIn(db *mongo.Database) fiber.Handler {
	return func(c fiber.Ctx) error {
		// Parse request body
		var body struct {
			Email    string `json:"email"`
			Password string `json:"password"`
		}
		if err := c.Bind().Body(body); err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"error": "Cannot parse JSON",
			})
		}

		// Find user in DB
		collection := db.Collection("users")
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()

		var user models.User
		err := collection.FindOne(ctx, bson.M{"email": body.Email}).Decode(&user)
		if err != nil {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"error": "Invalid email or password",
			})
		}

		// Compare password
		if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(body.Password)); err != nil {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"error": "Invalid email or password",
			})
		}

		// Create JWT token
		token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
			"userId": user.ID,
			"exp":    time.Now().Add(time.Hour * 24).Unix(), // token expires in 24h
		})

		// Sign token with secret
		secret := "your_jwt_secret" // replace with os.Getenv("JWT_SECRET") in production
		tokenString, err := token.SignedString([]byte(secret))
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"error": "Failed to create token",
			})
		}

		user.Password = "" // remove password before sending back

		return c.JSON(fiber.Map{
			"user":  user,
			"token": tokenString,
		})
	}
}
