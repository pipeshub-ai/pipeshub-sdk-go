# GrepResponse

Result of `POST /search/grep`.


## Fields

| Field                                                            | Type                                                             | Required                                                         | Description                                                      | Example                                                          |
| ---------------------------------------------------------------- | ---------------------------------------------------------------- | ---------------------------------------------------------------- | ---------------------------------------------------------------- | ---------------------------------------------------------------- |
| `Status`                                                         | `*string`                                                        | :heavy_minus_sign:                                               | N/A                                                              | success                                                          |
| `Pattern`                                                        | `*string`                                                        | :heavy_minus_sign:                                               | N/A                                                              |                                                                  |
| `Regex`                                                          | `*bool`                                                          | :heavy_minus_sign:                                               | N/A                                                              |                                                                  |
| `TotalRecords`                                                   | `*int64`                                                         | :heavy_minus_sign:                                               | N/A                                                              |                                                                  |
| `Records`                                                        | [][components.GrepRecord](../../models/components/greprecord.md) | :heavy_minus_sign:                                               | N/A                                                              |                                                                  |
| `Coverage`                                                       | [*components.Coverage](../../models/components/coverage.md)      | :heavy_minus_sign:                                               | Whether the search covered everything it could have.             |                                                                  |