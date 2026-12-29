# RecordGroupInput


## Supported Types

### AppliedFilterNodeInput

```go
recordGroupInput := components.CreateRecordGroupInputAppliedFilterNodeInput(components.AppliedFilterNodeInput{/* values here */})
```

### RedactedSource

```go
recordGroupInput := components.CreateRecordGroupInputRedactedSource(components.RedactedSource{/* values here */})
```

## Union Discrimination

Use the `Type` field to determine which variant is active, then access the corresponding field:

```go
switch recordGroupInput.Type {
	case components.RecordGroupInputTypeAppliedFilterNodeInput:
		// recordGroupInput.AppliedFilterNodeInput is populated
	case components.RecordGroupInputTypeRedactedSource:
		// recordGroupInput.RedactedSource is populated
}
```
