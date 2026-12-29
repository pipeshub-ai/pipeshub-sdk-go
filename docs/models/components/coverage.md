# Coverage

Whether the search covered everything it could have.


## Fields

| Field                                                                            | Type                                                                             | Required                                                                         | Description                                                                      |
| -------------------------------------------------------------------------------- | -------------------------------------------------------------------------------- | -------------------------------------------------------------------------------- | -------------------------------------------------------------------------------- |
| `Complete`                                                                       | `*bool`                                                                          | :heavy_minus_sign:                                                               | `false` when a time limit, a size limit or a failed source cut the search short. |
| `Note`                                                                           | `*string`                                                                        | :heavy_minus_sign:                                                               | What was missed, in plain words.                                                 |