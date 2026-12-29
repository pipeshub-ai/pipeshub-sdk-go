# HandleOAuthCallbackBadRequest

Invalid request: a parameter or the body failed validation

Also returned, before authentication, when a query value, or any string in a JSON or form-encoded body, looks like markup to the app-wide XSS filter: an HTML tag, a script tag, `<iframe`, `<object`, `<embed` or `<svg` tag, a word starting with `on` followed by `=` (meant for inline event handlers such as `onerror=`, it also catches plain text such as `one=1`), a `javascript:` or `data:text/html` URL, an encoded script tag (`&lt;script`, `%3cscript`), or any string longer than 100,000 characters (`HTTP_BAD_REQUEST`, "HTML tags, scripts, and XSS content are not allowed in ...", naming the field or query parameter; a string over 100,000 characters is refused as too long instead). A JSON body that does not parse is refused the same way, also before authentication (`HTTP_BAD_REQUEST`, "The request body is not valid JSON.").



## Supported Types

### ConnectorOAuthCallbackFailureError

```go
handleOAuthCallbackBadRequest := apierrors.CreateHandleOAuthCallbackBadRequestConnectorOAuthCallbackFailureError(apierrors.ConnectorOAuthCallbackFailureError{/* values here */})
```

### ErrorResponse

```go
handleOAuthCallbackBadRequest := apierrors.CreateHandleOAuthCallbackBadRequestErrorResponse(apierrors.ErrorResponse{/* values here */})
```

## Union Discrimination

Use the `Type` field to determine which variant is active, then access the corresponding field:

```go
switch handleOAuthCallbackBadRequest.Type {
	case apierrors.HandleOAuthCallbackBadRequestTypeConnectorOAuthCallbackFailureError:
		// handleOAuthCallbackBadRequest.ConnectorOAuthCallbackFailureError is populated
	case apierrors.HandleOAuthCallbackBadRequestTypeErrorResponse:
		// handleOAuthCallbackBadRequest.ErrorResponse is populated
	default:
		// Unknown type - use handleOAuthCallbackBadRequest.GetUnknownRaw() for raw JSON
}
```
