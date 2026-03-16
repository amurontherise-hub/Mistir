package controllers

import (
	"context"
	"net/http"
	"time"

	"mistir/db"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

type SignupRequest struct {
	Username     string `json:"username"`
	Password     string `json:"password"`
	Birthdate    string `json:"birthdate"`
	UniversityID int    `json:"university_id"`
}

var jwtSecret = []byte("jcfnkrnkdk.lmcdsnfvsjuarfh3e88763879p84riofhvsldjk")

// Login godoc
// @Summary User login
// @Description Authenticate user and return JWT token
// @Tags auth
// @Accept json
// @Produce json
// @Param request body object{username=string,password=string} true "Login credentials"
// @Success 200 {object} object{token=string}
// @Failure 401 {object} object{error=string}
// @Router /login [post]
func Login(c *gin.Context) {

	var req struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}

	if err := c.BindJSON(&req); err != nil {
		c.JSON(400, gin.H{"error": "invalid request"})
		return
	}

	var userID int
	var passwordHash string

	err := db.DB.QueryRow(context.Background(),
		"SELECT id, password_hash FROM users WHERE username=$1",
		req.Username).Scan(&userID, &passwordHash)

	if err != nil {
		c.JSON(401, gin.H{"error": "invalid username or password"})
		return
	}

	// compare password
	err = bcrypt.CompareHashAndPassword([]byte(passwordHash), []byte(req.Password))

	if err != nil {
		c.JSON(401, gin.H{"error": "invalid username or password"})
		return
	}

	// create token
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"user_id": userID,
		"exp":     time.Now().Add(time.Hour * 72).Unix(),
	})

	tokenString, err := token.SignedString(jwtSecret)

	if err != nil {
		c.JSON(500, gin.H{"error": "token creation failed"})
		return
	}

	c.JSON(200, gin.H{
		"token": tokenString,
	})
}

// Signup godoc
// @Summary User registration
// @Description Register a new user account
// @Tags auth
// @Accept json
// @Produce json
// @Param request body SignupRequest true "User registration data"
// @Success 200 {object} object{status=string}
// @Failure 400 {object} object{error=string}
// @Failure 403 {object} object{error=string}
// @Router /signup [post]
func Signup(c *gin.Context) {

	var req SignupRequest

	if err := c.BindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request"})
		return
	}

	// check age
	birthdate, err := time.Parse("2006-01-02", req.Birthdate)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid birthdate"})
		return
	}

	if time.Now().Year()-birthdate.Year() < 18 {
		c.JSON(http.StatusForbidden, gin.H{"error": "must be 18+"})
		return
	}

	// hash password
	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "password hashing failed"})
		return
	}

	// insert user
	_, err = db.DB.Exec(context.Background(),
		"INSERT INTO users (username, password_hash, birthdate, university_id) VALUES ($1,$2,$3,$4)",
		req.Username, string(hash), birthdate, req.UniversityID)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "username may already exist"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"status": "account created"})
}
