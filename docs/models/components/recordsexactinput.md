# RecordsExactInput


## Supported Types

### AppliedFilterNodeInput

```go
recordsExactInput := components.CreateRecordsExactInputAppliedFilterNodeInput(components.AppliedFilterNodeInput{/* values here */})
```

### RedactedSource

```go
recordsExactInput := components.CreateRecordsExactInputRedactedSource(components.RedactedSource{/* values here */})
```

## Union Discrimination

Use the `Type` field to determine which variant is active, then access the corresponding field:

```go
switch recordsExactInput.Type {
	case components.RecordsExactInputTypeAppliedFilterNodeInput:
		// recordsExactInput.AppliedFilterNodeInput is populated
	case components.RecordsExactInputTypeRedactedSource:
		// recordsExactInput.RedactedSource is populated
}
```
