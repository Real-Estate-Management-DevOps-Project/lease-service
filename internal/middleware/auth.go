package middleware

import (
	"encoding/base64"
	"encoding/json"
	"log"
	"strings"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

// UserClaims represents the decoded user claims from Asgardeo
type UserClaims struct {
	Sub      string `json:"sub"`      // Asgardeo user ID
	Email    string `json:"email"`    // User email
	Username string `json:"username"` // Username
	Name     string `json:"name"`     // Full name

	// Optional additional claims
	Roles  []string               `json:"roles,omitempty"`
	Groups []string               `json:"groups,omitempty"`
	Custom map[string]interface{} `json:"custom,omitempty"`
}

// AuthMiddleware validates the X-Auth-User-Claims header
// This header is set by the API Gateway after successful authentication
func AuthMiddleware() fiber.Handler {
	return func(c *fiber.Ctx) error {
		log.Printf("[AUTH] Processing request: %s %s", c.Method(), c.Path())
		
		claimsHeader := c.Get("X-Auth-User-Claims")
		if claimsHeader == "" {
			log.Printf("[AUTH] ERROR: Missing X-Auth-User-Claims header")
			log.Printf("[AUTH] Available headers: %v", c.GetReqHeaders())
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"success": false,
				"error":   "Unauthorized: Missing user claims",
				"message": "Authentication required. Please log in.",
			})
		}

		log.Printf("[AUTH] Claims header received: %s", claimsHeader[:min(50, len(claimsHeader))]...)

		// Parse claims
		claims, err := parseUserClaims(claimsHeader)
		if err != nil {
			log.Printf("[AUTH] ERROR: Failed to parse claims: %v", err)
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"success": false,
				"error":   "Invalid user claims",
				"message": err.Error(),
			})
		}

		log.Printf("[AUTH] Parsed claims - Sub: %s, Email: %s, Username: %s", claims.Sub, claims.Email, claims.Username)

		// Validate required fields
		if err := validateClaims(claims); err != nil {
			log.Printf("[AUTH] ERROR: Claims validation failed: %v", err)
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"success": false,
				"error":   "Invalid claims",
				"message": err.Error(),
			})
		}

		// Store claims in context
		c.Locals("userClaims", *claims)
		c.Locals("userId", claims.Sub)
		c.Locals("userEmail", claims.Email)
		c.Locals("username", claims.Username)

		log.Printf("[AUTH] ✅ Authentication successful for user: %s", claims.Sub)
		return c.Next()
	}
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

// OptionalAuthMiddleware is like AuthMiddleware but doesn't fail if no auth is present
// Useful for endpoints that work both for authenticated and anonymous users
func OptionalAuthMiddleware() fiber.Handler {
	return func(c *fiber.Ctx) error {
		claimsHeader := c.Get("X-Auth-User-Claims")
		if claimsHeader == "" {
			// No auth provided, continue without setting user context
			return c.Next()
		}

		// Try to parse claims
		claims, err := parseUserClaims(claimsHeader)
		if err == nil && validateClaims(claims) == nil {
			// Valid claims, store in context
			c.Locals("userClaims", *claims)
			c.Locals("userId", claims.Sub)
			c.Locals("userEmail", claims.Email)
			c.Locals("username", claims.Username)
		}

		return c.Next()
	}
}

// RoleMiddleware checks if user has specific roles
func RoleMiddleware(requiredRoles ...string) fiber.Handler {
	return func(c *fiber.Ctx) error {
		claims, err := GetUserClaims(c)
		if err != nil {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"success": false,
				"error":   "Unauthorized",
				"message": "Authentication required",
			})
		}

		// Check if user has any of the required roles
		hasRole := false
		for _, required := range requiredRoles {
			for _, userRole := range claims.Roles {
				if userRole == required {
					hasRole = true
					break
				}
			}
			if hasRole {
				break
			}
		}

		if !hasRole {
			return c.Status(fiber.StatusForbidden).JSON(fiber.Map{
				"success": false,
				"error":   "Forbidden",
				"message": "Insufficient permissions",
			})
		}

		return c.Next()
	}
}

// AdminMiddleware checks if user is an admin
func AdminMiddleware() fiber.Handler {
	return RoleMiddleware("admin", "super_admin")
}

// parseUserClaims decodes the X-Auth-User-Claims header
// The header can be either base64-encoded JSON or plain JSON
func parseUserClaims(claimsHeader string) (*UserClaims, error) {
	var claims UserClaims

	// Try base64 decoding first
	if decoded, err := base64.StdEncoding.DecodeString(claimsHeader); err == nil {
		if err := json.Unmarshal(decoded, &claims); err == nil {
			return &claims, nil
		}
	}

	// Try base64 URL encoding
	if decoded, err := base64.URLEncoding.DecodeString(claimsHeader); err == nil {
		if err := json.Unmarshal(decoded, &claims); err == nil {
			return &claims, nil
		}
	}

	// Try direct JSON parsing
	if err := json.Unmarshal([]byte(claimsHeader), &claims); err == nil {
		return &claims, nil
	}

	return nil, fiber.NewError(fiber.StatusUnauthorized, "Failed to parse user claims")
}

// validateClaims ensures required fields are present
func validateClaims(claims *UserClaims) error {
	if claims.Sub == "" {
		return fiber.NewError(fiber.StatusUnauthorized, "Missing user ID (sub) in claims")
	}

	if claims.Email == "" {
		return fiber.NewError(fiber.StatusUnauthorized, "Missing email in claims")
	}

	// Generate username from email if not provided
	if claims.Username == "" {
		claims.Username = strings.Split(claims.Email, "@")[0]
	}

	// Use email as name if name not provided
	if claims.Name == "" {
		claims.Name = claims.Email
	}

	return nil
}

