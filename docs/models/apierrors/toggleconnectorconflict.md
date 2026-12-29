# ToggleConnectorConflict

A Local FS desktop refusal, the connector is locked, or it is being deleted. Also, with nothing turned on, the connection to the source has expired or been revoked (reconnect it from Connector Settings), or the server may not reach the source's address (a self-hosted URL that does not resolve or is not allowed); the message says which.


## Supported Types

### LocalFsDesktopRefusalError

```go
toggleConnectorConflict := apierrors.CreateToggleConnectorConflictLocalFsDesktopRefusalError(apierrors.LocalFsDesktopRefusalError{/* values here */})
```

### ErrorResponse

```go
toggleConnectorConflict := apierrors.CreateToggleConnectorConflictErrorResponse(apierrors.ErrorResponse{/* values here */})
```

## Union Discrimination

Use the `Type` field to determine which variant is active, then access the corresponding field:

```go
switch toggleConnectorConflict.Type {
	case apierrors.ToggleConnectorConflictTypeLocalFsDesktopRefusalError:
		// toggleConnectorConflict.LocalFsDesktopRefusalError is populated
	case apierrors.ToggleConnectorConflictTypeErrorResponse:
		// toggleConnectorConflict.ErrorResponse is populated
	default:
		// Unknown type - use toggleConnectorConflict.GetUnknownRaw() for raw JSON
}
```
