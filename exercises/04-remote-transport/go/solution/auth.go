// OAuth 2.1 Authentication for MCP Server with Azure Entra ID.
//
// Solution — all TODO items are implemented.
//
// This module provides JWT token validation middleware for securing a remote
// MCP server using Azure Entra ID (formerly Azure AD).
package main

import (
	"crypto/rsa"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"log"
	"math/big"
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
// The result is cached using sync.Once so it's only fetched once per process.
func fetchJWKS() (*JWKS, error) {
	var fetchErr error
	jwksCacheOnce.Do(func() {
		resp, err := http.Get(jwksURI)
		if err != nil {
			fetchErr = fmt.Errorf("failed to fetch JWKS: %w", err)
			return
		}
		defer resp.Body.Close()

		if resp.StatusCode != http.StatusOK {
			fetchErr = fmt.Errorf("JWKS endpoint returned status %d", resp.StatusCode)
			return
		}

		var jwks JWKS
		if err := json.NewDecoder(resp.Body).Decode(&jwks); err != nil {
			fetchErr = fmt.Errorf("failed to decode JWKS: %w", err)
			return
		}
		jwksCache = &jwks
	})
	if fetchErr != nil {
		return nil, fetchErr
	}
	return jwksCache, nil
}

// findSigningKey searches the JWKS for a key matching the given key ID (kid).
func findSigningKey(jwks *JWKS, kid string) (*JWK, error) {
	for _, raw := range jwks.Keys {
		var jwk JWK
		if err := json.Unmarshal(raw, &jwk); err != nil {
			continue
		}
		if jwk.Kid == kid {
			return &jwk, nil
		}
	}
	return nil, fmt.Errorf("no matching signing key found for kid: %s", kid)
}

// jwkToRSAPublicKey converts a JWK with RSA key material to an *rsa.PublicKey.
func jwkToRSAPublicKey(jwk *JWK) (*rsa.PublicKey, error) {
	if jwk.Kty != "RSA" {
		return nil, fmt.Errorf("unsupported key type: %s", jwk.Kty)
	}

	// Decode the modulus (N) from base64url
	nBytes, err := base64.RawURLEncoding.DecodeString(jwk.N)
	if err != nil {
		return nil, fmt.Errorf("failed to decode modulus: %w", err)
	}

	// Decode the exponent (E) from base64url
	eBytes, err := base64.RawURLEncoding.DecodeString(jwk.E)
	if err != nil {
		return nil, fmt.Errorf("failed to decode exponent: %w", err)
	}

	// Convert exponent bytes to int
	var e int
	for _, b := range eBytes {
		e = e<<8 + int(b)
	}

	return &rsa.PublicKey{
		N: new(big.Int).SetBytes(nBytes),
		E: e,
	}, nil
}

// validateToken decodes and validates a JWT access token from Azure Entra ID.
// It verifies the signature using the JWKS public keys, and checks the
// audience and issuer claims.
func validateToken(tokenString string) (jwt.MapClaims, error) {
	// 1. Parse the token without verification to extract the header "kid"
	parser := jwt.NewParser(jwt.WithValidMethods([]string{"RS256"}))
	unverified, _, err := parser.ParseUnverified(tokenString, jwt.MapClaims{})
	if err != nil {
		return nil, fmt.Errorf("failed to parse token header: %w", err)
	}

	kid, ok := unverified.Header["kid"].(string)
	if !ok || kid == "" {
		return nil, fmt.Errorf("token header missing 'kid' (key ID)")
	}

	// 2. Fetch JWKS and find the matching signing key
	jwks, err := fetchJWKS()
	if err != nil {
		return nil, fmt.Errorf("failed to fetch JWKS: %w", err)
	}

	jwk, err := findSigningKey(jwks, kid)
	if err != nil {
		return nil, err
	}

	// 3. Build RSA public key from JWK
	publicKey, err := jwkToRSAPublicKey(jwk)
	if err != nil {
		return nil, fmt.Errorf("failed to build public key: %w", err)
	}

	// 4. Parse and verify the token — checks signature, exp, aud, iss
	token, err := jwt.Parse(tokenString,
		func(_ *jwt.Token) (interface{}, error) {
			return publicKey, nil
		},
		jwt.WithValidMethods([]string{"RS256"}),
		jwt.WithAudience(clientID),
		jwt.WithIssuer(issuer),
	)
	if err != nil {
		return nil, fmt.Errorf("token verification failed: %w", err)
	}

	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		return nil, fmt.Errorf("unexpected claims type")
	}

	return claims, nil
}

// getTokenFromHeader extracts the Bearer token from an Authorization header.
func getTokenFromHeader(authorization string) (string, error) {
	if authorization == "" || !strings.HasPrefix(authorization, "Bearer ") {
		return "", fmt.Errorf("missing or invalid Authorization header; expected: Bearer <token>")
	}
	return strings.TrimPrefix(authorization, "Bearer "), nil
}

// authMiddleware wraps an http.Handler and validates JWT tokens on requests.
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
