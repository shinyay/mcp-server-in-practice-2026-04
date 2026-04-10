# OAuth Scopes Design for MCP Servers

## Principle of Least Privilege

Every MCP client should receive **only the permissions it needs** to perform its intended function. An AI agent that reads issues should not be able to delete repositories.

Key principles:
- **Default deny**: No access unless explicitly granted.
- **Granular scopes**: Fine-grained permissions over coarse ones.
- **Time-bound tokens**: Short-lived access tokens with refresh capability.
- **Scope separation**: Read and write operations require distinct scopes.

---

## Designing a Scope Hierarchy

Structure scopes in a `resource.action` pattern that maps naturally to MCP tool capabilities.

### Example Scope Hierarchy

```
mcp.tools.read          Read-only tool invocations (list, get, search)
mcp.tools.write         Write tool invocations (create, update)
mcp.tools.delete        Destructive tool invocations (delete, close)
mcp.resources.read      Access to MCP resources
mcp.prompts.read        Access to MCP prompts
mcp.admin               Full administrative access
```

### Scope Definitions

| Scope | Description | Example Tools |
|-------|-------------|---------------|
| `mcp.tools.read` | Invoke read-only tools | `list_issues`, `get_issue`, `search_issues` |
| `mcp.tools.write` | Invoke tools that create or modify data | `create_issue`, `update_issue`, `add_comment` |
| `mcp.tools.delete` | Invoke tools that delete or close resources | `close_issue`, `delete_label` |
| `mcp.resources.read` | Read MCP resources | `repo://info`, `repo://labels` |
| `mcp.prompts.read` | Access MCP prompts | `triage-issue` prompt |
| `mcp.admin` | Full access including server configuration | All tools + config |

---

## Mapping Scopes to Tools

Define which scope each tool requires. Enforce this at the server level before executing any tool logic.

### Python Example

```python
from functools import wraps

# Scope requirements for each tool
TOOL_SCOPES = {
    "list_issues": ["mcp.tools.read"],
    "get_issue": ["mcp.tools.read"],
    "search_issues": ["mcp.tools.read"],
    "create_issue": ["mcp.tools.write"],
    "update_issue": ["mcp.tools.write"],
    "close_issue": ["mcp.tools.delete"],
    "add_comment": ["mcp.tools.write"],
}

def require_scope(tool_name: str):
    """Decorator that enforces OAuth scope requirements."""
    required = TOOL_SCOPES.get(tool_name, ["mcp.admin"])

    def decorator(func):
        @wraps(func)
        async def wrapper(*args, **kwargs):
            # Extract scopes from the authenticated context
            client_scopes = get_current_client_scopes()
            if not any(scope in client_scopes for scope in required):
                raise PermissionError(
                    f"Insufficient scope. Required: {required}, "
                    f"granted: {client_scopes}"
                )
            return await func(*args, **kwargs)
        return wrapper
    return decorator


@mcp.tool()
@require_scope("create_issue")
async def create_issue(owner: str, repo: str, title: str, body: str = "") -> str:
    # Only reachable if client has mcp.tools.write scope
    ...
```

### Java Example

```java
import java.lang.annotation.*;

@Retention(RetentionPolicy.RUNTIME)
@Target(ElementType.METHOD)
public @interface RequireScope {
    String[] value();
}

public class IssueTools {

    @RequireScope({"mcp.tools.read"})
    public String listIssues(String owner, String repo) {
        // ...
    }

    @RequireScope({"mcp.tools.write"})
    public String createIssue(String owner, String repo, String title, String body) {
        // ...
    }

    @RequireScope({"mcp.tools.delete"})
    public String closeIssue(String owner, String repo, int issueNumber) {
        // ...
    }
}
```

**Interceptor to enforce scopes**:

```java
public class ScopeEnforcementInterceptor {

    public void checkScopes(Method method, Set<String> clientScopes) {
        RequireScope annotation = method.getAnnotation(RequireScope.class);
        if (annotation == null) return;

        boolean hasScope = Arrays.stream(annotation.value())
            .anyMatch(clientScopes::contains);

        if (!hasScope) {
            throw new SecurityException(
                "Insufficient scope. Required: " + Arrays.toString(annotation.value())
                + ", granted: " + clientScopes
            );
        }
    }
}
```

---

## Azure Entra ID App Role Configuration

Register your MCP server as an application in Azure Entra ID and define app roles that map to MCP scopes.

### 1. App Registration Manifest

Add app roles to your Azure Entra ID app manifest:

