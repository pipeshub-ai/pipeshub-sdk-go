# CreateConversationTooManyRequests

The model provider is rate limiting or out of quota, or the run's spending limit stopped it.


## Supported Types

### RateLimitErrorResponse

```go
createConversationTooManyRequests := apierrors.CreateCreateConversationTooManyRequestsRateLimitErrorResponse(apierrors.RateLimitErrorResponse{/* values here */})
```

### ErrorResponse

```go
createConversationTooManyRequests := apierrors.CreateCreateConversationTooManyRequestsErrorResponse(apierrors.ErrorResponse{/* values here */})
```

## Union Discrimination

Use the `Type` field to determine which variant is active, then access the corresponding field:

```go
switch createConversationTooManyRequests.Type {
	case apierrors.CreateConversationTooManyRequestsTypeRateLimitErrorResponse:
		// createConversationTooManyRequests.RateLimitErrorResponse is populated
	case apierrors.CreateConversationTooManyRequestsTypeErrorResponse:
		// createConversationTooManyRequests.ErrorResponse is populated
	default:
		// Unknown type - use createConversationTooManyRequests.GetUnknownRaw() for raw JSON
}
```
