# OauthRevokeBadRequest

The body fails schema validation, or `client_id` or `client_secret` in the body differs from the
`Authorization: Basic` header (not checked for an agent credential): the flat OAuth body `{ "error": "invalid_request", "error_description": ... }`.

Also returned, before authentication, when a query value, or any string in a JSON or form-encoded body, looks like markup to the app-wide XSS filter: an HTML tag, a script tag, `<iframe`, `<object`, `<embed` or `<svg` tag, a word starting with `on` followed by `=` (meant for inline event handlers such as `onerror=`, it also catches plain text such as `one=1`), a `javascript:` or `data:text/html` URL, an encoded script tag (`&lt;script`, `%3cscript`), or any string longer than 100,000 characters (`HTTP_BAD_REQUEST`, "HTML tags, scripts, and XSS content are not allowed in ...", naming the field or query parameter; a string over 100,000 characters is refused as too long instead). A JSON body that does not parse is refused the same way, also before authentication (`HTTP_BAD_REQUEST`, "The request body is not valid JSON.").



## Supported Types

### OAuthErrorResponse

```go
oauthRevokeBadRequest := apierrors.CreateOauthRevokeBadRequestOAuthErrorResponse(apierrors.OAuthErrorResponse{/* values here */})
```

### ErrorResponse

```go
oauthRevokeBadRequest := apierrors.CreateOauthRevokeBadRequestErrorResponse(apierrors.ErrorResponse{/* values here */})
```

## Union Discrimination

Use the `Type` field to determine which variant is active, then access the corresponding field:

```go
switch oauthRevokeBadRequest.Type {
	case apierrors.OauthRevokeBadRequestTypeOAuthErrorResponse:
		// oauthRevokeBadRequest.OAuthErrorResponse is populated
	case apierrors.OauthRevokeBadRequestTypeErrorResponse:
		// oauthRevokeBadRequest.ErrorResponse is populated
	default:
		// Unknown type - use oauthRevokeBadRequest.GetUnknownRaw() for raw JSON
}
```
