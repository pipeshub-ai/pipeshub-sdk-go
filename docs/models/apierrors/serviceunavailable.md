# ServiceUnavailable

The provider reported `temporarily_unavailable`, or PipesHub's own storage did not respond; try again. The connector
service being unreachable is answered with the standard error body instead.



## Supported Types

### ConnectorOAuthCallbackFailureError

```go
serviceUnavailable := apierrors.CreateServiceUnavailableConnectorOAuthCallbackFailureError(apierrors.ConnectorOAuthCallbackFailureError{/* values here */})
```

### ErrorResponse

```go
serviceUnavailable := apierrors.CreateServiceUnavailableErrorResponse(apierrors.ErrorResponse{/* values here */})
```

## Union Discrimination

Use the `Type` field to determine which variant is active, then access the corresponding field:

```go
switch serviceUnavailable.Type {
	case apierrors.ServiceUnavailableTypeConnectorOAuthCallbackFailureError:
		// serviceUnavailable.ConnectorOAuthCallbackFailureError is populated
	case apierrors.ServiceUnavailableTypeErrorResponse:
		// serviceUnavailable.ErrorResponse is populated
	default:
		// Unknown type - use serviceUnavailable.GetUnknownRaw() for raw JSON
}
```
