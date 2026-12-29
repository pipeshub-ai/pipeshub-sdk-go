# RunVerifyGate

G-05 deterministic checks run when the run says it is done.


## Fields

| Field                                                  | Type                                                   | Required                                               | Description                                            |
| ------------------------------------------------------ | ------------------------------------------------------ | ------------------------------------------------------ | ------------------------------------------------------ |
| `Checks`                                               | [][components.Check](../../models/components/check.md) | :heavy_check_mark:                                     | N/A                                                    |
| `OnFail`                                               | [components.OnFail](../../models/components/onfail.md) | :heavy_check_mark:                                     | N/A                                                    |
| `MaxRounds`                                            | `*int64`                                               | :heavy_minus_sign:                                     | N/A                                                    |