```json
{
  "appRoles": [
    {
      "allowedMemberTypes": ["Application", "User"],
      "description": "Read-only access to MCP tools",
      "displayName": "MCP Tools Reader",
      "id": "a1b2c3d4-0001-0000-0000-000000000001",
      "isEnabled": true,
      "value": "mcp.tools.read"
    },
    {
      "allowedMemberTypes": ["Application", "User"],
      "description": "Write access to MCP tools",
      "displayName": "MCP Tools Writer",
      "id": "a1b2c3d4-0002-0000-0000-000000000002",
      "isEnabled": true,
      "value": "mcp.tools.write"
    },
    {
      "allowedMemberTypes": ["Application", "User"],
      "description": "Delete access to MCP tools",
      "displayName": "MCP Tools Deleter",
      "id": "a1b2c3d4-0003-0000-0000-000000000003",
      "isEnabled": true,
      "value": "mcp.tools.delete"
    },
    {
      "allowedMemberTypes": ["Application"],
      "description": "Full administrative access to MCP server",
      "displayName": "MCP Administrator",
      "id": "a1b2c3d4-0004-0000-0000-000000000004",
      "isEnabled": true,
      "value": "mcp.admin"
    }
  ]
}
```

### 2. Assigning Roles

```bash
# Assign the "MCP Tools Reader" role to a user or service principal
az ad app permission grant \
  --id <client-app-id> \
  --api <mcp-server-app-id> \
  --scope "mcp.tools.read"

# Assign the "MCP Tools Writer" role to a service principal
az rest --method POST \
  --uri "https://graph.microsoft.com/v1.0/servicePrincipals/<sp-id>/appRoleAssignments" \
  --body '{
    "principalId": "<client-sp-id>",
    "resourceId": "<mcp-server-sp-id>",
    "appRoleId": "a1b2c3d4-0002-0000-0000-000000000002"
  }'
```

---

## Token Claims Validation

After receiving a JWT from Azure Entra ID, validate the claims before allowing tool access.

### Required Claims to Validate

| Claim | Purpose | Example Value |
|-------|---------|---------------|
| `iss` | Token issuer — must match your Entra ID tenant | `https://login.microsoftonline.com/{tenant-id}/v2.0` |
| `aud` | Audience — must match your MCP server's app ID | `api://mcp-github-issues` |
| `exp` | Expiration — reject expired tokens | Unix timestamp |
| `roles` | App roles assigned to the client | `["mcp.tools.read", "mcp.tools.write"]` |
| `azp` / `appid` | Authorized party — the calling application | Client app ID |

### Python: Token Validation

```python
import jwt
from jwt import PyJWKClient

TENANT_ID = "your-tenant-id"
APP_ID = "api://mcp-github-issues"
JWKS_URL = f"https://login.microsoftonline.com/{TENANT_ID}/discovery/v2.0/keys"

jwks_client = PyJWKClient(JWKS_URL)

def validate_token(token: str) -> dict:
    """Validate an Azure Entra ID JWT and return its claims."""
    signing_key = jwks_client.get_signing_key_from_jwt(token)
    claims = jwt.decode(
        token,
        signing_key.key,
        algorithms=["RS256"],
        audience=APP_ID,
        issuer=f"https://login.microsoftonline.com/{TENANT_ID}/v2.0",
    )
    return claims

def get_current_client_scopes() -> list[str]:
    """Extract scopes/roles from the validated token claims."""
    claims = get_current_request_claims()  # From request context
    return claims.get("roles", [])
```

### Java: Token Validation with Spring Security

```java
@Configuration
@EnableWebSecurity
public class SecurityConfig {

    @Bean
    public SecurityFilterChain filterChain(HttpSecurity http) throws Exception {
        http
            .authorizeHttpRequests(auth -> auth
                .requestMatchers("/health").permitAll()
                .requestMatchers("/mcp/**").authenticated()
            )
            .oauth2ResourceServer(oauth2 -> oauth2
                .jwt(jwt -> jwt.jwtAuthenticationConverter(jwtConverter()))
            );
        return http.build();
    }

    private JwtAuthenticationConverter jwtConverter() {
        JwtGrantedAuthoritiesConverter converter = new JwtGrantedAuthoritiesConverter();
        converter.setAuthoritiesClaimName("roles");
        converter.setAuthorityPrefix("ROLE_");

        JwtAuthenticationConverter jwtConverter = new JwtAuthenticationConverter();
        jwtConverter.setJwtGrantedAuthoritiesConverter(converter);
        return jwtConverter;
    }
}
```

---

## Client Profiles

Define common client profiles to simplify role assignment.

| Profile | Scopes | Use Case |
|---------|--------|----------|
| **Read-only agent** | `mcp.tools.read`, `mcp.resources.read` | Copilot agent answering questions about issues |
| **Triage agent** | `mcp.tools.read`, `mcp.tools.write`, `mcp.prompts.read` | Automated issue triage and labeling |
| **Full agent** | `mcp.tools.read`, `mcp.tools.write`, `mcp.tools.delete` | Complete issue lifecycle management |
| **Admin** | `mcp.admin` | Server configuration and management |

---

## Summary

1. **Design scopes** around your tool capabilities using a `resource.action` pattern.
2. **Map each tool** to the minimum scope required.
3. **Register app roles** in Azure Entra ID that mirror your scopes.
4. **Validate every token** — check issuer, audience, expiration, and roles.
5. **Assign profiles** to clients based on their intended use, not their maximum possible use.
