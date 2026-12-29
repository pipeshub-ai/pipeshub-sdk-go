# RecordInput


## Supported Types

### AppliedFilterNodeInput

```go
recordInput := components.CreateRecordInputAppliedFilterNodeInput(components.AppliedFilterNodeInput{/* values here */})
```

### RedactedSource

```go
recordInput := components.CreateRecordInputRedactedSource(components.RedactedSource{/* values here */})
```

## Union Discrimination

Use the `Type` field to determine which variant is active, then access the corresponding field:

```go
switch recordInput.Type {
	case components.RecordInputTypeAppliedFilterNodeInput:
		// recordInput.AppliedFilterNodeInput is populated
	case components.RecordInputTypeRedactedSource:
		// recordInput.RedactedSource is populated
}
```
