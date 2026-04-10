/**
 * OAuth 2.1 Authentication for MCP Server with Azure Entra ID.
 *
 * This module provides OAuth token validation for securing a remote MCP
 * server using Azure Entra ID (formerly Azure AD).
 */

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
 * TODO: Implement this function
 * - Use jwksClient.getSigningKey(kid) to retrieve the key
 * - Return the public key string (key.getPublicKey())
 */
export async function getSigningKey(kid: string): Promise<string> {
  // TODO: Implement
  // Hint: const key = await jwksClient.getSigningKey(kid);
  //       return key.getPublicKey();
  throw new Error("Not implemented — complete the TODO");
}

/**
 * Validate a JWT access token from Azure Entra ID.
 *
 * TODO: Implement this function
 * - Decode the JWT header (unverified) to get the key ID (kid)
 * - Fetch the matching signing key
 * - Verify the token signature, audience, issuer, and expiry
 * - Return the decoded claims
 *
 * @param token - The Bearer token from the Authorization header.
 * @returns The decoded JWT claims.
 * @throws If the token is invalid or verification fails.
 */
export async function validateToken(token: string): Promise<Record<string, unknown>> {
  // TODO: Implement token validation
  // Hints:
  // 1. Import jsonwebtoken: import jwt from "jsonwebtoken";
  // 2. Decode header: const decoded = jwt.decode(token, { complete: true });
  // 3. Get kid from decoded.header.kid
  // 4. Fetch signing key: const publicKey = await getSigningKey(kid);
  // 5. Verify: jwt.verify(token, publicKey, { algorithms: ["RS256"],
  //           audience: CLIENT_ID, issuer: ISSUER });
  // 6. Return the verified payload
  throw new Error("Not implemented — complete the TODO");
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
