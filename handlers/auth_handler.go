package handlers

import (
	"os"
	"regexp"
	"time"

	"shop-api/database"
	"shop-api/models"

	"github.com/gofiber/fiber/v2"
	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

type AuthRequest struct {
	NationalCode string `json:"national_code"`
	Password     string `json:"password"`
}

func isValidNationalCode(code string) bool {
	match, _ := regexp.MatchString(`^\d{11}$`, code)
	return match
}

func Signup(c *fiber.Ctx) error {
	var req AuthRequest

	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{
			"error": "invalid request body",
		})
	}

	if !isValidNationalCode(req.NationalCode) {
		return c.Status(400).JSON(fiber.Map{
			"error": "national_code must be exactly 11 digits",
		})
	}

	if len(req.Password) < 6 {
		return c.Status(400).JSON(fiber.Map{
			"error": "password must be at least 6 characters",
		})
	}

	var existingUser models.User
	result := database.DB.Where("national_code = ?", req.NationalCode).First(&existingUser)

	if result.Error == nil {
		return c.Status(409).JSON(fiber.Map{
			"error": "user already exists",
		})
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)

	if err != nil {
		return c.Status(500).JSON(fiber.Map{
			"error": "could not hash password",
		})
	}

	user := models.User{
		NationalCode: req.NationalCode,
		Password:     string(hashedPassword),
	}

	database.DB.Create(&user)

	return c.Status(201).JSON(fiber.Map{
		"message":       "user created successfully",
		"id":            user.ID,
		"national_code": user.NationalCode,
	})
}

func Login(c *fiber.Ctx) error {
	var req AuthRequest

	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{
			"error": "invalid request body",
		})
	}

	var user models.User

	result := database.DB.Where("national_code = ?", req.NationalCode).First(&user)

	if result.Error != nil {
		return c.Status(401).JSON(fiber.Map{
			"error": "invalid national_code or password",
		})
	}

	err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.Password))

	if err != nil {
		return c.Status(401).JSON(fiber.Map{
			"error": "invalid national_code or password",
		})
	}

	secret := os.Getenv("JWT_SECRET")

	if secret == "" {
		secret = "dev-secret"
	}

	claims := jwt.MapClaims{
		"user_id":       user.ID,
		"national_code": user.NationalCode,
		"exp":           time.Now().Add(time.Hour * 24).Unix(),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	tokenString, err := token.SignedString([]byte(secret))

	if err != nil {
		return c.Status(500).JSON(fiber.Map{
			"error": "could not create token",
		})
	}

	return c.Status(200).JSON(fiber.Map{
		"message": "login successful",
		"token":   tokenString,
	})
}