/**
 * OAuth 2.1 Authentication for MCP Server with Azure Entra ID.
 *
 * This module provides OAuth token validation for securing a remote MCP
 * server using Azure Entra ID (formerly Azure AD).
 *
 * Solution — all TODO items are implemented.
 */

import jwt from "jsonwebtoken";
import { JwksClient } from "jwks-rsa";

// Azure Entra ID configuration
const TENANT_ID = process.env.AZURE_TENANT_ID ?? "";
const CLIENT_ID = process.env.AZURE_CLIENT_ID ?? "";
const ISSUER = `https://login.microsoftonline.com/${TENANT_ID}/v2.0`;
const JWKS_URI = `https://login.microsoftonline.com/${TENANT_ID}/discovery/v2.0/keys`;

// JWKS client for fetching signing keys (caches keys automatically)
const jwksClient = new JwksClient({
  jwksUri: JWKS_URI,
  cache: true,
  cacheMaxAge: 600_000, // 10 minutes
});

/**
 * Fetch the signing key for a given key ID from Azure Entra ID.
 *
 * Uses the jwks-rsa library to retrieve and cache public keys from
 * the Azure Entra ID JWKS endpoint.
 *
 * @param kid - The key ID from the JWT header.
 * @returns The public key as a PEM string.
 */
export async function getSigningKey(kid: string): Promise<string> {
  const key = await jwksClient.getSigningKey(kid);
  return key.getPublicKey();
}

/**
 * Validate a JWT access token from Azure Entra ID.
 *
 * Decodes and verifies the token signature, audience, issuer, and expiry
 * using the public keys from Azure Entra ID's JWKS endpoint.
 *
 * @param token - The Bearer token from the Authorization header.
 * @returns The decoded JWT claims.
 * @throws If the token is invalid or verification fails.
 */
export async function validateToken(token: string): Promise<Record<string, unknown>> {
  // 1. Decode the JWT header (unverified) to get the key ID
  const decoded = jwt.decode(token, { complete: true });
  if (!decoded || typeof decoded === "string") {
    throw new Error("Invalid token: unable to decode JWT");
  }

  const kid = decoded.header.kid;
  if (!kid) {
    throw new Error("Token header missing 'kid' (key ID)");
  }

  // 2. Fetch the matching public key from JWKS
  const publicKey = await getSigningKey(kid);

  // 3. Verify the token — checks signature, exp, aud, iss
  const verified = jwt.verify(token, publicKey, {
    algorithms: ["RS256"],
    audience: CLIENT_ID,
    issuer: ISSUER,
  });

  if (typeof verified === "string") {
    throw new Error("Unexpected token payload format");
  }

  return verified as Record<string, unknown>;
}

/**
 * Extract the Bearer token from an Authorization header.
 *
 * @param authorization - The full Authorization header value (e.g., "Bearer eyJ...")
 * @returns The token value
 * @throws If the header format is invalid
 */
export function getTokenFromHeader(authorization: string | undefined): string {
  if (!authorization || !authorization.startsWith("Bearer ")) {
    throw new Error(
      "Missing or invalid Authorization header. Expected: Bearer <token>",
    );
  }
  return authorization.slice(7);
}
