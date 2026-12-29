# AuthenticateFinalResponse

All authentication steps complete. The access token is in the body; the refresh token is
in the body (`refreshToken`) unless the request sent `x-pipeshub-session: cookie`, in which
case it is set as the HttpOnly session cookie and the body says `session: cookie` instead.



## Fields

| Field                                                                            | Type                                                                             | Required                                                                         | Description                                                                      | Example                                                                          |
| -------------------------------------------------------------------------------- | -------------------------------------------------------------------------------- | -------------------------------------------------------------------------------- | -------------------------------------------------------------------------------- | -------------------------------------------------------------------------------- |
| `Message`                                                                        | `string`                                                                         | :heavy_check_mark:                                                               | Success message                                                                  | Fully authenticated                                                              |
| `AccessToken`                                                                    | `string`                                                                         | :heavy_check_mark:                                                               | JWT access token (1 hour expiry)                                                 |                                                                                  |
| `RefreshToken`                                                                   | `*string`                                                                        | :heavy_minus_sign:                                                               | JWT refresh token (7 days expiry). Absent when it was set as the session cookie. |                                                                                  |
| `Session`                                                                        | [*components.Session](../../models/components/session.md)                        | :heavy_minus_sign:                                                               | Present when the refresh token was set as the `sessionCookie` cookie.            |                                                                                  |