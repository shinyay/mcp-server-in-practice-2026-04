"""OAuth 2.1 Authentication for MCP Server with Azure Entra ID.

This module provides OAuth token validation middleware for securing
a remote MCP server using Azure Entra ID (formerly Azure AD).
"""

import os

import httpx
import jwt
from functools import lru_cache

# Azure Entra ID configuration
TENANT_ID = os.environ.get("AZURE_TENANT_ID", "")
CLIENT_ID = os.environ.get("AZURE_CLIENT_ID", "")
ISSUER = f"https://login.microsoftonline.com/{TENANT_ID}/v2.0"
JWKS_URI = f"https://login.microsoftonline.com/{TENANT_ID}/discovery/v2.0/keys"


@lru_cache(maxsize=1)
def get_signing_keys():
    """Fetch the JSON Web Key Set (JWKS) from Azure Entra ID.

    TODO: Implement this function
    - Fetch the JWKS from JWKS_URI using httpx
    - Parse the response and return the keys
    - The @lru_cache decorator ensures we only fetch once (refresh on restart)
    """
    # TODO: Implement
    pass


def validate_token(token: str) -> dict:
    """Validate a JWT access token from Azure Entra ID.

    TODO: Implement this function
    - Decode the JWT header to get the key ID (kid)
    - Find the matching key from JWKS
    - Verify the token signature, audience, issuer, and expiry
    - Return the decoded claims dict

    Args:
        token: The Bearer token from the Authorization header

    Returns:
        dict: The decoded JWT claims

    Raises:
        jwt.InvalidTokenError: If the token is invalid
    """
    # TODO: Implement token validation
    # Hints:
    # 1. header = jwt.get_unverified_header(token)
    # 2. Find key matching header["kid"] in JWKS
    # 3. decoded = jwt.decode(token, key, algorithms=["RS256"],
    #                         audience=CLIENT_ID, issuer=ISSUER)
    # 4. Return decoded claims
    pass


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
