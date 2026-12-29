# Purge

The purge's progress on a deleted user.


## Fields

| Field                                                                          | Type                                                                           | Required                                                                       | Description                                                                    |
| ------------------------------------------------------------------------------ | ------------------------------------------------------------------------------ | ------------------------------------------------------------------------------ | ------------------------------------------------------------------------------ |
| `RequestedAt`                                                                  | `*float64`                                                                     | :heavy_minus_sign:                                                             | When the purge was asked for (epoch ms).                                       |
| `Attempts`                                                                     | `*int64`                                                                       | :heavy_minus_sign:                                                             | N/A                                                                            |
| `LastError`                                                                    | `*string`                                                                      | :heavy_minus_sign:                                                             | N/A                                                                            |
| `HeirUserID`                                                                   | `*string`                                                                      | :heavy_minus_sign:                                                             | The admin who took over what the deleted user owned; absent when nobody could. |