# UpdatePatKnowledgeLimitRequestKnowledgeLimit

What the token may see from now on, the same shape as
`KnowledgeLimit`, or `null` for everything its owner can see
(including sources added later). Sent, it must name at least one
id and at most 50 in all.



## Fields

| Field                                                                      | Type                                                                       | Required                                                                   | Description                                                                |
| -------------------------------------------------------------------------- | -------------------------------------------------------------------------- | -------------------------------------------------------------------------- | -------------------------------------------------------------------------- |
| `Apps`                                                                     | []`string`                                                                 | :heavy_minus_sign:                                                         | Whole connectors and collections.                                          |
| `RecordGroups`                                                             | []`string`                                                                 | :heavy_minus_sign:                                                         | Record groups (a drive, space or project), with the groups nested in them. |
| `Records`                                                                  | []`string`                                                                 | :heavy_minus_sign:                                                         | Folders or records, with everything under them.                            |