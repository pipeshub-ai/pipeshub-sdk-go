# AddAgentConversationMessageTooManyRequests

The model provider is rate limiting or out of quota, or the run's spending limit stopped it.


## Supported Types

### RateLimitErrorResponse

```go
addAgentConversationMessageTooManyRequests := apierrors.CreateAddAgentConversationMessageTooManyRequestsRateLimitErrorResponse(apierrors.RateLimitErrorResponse{/* values here */})
```

### ErrorResponse

```go
addAgentConversationMessageTooManyRequests := apierrors.CreateAddAgentConversationMessageTooManyRequestsErrorResponse(apierrors.ErrorResponse{/* values here */})
```

## Union Discrimination

Use the `Type` field to determine which variant is active, then access the corresponding field:

```go
switch addAgentConversationMessageTooManyRequests.Type {
	case apierrors.AddAgentConversationMessageTooManyRequestsTypeRateLimitErrorResponse:
		// addAgentConversationMessageTooManyRequests.RateLimitErrorResponse is populated
	case apierrors.AddAgentConversationMessageTooManyRequestsTypeErrorResponse:
		// addAgentConversationMessageTooManyRequests.ErrorResponse is populated
	default:
		// Unknown type - use addAgentConversationMessageTooManyRequests.GetUnknownRaw() for raw JSON
}
```
