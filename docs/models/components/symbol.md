# Symbol

The smallest function, method or class around the line. Present for code records only.


## Fields

| Field                                                             | Type                                                              | Required                                                          | Description                                                       |
| ----------------------------------------------------------------- | ----------------------------------------------------------------- | ----------------------------------------------------------------- | ----------------------------------------------------------------- |
| `Kind`                                                            | `*string`                                                         | :heavy_minus_sign:                                                | `function`, `method`, `class` and so on.                          |
| `Name`                                                            | `*string`                                                         | :heavy_minus_sign:                                                | Qualified name, for example `method:Cart.compute_order_total_v2`. |
| `Signature`                                                       | `*string`                                                         | :heavy_minus_sign:                                                | N/A                                                               |
| `StartLine`                                                       | `*int64`                                                          | :heavy_minus_sign:                                                | N/A                                                               |
| `EndLine`                                                         | `*int64`                                                          | :heavy_minus_sign:                                                | N/A                                                               |