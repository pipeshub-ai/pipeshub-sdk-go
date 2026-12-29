# OauthTokenInternalServerError

PipesHub could not complete the request (for example, its store did not answer, or a stored
client secret no longer decrypts): the flat OAuth body `{ "error": "server_error",
"error_description": "The authorization server could not complete the request" }`. The
description is always that text; the cause is in PipesHub's log. Retry later.

The standard error envelope (`INTERNAL_ERROR`) instead when the failure happens before the
endpoint (see Body parsers in the introduction).



## Supported Types

### OAuthErrorResponse

```go
oauthTokenInternalServerError := apierrors.CreateOauthTokenInternalServerErrorOAuthErrorResponse(apierrors.OAuthErrorResponse{/* values here */})
```

### ErrorResponse

```go
oauthTokenInternalServerError := apierrors.CreateOauthTokenInternalServerErrorErrorResponse(apierrors.ErrorResponse{/* values here */})
```

## Union Discrimination

Use the `Type` field to determine which variant is active, then access the corresponding field:

```go
switch oauthTokenInternalServerError.Type {
	case apierrors.OauthTokenInternalServerErrorTypeOAuthErrorResponse:
		// oauthTokenInternalServerError.OAuthErrorResponse is populated
	case apierrors.OauthTokenInternalServerErrorTypeErrorResponse:
		// oauthTokenInternalServerError.ErrorResponse is populated
	default:
		// Unknown type - use oauthTokenInternalServerError.GetUnknownRaw() for raw JSON
}
```
