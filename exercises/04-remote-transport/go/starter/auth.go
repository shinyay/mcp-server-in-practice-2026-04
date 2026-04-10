// OAuth 2.1 Authentication for MCP Server with Azure Entra ID.
//
// This module provides JWT token validation middleware for securing a remote
// MCP server using Azure Entra ID (formerly Azure AD).
package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"strings"
	"sync"

	"github.com/golang-jwt/jwt/v5"
)

// Azure Entra ID configuration — set via environment variables.
var (
	tenantID = os.Getenv("AZURE_TENANT_ID")
	clientID = os.Getenv("AZURE_CLIENT_ID")
	issuer   = fmt.Sprintf("https://login.microsoftonline.com/%s/v2.0", tenantID)
	jwksURI  = fmt.Sprintf("https://login.microsoftonline.com/%s/discovery/v2.0/keys", tenantID)
)

// jwksCache caches the JWKS response from Azure Entra ID.
var (
	jwksCache     *JWKS
	jwksCacheOnce sync.Once
)

// JWKS represents a JSON Web Key Set.
type JWKS struct {
	Keys []json.RawMessage `json:"keys"`
}

// JWK represents a single JSON Web Key (RSA public key fields).
type JWK struct {
	Kid string `json:"kid"`
	Kty string `json:"kty"`
	N   string `json:"n"`
	E   string `json:"e"`
	Use string `json:"use"`
}

// fetchJWKS retrieves the JSON Web Key Set from Azure Entra ID.
//
// TODO: Implement this function
//   - Make an HTTP GET request to jwksURI
//   - Parse the JSON response into a JWKS struct
//   - Return the JWKS or an error
//   - Consider using sync.Once to cache the result
func fetchJWKS() (*JWKS, error) {
	// TODO: Implement JWKS fetching
	// Hints:
	// 1. resp, err := http.Get(jwksURI)
	// 2. defer resp.Body.Close()
	// 3. json.NewDecoder(resp.Body).Decode(&jwks)
	return nil, fmt.Errorf("fetchJWKS not implemented")
}

// findSigningKey searches the JWKS for a key matching the given key ID (kid).
//
// TODO: Implement this function
//   - Iterate over the JWKS keys
//   - Unmarshal each key into a JWK struct
//   - Return the key whose "kid" matches the provided kid
func findSigningKey(jwks *JWKS, kid string) (*JWK, error) {
	// TODO: Implement key lookup
	// Hints:
	// 1. Loop over jwks.Keys
	// 2. json.Unmarshal each key into a JWK
	// 3. Compare jwk.Kid == kid
	return nil, fmt.Errorf("findSigningKey not implemented")
}

// validateToken decodes and validates a JWT access token from Azure Entra ID.
//
// TODO: Implement this function
//   - Parse the token without verification to extract the header "kid"
//   - Fetch the JWKS and find the matching signing key
//   - Build an RSA public key from the JWK (N, E fields)
//   - Parse and verify the token with the public key, checking audience and issuer
//   - Return the validated claims
func validateToken(tokenString string) (jwt.MapClaims, error) {
	// TODO: Implement token validation
	// Hints:
	// 1. parser := jwt.NewParser(jwt.WithValidMethods([]string{"RS256"}))
	// 2. token, parts, err := parser.ParseUnverified(tokenString, jwt.MapClaims{})
	//    kid := token.Header["kid"].(string)
	// 3. jwks, err := fetchJWKS()
	// 4. jwk, err := findSigningKey(jwks, kid)
	// 5. Build *rsa.PublicKey from base64url-decoded N and E
	// 6. token, err = jwt.Parse(tokenString,
	//      func(t *jwt.Token) (interface{}, error) { return publicKey, nil },
	//      jwt.WithValidMethods([]string{"RS256"}),
	//      jwt.WithAudience(clientID),
	//      jwt.WithIssuer(issuer),
	//    )
	// 7. return token.Claims.(jwt.MapClaims), nil
	return nil, fmt.Errorf("validateToken not implemented")
}

// getTokenFromHeader extracts the Bearer token from an Authorization header.
func getTokenFromHeader(authorization string) (string, error) {
	if authorization == "" || !strings.HasPrefix(authorization, "Bearer ") {
		return "", fmt.Errorf("missing or invalid Authorization header; expected: Bearer <token>")
	}
	return strings.TrimPrefix(authorization, "Bearer "), nil
}

// authMiddleware wraps an http.Handler and validates JWT tokens on requests.
// Requests to /health are passed through without authentication.
func authMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Skip auth if Azure Entra ID is not configured (local dev)
		if tenantID == "" || clientID == "" {
			log.Println("⚠️  Auth disabled — AZURE_TENANT_ID / AZURE_CLIENT_ID not set")
			next.ServeHTTP(w, r)
			return
		}

		token, err := getTokenFromHeader(r.Header.Get("Authorization"))
		if err != nil {
			http.Error(w, fmt.Sprintf(`{"error":"%s"}`, err.Error()), http.StatusUnauthorized)
			return
		}

		claims, err := validateToken(token)
		if err != nil {
			http.Error(w, fmt.Sprintf(`{"error":"invalid token: %s"}`, err.Error()), http.StatusUnauthorized)
			return
		}

		log.Printf("Authenticated user: %v", claims["preferred_username"])
		next.ServeHTTP(w, r)
	})
}
