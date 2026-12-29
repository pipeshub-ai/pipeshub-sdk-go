# AddMessageTooManyRequests

The model provider is rate limiting or out of quota, or the run's spending limit stopped it.


## Supported Types

### RateLimitErrorResponse

```go
addMessageTooManyRequests := apierrors.CreateAddMessageTooManyRequestsRateLimitErrorResponse(apierrors.RateLimitErrorResponse{/* values here */})
```

### ErrorResponse

```go
addMessageTooManyRequests := apierrors.CreateAddMessageTooManyRequestsErrorResponse(apierrors.ErrorResponse{/* values here */})
```

## Union Discrimination

Use the `Type` field to determine which variant is active, then access the corresponding field:

```go
switch addMessageTooManyRequests.Type {
	case apierrors.AddMessageTooManyRequestsTypeRateLimitErrorResponse:
		// addMessageTooManyRequests.RateLimitErrorResponse is populated
	case apierrors.AddMessageTooManyRequestsTypeErrorResponse:
		// addMessageTooManyRequests.ErrorResponse is populated
	default:
		// Unknown type - use addMessageTooManyRequests.GetUnknownRaw() for raw JSON
}
```
