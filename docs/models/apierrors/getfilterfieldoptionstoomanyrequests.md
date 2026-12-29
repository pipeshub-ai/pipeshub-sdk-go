# GetFilterFieldOptionsTooManyRequests

The connected service rate-limited the request. Try again after `Retry-After` seconds when it is sent.


## Supported Types

### RateLimitErrorResponse

```go
getFilterFieldOptionsTooManyRequests := apierrors.CreateGetFilterFieldOptionsTooManyRequestsRateLimitErrorResponse(apierrors.RateLimitErrorResponse{/* values here */})
```

### ErrorResponse

```go
getFilterFieldOptionsTooManyRequests := apierrors.CreateGetFilterFieldOptionsTooManyRequestsErrorResponse(apierrors.ErrorResponse{/* values here */})
```

## Union Discrimination

Use the `Type` field to determine which variant is active, then access the corresponding field:

```go
switch getFilterFieldOptionsTooManyRequests.Type {
	case apierrors.GetFilterFieldOptionsTooManyRequestsTypeRateLimitErrorResponse:
		// getFilterFieldOptionsTooManyRequests.RateLimitErrorResponse is populated
	case apierrors.GetFilterFieldOptionsTooManyRequestsTypeErrorResponse:
		// getFilterFieldOptionsTooManyRequests.ErrorResponse is populated
	default:
		// Unknown type - use getFilterFieldOptionsTooManyRequests.GetUnknownRaw() for raw JSON
}
```
