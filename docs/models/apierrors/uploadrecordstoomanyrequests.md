# UploadRecordsTooManyRequests

Too many upload requests, or too many concurrent uploads for this user


## Supported Types

### RateLimitErrorResponse

```go
uploadRecordsTooManyRequests := apierrors.CreateUploadRecordsTooManyRequestsRateLimitErrorResponse(apierrors.RateLimitErrorResponse{/* values here */})
```

### ErrorResponse

```go
uploadRecordsTooManyRequests := apierrors.CreateUploadRecordsTooManyRequestsErrorResponse(apierrors.ErrorResponse{/* values here */})
```

## Union Discrimination

Use the `Type` field to determine which variant is active, then access the corresponding field:

```go
switch uploadRecordsTooManyRequests.Type {
	case apierrors.UploadRecordsTooManyRequestsTypeRateLimitErrorResponse:
		// uploadRecordsTooManyRequests.RateLimitErrorResponse is populated
	case apierrors.UploadRecordsTooManyRequestsTypeErrorResponse:
		// uploadRecordsTooManyRequests.ErrorResponse is populated
	default:
		// Unknown type - use uploadRecordsTooManyRequests.GetUnknownRaw() for raw JSON
}
```
