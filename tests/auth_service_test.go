package tests

import (
	"bytes"
	"encoding/json"
	"log"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	config "github.com/4512028/auth-service/configs"
	"github.com/4512028/auth-service/database"
	"github.com/4512028/auth-service/internal/model"
	approuter "github.com/4512028/auth-service/internal/router"
	"github.com/joho/godotenv"
	"github.com/stretchr/testify/assert"
)

// Global variables for tokens and user credentials
const (
	TestEmail    = "integration@test.com"
	TestPassword = "SecurePass123"
)

var (
	router           http.Handler
	testConfig       config.Config
	testAccessToken  string
	testRefreshToken string
)

// TestMain sets up the environment and the application router
func TestMain(m *testing.M) {
	// 1. Load .env file
	if err := godotenv.Load("../.env"); err != nil {
		log.Fatal("Error loading .env file for integration tests. Check path to .env.")
	}

	// 2. Load Config
	testConfig = config.LoadConfig()

	// 3. Initialize Databases (PostgreSQL and Redis)
	database.ConnectDB(testConfig)
	database.InitRedis(testConfig)

	// 4. Clean up previous test user if exists
	database.DB.Unscoped().Where("email = ?", TestEmail).Delete(&model.User{})
	log.Println("✅ Database cleanup completed.")

	// 5. Initialize the main router
	router = approuter.SetupRouter(testConfig)
	log.Println("✅ Application router initialized.")

	// Run the tests
	code := m.Run()

	os.Exit(code)
}

// executeRequest performs an HTTP request against the router
func executeRequest(req *http.Request) *httptest.ResponseRecorder {
	rr := httptest.NewRecorder()
	router.ServeHTTP(rr, req)
	return rr
}

// checkResponseCode asserts the HTTP status code and provides verbose logs
func checkResponseCode(t *testing.T, expected, actual int, step string, body *bytes.Buffer) {
	if expected != actual {
		// Log FAIL message with the X icon
		t.Errorf("❌ FAIL: [%s] Expected %d, Got %d.\nResponse Body: %s",
			step, expected, actual, body.String())
	} else {
		// Log PASS message with the checkmark icon
		t.Logf("✅ PASS: [%s] Status %d received.", step, actual)
	}
}

// =========================================================================
// Integration Test Cases
// =========================================================================

func TestA_RegistrationAndLogin(t *testing.T) {
	t.Log("--- ➡️ Test A: Registration and Login Flow ---")

	t.Run("1_Register_User", func(t *testing.T) {
		user := map[string]string{
			"first_name": "Integration", "last_name": "Test",
			"email": TestEmail, "password": TestPassword,
		}
		body, _ := json.Marshal(user)

		req, _ := http.NewRequest("POST", "/api/register", bytes.NewBuffer(body))
		req.Header.Set("Content-Type", "application/json")
		rr := executeRequest(req)

		checkResponseCode(t, http.StatusCreated, rr.Code, "Registration POST", rr.Body)
	})

	t.Run("2_Login_User_And_Store_Tokens", func(t *testing.T) {
		loginData := map[string]string{"email": TestEmail, "password": TestPassword}
		body, _ := json.Marshal(loginData)

		req, _ := http.NewRequest("POST", "/api/login", bytes.NewBuffer(body))
		req.Header.Set("Content-Type", "application/json")
		rr := executeRequest(req)

		checkResponseCode(t, http.StatusOK, rr.Code, "Login POST", rr.Body)

		var tokenDetails map[string]string
		err := json.Unmarshal(rr.Body.Bytes(), &tokenDetails)
		assert.Nil(t, err, "JSON unmarshal error should be nil")

		testAccessToken = tokenDetails["AccessToken"]
		testRefreshToken = tokenDetails["RefreshToken"]

		assert.NotEmpty(t, testAccessToken, "Access Token must be present")
		t.Logf("🔑 Tokens successfully obtained. Access Token Length: %d.", len(testAccessToken))
	})
}

