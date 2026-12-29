# GetAllConversationsPagination


## Fields

| Field                                                           | Type                                                            | Required                                                        | Description                                                     |
| --------------------------------------------------------------- | --------------------------------------------------------------- | --------------------------------------------------------------- | --------------------------------------------------------------- |
| `Page`                                                          | `*int64`                                                        | :heavy_minus_sign:                                              | N/A                                                             |
| `Limit`                                                         | `*int64`                                                        | :heavy_minus_sign:                                              | N/A                                                             |
| `TotalCount`                                                    | `*int64`                                                        | :heavy_minus_sign:                                              | Matches, counted up to 1,000. `hasNextPage` is exact past that. |
| `TotalPages`                                                    | `*int64`                                                        | :heavy_minus_sign:                                              | N/A                                                             |
| `HasNextPage`                                                   | `*bool`                                                         | :heavy_minus_sign:                                              | N/A                                                             |
| `HasPrevPage`                                                   | `*bool`                                                         | :heavy_minus_sign:                                              | N/A                                                             |