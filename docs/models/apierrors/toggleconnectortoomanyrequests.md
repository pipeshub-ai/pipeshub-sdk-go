# ToggleConnectorTooManyRequests

The source rate-limited the connection test; nothing was turned on. Try again after `Retry-After` seconds when it is sent.


## Supported Types

### RateLimitErrorResponse

```go
toggleConnectorTooManyRequests := apierrors.CreateToggleConnectorTooManyRequestsRateLimitErrorResponse(apierrors.RateLimitErrorResponse{/* values here */})
```

### ErrorResponse

```go
toggleConnectorTooManyRequests := apierrors.CreateToggleConnectorTooManyRequestsErrorResponse(apierrors.ErrorResponse{/* values here */})
```

## Union Discrimination

Use the `Type` field to determine which variant is active, then access the corresponding field:

```go
switch toggleConnectorTooManyRequests.Type {
	case apierrors.ToggleConnectorTooManyRequestsTypeRateLimitErrorResponse:
		// toggleConnectorTooManyRequests.RateLimitErrorResponse is populated
	case apierrors.ToggleConnectorTooManyRequestsTypeErrorResponse:
		// toggleConnectorTooManyRequests.ErrorResponse is populated
	default:
		// Unknown type - use toggleConnectorTooManyRequests.GetUnknownRaw() for raw JSON
}
```
