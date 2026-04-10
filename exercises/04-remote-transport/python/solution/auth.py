"""OAuth 2.1 Authentication for MCP Server with Azure Entra ID.

This module provides OAuth token validation middleware for securing
a remote MCP server using Azure Entra ID (formerly Azure AD).

Solution — all TODO items are implemented.
"""

import os

import httpx
import jwt
from functools import lru_cache
from jwt import PyJWKClient

# Azure Entra ID configuration
TENANT_ID = os.environ.get("AZURE_TENANT_ID", "")
CLIENT_ID = os.environ.get("AZURE_CLIENT_ID", "")
ISSUER = f"https://login.microsoftonline.com/{TENANT_ID}/v2.0"
JWKS_URI = f"https://login.microsoftonline.com/{TENANT_ID}/discovery/v2.0/keys"


@lru_cache(maxsize=1)
def get_signing_keys() -> dict:
    """Fetch the JSON Web Key Set (JWKS) from Azure Entra ID.

    Returns the full JWKS response containing the public signing keys
    used to verify JWT token signatures.

    Returns:
        dict: The JWKS response with a "keys" list.
    """
    response = httpx.get(JWKS_URI)
    response.raise_for_status()
    return response.json()


def validate_token(token: str) -> dict:
    """Validate a JWT access token from Azure Entra ID.

    Decodes and verifies the token signature, audience, issuer, and expiry
    using the public keys from Azure Entra ID's JWKS endpoint.

    Args:
        token: The Bearer token from the Authorization header.

    Returns:
        dict: The decoded JWT claims.

    Raises:
        jwt.InvalidTokenError: If the token is invalid or verification fails.
        ValueError: If no matching signing key is found.
    """
    # 1. Decode the JWT header (unverified) to get the key ID
    unverified_header = jwt.get_unverified_header(token)
    kid = unverified_header.get("kid")
    if not kid:
        raise jwt.InvalidTokenError("Token header missing 'kid' (key ID)")

    # 2. Find the matching public key from JWKS
    jwks = get_signing_keys()
    signing_key = None
    for key in jwks.get("keys", []):
        if key.get("kid") == kid:
            signing_key = key
            break

    if signing_key is None:
        raise ValueError(f"No matching signing key found for kid: {kid}")

    # 3. Construct the public key and verify the token
    from jwt import algorithms
    public_key = algorithms.RSAAlgorithm.from_jwk(signing_key)

    # 4. Decode and verify the token — checks signature, exp, aud, iss
    decoded = jwt.decode(
        token,
        public_key,
        algorithms=["RS256"],
        audience=CLIENT_ID,
        issuer=ISSUER,
    )

    return decoded


def get_token_from_header(authorization: str) -> str:
    """Extract the Bearer token from an Authorization header.

    Args:
        authorization: The full Authorization header value (e.g., "Bearer eyJ...")

    Returns:
        str: The token value

    Raises:
        ValueError: If the header format is invalid
    """
    if not authorization or not authorization.startswith("Bearer "):
        raise ValueError("Missing or invalid Authorization header. Expected: Bearer <token>")
    return authorization[7:]
