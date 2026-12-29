# PersistedSemanticSearchCitationMetadataUnion

Citation metadata as persisted in MongoDB. Required fields mirror the
Mongoose schema's `required: true` flags; the rest are optional and
may come through as `null` because the AI retrieval service emits
explicit nulls for absent fields. `recordName` is required except on a
`chat` citation, which names no record and holds no text.



## Supported Types

### PersistedSemanticSearchCitationMetadata1

```go
persistedSemanticSearchCitationMetadataUnion := components.CreatePersistedSemanticSearchCitationMetadataUnionPersistedSemanticSearchCitationMetadata1(components.PersistedSemanticSearchCitationMetadata1{/* values here */})
```

### PersistedSemanticSearchCitationMetadata2

```go
persistedSemanticSearchCitationMetadataUnion := components.CreatePersistedSemanticSearchCitationMetadataUnionPersistedSemanticSearchCitationMetadata2(components.PersistedSemanticSearchCitationMetadata2{/* values here */})
```

## Union Discrimination

Use the `Type` field to determine which variant is active, then access the corresponding field:

```go
switch persistedSemanticSearchCitationMetadataUnion.Type {
	case components.PersistedSemanticSearchCitationMetadataUnionTypePersistedSemanticSearchCitationMetadata1:
		// persistedSemanticSearchCitationMetadataUnion.PersistedSemanticSearchCitationMetadata1 is populated
	case components.PersistedSemanticSearchCitationMetadataUnionTypePersistedSemanticSearchCitationMetadata2:
		// persistedSemanticSearchCitationMetadataUnion.PersistedSemanticSearchCitationMetadata2 is populated
	default:
		// Unknown type - use persistedSemanticSearchCitationMetadataUnion.GetUnknownRaw() for raw JSON
}
```
