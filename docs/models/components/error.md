# Error

Human-readable error message from the gateway or downstream stream service. A failed PDF
conversion answers an object with the message and why it failed instead.



## Supported Types

### 

```go
error := components.CreateErrorStr(string{/* values here */})
```

### StreamRecordErrorResponseError

```go
error := components.CreateErrorStreamRecordErrorResponseError(components.StreamRecordErrorResponseError{/* values here */})
```

## Union Discrimination

Use the `Type` field to determine which variant is active, then access the corresponding field:

```go
switch error.Type {
	case components.ErrorTypeStr:
		// error.Str is populated
	case components.ErrorTypeStreamRecordErrorResponseError:
		// error.StreamRecordErrorResponseError is populated
	default:
		// Unknown type - use error.GetUnknownRaw() for raw JSON
}
```