func TestB_AccessProtectedRoutes(t *testing.T) {
	t.Log("--- 🛡️ Test B: Protected Route Access & RBAC ---")

	t.Run("1_Unauthorized_Access", func(t *testing.T) {
		req, _ := http.NewRequest("GET", "/api/user/profile", nil)
		rr := executeRequest(req)
		checkResponseCode(t, http.StatusUnauthorized, rr.Code, "Access without token", rr.Body)
	})

	t.Run("2_Authorized_User_Profile", func(t *testing.T) {
		req, _ := http.NewRequest("GET", "/api/user/profile", nil)
		req.Header.Set("Authorization", "Bearer "+testAccessToken)
		rr := executeRequest(req)
		checkResponseCode(t, http.StatusOK, rr.Code, "Access with valid User token", rr.Body)
	})

	t.Run("3_Forbidden_Role_Access_PM", func(t *testing.T) {
		req, _ := http.NewRequest("GET", "/api/pm/projects", nil)
		req.Header.Set("Authorization", "Bearer "+testAccessToken)
		rr := executeRequest(req)
		checkResponseCode(t, http.StatusForbidden, rr.Code, "Accessing PM route with User role", rr.Body)
	})
}

func TestC_RefreshTokenAndLogout(t *testing.T) {
	t.Log("--- 🔄 Test C: Token Rotation and Logout ---")

	// Add a slight delay to avoid hitting the rate limit after TestB
	time.Sleep(500 * time.Millisecond)

	assert.NotEmpty(t, testRefreshToken, "Refresh Token must be available for TestC")

	var newTokens map[string]string
	var oldRefreshToken = testRefreshToken

	t.Run("1_Token_Rotation_Success", func(t *testing.T) {
		refreshData := map[string]string{"refresh_token": oldRefreshToken}
		body, _ := json.Marshal(refreshData)

		req, _ := http.NewRequest("POST", "/api/refresh", bytes.NewBuffer(body))
		req.Header.Set("Content-Type", "application/json")
		rr := executeRequest(req)

		checkResponseCode(t, http.StatusOK, rr.Code, "Token Refresh Success", rr.Body)

		json.Unmarshal(rr.Body.Bytes(), &newTokens)
		testAccessToken = newTokens["AccessToken"] // Update global access token
		t.Log("↔️ New tokens successfully issued and saved.")
	})

	t.Run("2_Test_Old_Refresh_Token_Invalid", func(t *testing.T) {
		refreshData := map[string]string{"refresh_token": oldRefreshToken} // Old token should be revoked
		body, _ := json.Marshal(refreshData)

		req, _ := http.NewRequest("POST", "/api/refresh", bytes.NewBuffer(body))
		req.Header.Set("Content-Type", "application/json")
		rr := executeRequest(req)
		checkResponseCode(t, http.StatusUnauthorized, rr.Code, "Old Refresh Token Check", rr.Body)
	})

	t.Run("3_Logout_New_Session", func(t *testing.T) {
		newRefreshToken := newTokens["RefreshToken"]
		logoutData := map[string]string{"refresh_token": newRefreshToken}
		body, _ := json.Marshal(logoutData)

		req, _ := http.NewRequest("POST", "/api/logout", bytes.NewBuffer(body))
		req.Header.Set("Content-Type", "application/json")
		rr := executeRequest(req)
		checkResponseCode(t, http.StatusOK, rr.Code, "Logout POST", rr.Body)
		t.Log("🗑️ Session successfully logged out and tokens revoked.")
	})

	t.Run("4_Test_Revoked_Refresh_Token", func(t *testing.T) {
		newRefreshToken := newTokens["RefreshToken"] // Token used for logout
		logoutData := map[string]string{"refresh_token": newRefreshToken}
		body, _ := json.Marshal(logoutData)

		req, _ := http.NewRequest("POST", "/api/refresh", bytes.NewBuffer(body))
		req.Header.Set("Content-Type", "application/json")
		rr := executeRequest(req)
		checkResponseCode(t, http.StatusUnauthorized, rr.Code, "Revoked Token Check", rr.Body)
	})
}