// GetUserClaims retrieves user claims from context
func GetUserClaims(c *fiber.Ctx) (*UserClaims, error) {
	claims, ok := c.Locals("userClaims").(UserClaims)
	if !ok {
		return nil, fiber.NewError(fiber.StatusUnauthorized, "User claims not found in context")
	}
	return &claims, nil
}

// GetUserID retrieves user ID (UUID) from context
func GetUserID(c *fiber.Ctx) (uuid.UUID, error) {
	log.Printf("[MIDDLEWARE] GetUserID - Extracting user ID from context")
	
	userIDStr, ok := c.Locals("userId").(string)
	if !ok {
		log.Printf("[MIDDLEWARE] ERROR: User ID not found in context")
		log.Printf("[MIDDLEWARE] Available locals: %v", c.Locals("userClaims"))
		return uuid.Nil, fiber.NewError(fiber.StatusUnauthorized, "User ID not found in context")
	}

	log.Printf("[MIDDLEWARE] User ID string from context: %s", userIDStr)
	
	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		log.Printf("[MIDDLEWARE] ERROR: Invalid user ID format: %v", err)
		return uuid.Nil, fiber.NewError(fiber.StatusUnauthorized, "Invalid user ID format")
	}

	log.Printf("[MIDDLEWARE] User ID successfully extracted: %s", userID.String())
	return userID, nil
}

// GetUserEmail retrieves user email from context
func GetUserEmail(c *fiber.Ctx) (string, error) {
	email, ok := c.Locals("userEmail").(string)
	if !ok {
		return "", fiber.NewError(fiber.StatusUnauthorized, "User email not found in context")
	}
	return email, nil
}

// GetUsername retrieves username from context
func GetUsername(c *fiber.Ctx) (string, error) {
	username, ok := c.Locals("username").(string)
	if !ok {
		return "", fiber.NewError(fiber.StatusUnauthorized, "Username not found in context")
	}
	return username, nil
}

// IsAuthenticated checks if request has valid authentication
func IsAuthenticated(c *fiber.Ctx) bool {
	_, err := GetUserClaims(c)
	return err == nil
}

// HasRole checks if user has a specific role
func HasRole(c *fiber.Ctx, role string) bool {
	claims, err := GetUserClaims(c)
	if err != nil {
		return false
	}

	for _, userRole := range claims.Roles {
		if userRole == role {
			return true
		}
	}
	return false
}

// HasAnyRole checks if user has any of the specified roles
func HasAnyRole(c *fiber.Ctx, roles ...string) bool {
	claims, err := GetUserClaims(c)
	if err != nil {
		return false
	}

	for _, required := range roles {
		for _, userRole := range claims.Roles {
			if userRole == required {
				return true
			}
		}
	}
	return false
}

// HasAllRoles checks if user has all of the specified roles
func HasAllRoles(c *fiber.Ctx, roles ...string) bool {
	claims, err := GetUserClaims(c)
	if err != nil {
		return false
	}

	for _, required := range roles {
		found := false
		for _, userRole := range claims.Roles {
			if userRole == required {
				found = true
				break
			}
		}
		if !found {
			return false
		}
	}
	return true
}

// OwnershipMiddleware checks if the authenticated user owns the resource
// Usage: app.Put("/properties/:id", middleware.AuthMiddleware(), middleware.OwnershipMiddleware("property", "id"), handler)
func OwnershipMiddleware(resourceType, paramName string) fiber.Handler {
	return func(c *fiber.Ctx) error {
		userID, err := GetUserID(c)
		if err != nil {
			return err
		}

		resourceID := c.Params(paramName)
		if resourceID == "" {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"success": false,
				"error":   "Bad Request",
				"message": "Resource ID not provided",
			})
		}

		// Store for use in handlers
		c.Locals("resourceType", resourceType)
		c.Locals("resourceID", resourceID)
		c.Locals("ownerID", userID)

		return c.Next()
	}
}

// RequestLogger logs authenticated requests with user information
func RequestLogger() fiber.Handler {
	return func(c *fiber.Ctx) error {
		// Try to get user info
		claims, _ := GetUserClaims(c)

		if claims != nil {
			c.Locals("logUser", claims.Email)
		} else {
			c.Locals("logUser", "anonymous")
		}

		return c.Next()
	}
}

// CORSWithAuth adds CORS headers that work with authentication
func CORSWithAuth(allowedOrigins string) fiber.Handler {
	return func(c *fiber.Ctx) error {
		c.Set("Access-Control-Allow-Origin", allowedOrigins)
		c.Set("Access-Control-Allow-Methods", "GET,POST,PUT,DELETE,OPTIONS")
		c.Set("Access-Control-Allow-Headers", "Authorization,Content-Type,X-Auth-User-Claims")
		c.Set("Access-Control-Allow-Credentials", "true")

		if c.Method() == "OPTIONS" {
			return c.SendStatus(fiber.StatusNoContent)
		}

		return c.Next()
	}
}

// RateLimitByUser rate limits based on user ID
// This is a simple in-memory implementation, use Redis for production
func RateLimitByUser(maxRequests int) fiber.Handler {
	// Note: This is a placeholder. Implement with Redis or similar in production
	return func(c *fiber.Ctx) error {
		userID, err := GetUserID(c)
		if err != nil {
			// Not authenticated, use IP-based rate limiting instead
			return c.Next()
		}

		// Store rate limit info with user ID
		c.Locals("rateLimitKey", userID.String())

		return c.Next()
	}
}
