# MailRecord


## Fields

| Field                                               | Type                                                | Required                                            | Description                                         |
| --------------------------------------------------- | --------------------------------------------------- | --------------------------------------------------- | --------------------------------------------------- |
| `ID`                                                | `*string`                                           | :heavy_minus_sign:                                  | The record's id. Absent on some graph databases.    |
| `ThreadID`                                          | `*string`                                           | :heavy_minus_sign:                                  | N/A                                                 |
| `IsParent`                                          | `*bool`                                             | :heavy_minus_sign:                                  | N/A                                                 |
| `InternalDate`                                      | optionalnullable.OptionalNullable[`string`]         | :heavy_minus_sign:                                  | The mailbox's own time for the mail.                |
| `Subject`                                           | optionalnullable.OptionalNullable[`string`]         | :heavy_minus_sign:                                  | N/A                                                 |
| `Date`                                              | optionalnullable.OptionalNullable[`string`]         | :heavy_minus_sign:                                  | N/A                                                 |
| `From`                                              | optionalnullable.OptionalNullable[`string`]         | :heavy_minus_sign:                                  | N/A                                                 |
| `To`                                                | optionalnullable.OptionalNullable[[]`string`]       | :heavy_minus_sign:                                  | N/A                                                 |
| `Cc`                                                | optionalnullable.OptionalNullable[[]`string`]       | :heavy_minus_sign:                                  | N/A                                                 |
| `Bcc`                                               | optionalnullable.OptionalNullable[[]`string`]       | :heavy_minus_sign:                                  | As in the mailbox copy this record was synced from. |
| `MessageIDHeader`                                   | optionalnullable.OptionalNullable[`string`]         | :heavy_minus_sign:                                  | The mail's `Message-ID` header.                     |
| `HistoryID`                                         | optionalnullable.OptionalNullable[`string`]         | :heavy_minus_sign:                                  | N/A                                                 |
| `WebURL`                                            | optionalnullable.OptionalNullable[`string`]         | :heavy_minus_sign:                                  | N/A                                                 |
| `LabelIds`                                          | optionalnullable.OptionalNullable[[]`string`]       | :heavy_minus_sign:                                  | N/A                                                 |
| `ConversationIndex`                                 | optionalnullable.OptionalNullable[`string`]         | :heavy_minus_sign:                                  | The thread position Outlook gives a mail.           |