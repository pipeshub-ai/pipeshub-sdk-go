# AppInput


## Supported Types

### AppliedFilterNodeInput

```go
appInput := components.CreateAppInputAppliedFilterNodeInput(components.AppliedFilterNodeInput{/* values here */})
```

### RedactedSource

```go
appInput := components.CreateAppInputRedactedSource(components.RedactedSource{/* values here */})
```

## Union Discrimination

Use the `Type` field to determine which variant is active, then access the corresponding field:

```go
switch appInput.Type {
	case components.AppInputTypeAppliedFilterNodeInput:
		// appInput.AppliedFilterNodeInput is populated
	case components.AppInputTypeRedactedSource:
		// appInput.RedactedSource is populated
}
```
