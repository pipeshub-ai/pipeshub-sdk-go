# Resource

RFC 8707 resource indicator (authorization_code and refresh_token grants). This
instance's `/mcp` URL gets an access token whose `aud` is that URL, which `/mcp`
accepts; any other value is `400 invalid_target`. An authorization_code request
without it gets a token with no audience, as before. A refresh without it keeps the
audience of the refresh token; naming another resource is `400 invalid_target`.



## Supported Types

### 

```go
resource := components.CreateResourceStr(string{/* values here */})
```

### 

```go
resource := components.CreateResourceArrayOfStr([]string{/* values here */})
```

## Union Discrimination

Use the `Type` field to determine which variant is active, then access the corresponding field:

```go
switch resource.Type {
	case components.ResourceTypeStr:
		// resource.Str is populated
	case components.ResourceTypeArrayOfStr:
		// resource.ArrayOfStr is populated
}
```
