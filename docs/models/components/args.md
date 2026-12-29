# Args

The rest of the line as typed, or each argument by name.


## Supported Types

### 

```go
args := components.CreateArgsStr(string{/* values here */})
```

### 

```go
args := components.CreateArgsMapOfStr(map[string]string{/* values here */})
```

## Union Discrimination

Use the `Type` field to determine which variant is active, then access the corresponding field:

```go
switch args.Type {
	case components.ArgsTypeStr:
		// args.Str is populated
	case components.ArgsTypeMapOfStr:
		// args.MapOfStr is populated
}
```
