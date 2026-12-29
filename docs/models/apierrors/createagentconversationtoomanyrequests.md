# CreateAgentConversationTooManyRequests

The model provider is rate limiting or out of quota, or the run's spending limit stopped it.


## Supported Types

### RateLimitErrorResponse

```go
createAgentConversationTooManyRequests := apierrors.CreateCreateAgentConversationTooManyRequestsRateLimitErrorResponse(apierrors.RateLimitErrorResponse{/* values here */})
```

### ErrorResponse

```go
createAgentConversationTooManyRequests := apierrors.CreateCreateAgentConversationTooManyRequestsErrorResponse(apierrors.ErrorResponse{/* values here */})
```

## Union Discrimination

Use the `Type` field to determine which variant is active, then access the corresponding field:

```go
switch createAgentConversationTooManyRequests.Type {
	case apierrors.CreateAgentConversationTooManyRequestsTypeRateLimitErrorResponse:
		// createAgentConversationTooManyRequests.RateLimitErrorResponse is populated
	case apierrors.CreateAgentConversationTooManyRequestsTypeErrorResponse:
		// createAgentConversationTooManyRequests.ErrorResponse is populated
	default:
		// Unknown type - use createAgentConversationTooManyRequests.GetUnknownRaw() for raw JSON
}
```
