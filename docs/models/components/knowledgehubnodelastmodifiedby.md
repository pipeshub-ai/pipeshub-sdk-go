# KnowledgeHubNodeLastModifiedBy

Who last changed the record. Record rows only; `null` or absent otherwise.


## Fields

| Field                                       | Type                                        | Required                                    | Description                                 |
| ------------------------------------------- | ------------------------------------------- | ------------------------------------------- | ------------------------------------------- |
| `ID`                                        | `string`                                    | :heavy_check_mark:                          | User or person node id.                     |
| `Name`                                      | optionalnullable.OptionalNullable[`string`] | :heavy_minus_sign:                          | N/A                                         |
| `IsCurrentUser`                             | `bool`                                      | :heavy_check_mark:                          | True when the person is you.                |