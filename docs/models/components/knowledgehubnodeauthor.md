# KnowledgeHubNodeAuthor

Who wrote the record. Record rows only; `null` or absent for apps, groups and folders, and when no author is known.


## Fields

| Field                                       | Type                                        | Required                                    | Description                                 |
| ------------------------------------------- | ------------------------------------------- | ------------------------------------------- | ------------------------------------------- |
| `ID`                                        | `string`                                    | :heavy_check_mark:                          | User or person node id.                     |
| `Name`                                      | optionalnullable.OptionalNullable[`string`] | :heavy_minus_sign:                          | N/A                                         |
| `IsCurrentUser`                             | `bool`                                      | :heavy_check_mark:                          | True when the person is you.                |