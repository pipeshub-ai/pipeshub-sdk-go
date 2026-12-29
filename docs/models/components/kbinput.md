# KbInput


## Supported Types

### AppliedFilterNodeInput

```go
kbInput := components.CreateKbInputAppliedFilterNodeInput(components.AppliedFilterNodeInput{/* values here */})
```

### RedactedSource

```go
kbInput := components.CreateKbInputRedactedSource(components.RedactedSource{/* values here */})
```

## Union Discrimination

Use the `Type` field to determine which variant is active, then access the corresponding field:

```go
switch kbInput.Type {
	case components.KbInputTypeAppliedFilterNodeInput:
		// kbInput.AppliedFilterNodeInput is populated
	case components.KbInputTypeRedactedSource:
		// kbInput.RedactedSource is populated
}
```
