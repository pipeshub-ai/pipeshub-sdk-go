# ToggleConnectorResponseBody

The connector is in the requested state


## Fields

| Field                                                       | Type                                                        | Required                                                    | Description                                                 |
| ----------------------------------------------------------- | ----------------------------------------------------------- | ----------------------------------------------------------- | ----------------------------------------------------------- |
| `Success`                                                   | `bool`                                                      | :heavy_check_mark:                                          | N/A                                                         |
| `Enabled`                                                   | `*bool`                                                     | :heavy_minus_sign:                                          | The state sync or agent use is in now                       |
| `Changed`                                                   | `*bool`                                                     | :heavy_minus_sign:                                          | False when the connector was already in the requested state |
| `Message`                                                   | `*string`                                                   | :heavy_minus_sign:                                          | N/A                                                         |