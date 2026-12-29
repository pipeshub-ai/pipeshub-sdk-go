# EntityNeighborsResponseRecord

The one date shown for a record, under the key that says what it is: `modified` (last change in the source), `dated` (the document's own date), `fileModified` (the file's last change) or `uploaded` (when it was added). Absent when the record has no date. The same shape in `POST /search/entities` and `POST /search/entities/neighbors`.


## Fields

| Field                                       | Type                                        | Required                                    | Description                                 | Example                                     |
| ------------------------------------------- | ------------------------------------------- | ------------------------------------------- | ------------------------------------------- | ------------------------------------------- |
| `Modified`                                  | `*string`                                   | :heavy_minus_sign:                          | N/A                                         | 2026-04-30                                  |
| `Dated`                                     | `*string`                                   | :heavy_minus_sign:                          | N/A                                         | 2026-04-30                                  |
| `FileModified`                              | `*string`                                   | :heavy_minus_sign:                          | N/A                                         | 2026-04-30                                  |
| `Uploaded`                                  | `*string`                                   | :heavy_minus_sign:                          | N/A                                         | 2026-04-30                                  |
| `RecordID`                                  | `*string`                                   | :heavy_minus_sign:                          | N/A                                         |                                             |
| `RecordName`                                | `*string`                                   | :heavy_minus_sign:                          | N/A                                         |                                             |
| `RecordType`                                | `*string`                                   | :heavy_minus_sign:                          | N/A                                         |                                             |
| `App`                                       | `*string`                                   | :heavy_minus_sign:                          | N/A                                         |                                             |
| `WebURL`                                    | optionalnullable.OptionalNullable[`string`] | :heavy_minus_sign:                          | N/A                                         |                                             |