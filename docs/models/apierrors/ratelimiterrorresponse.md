# RateLimitErrorResponse

The body every limiter in `rate-limit.middleware.ts` sends (the app-wide one and a route's own). It is not the `ErrorResponse` envelope: it carries `retryAfter` and no `requestId`.


## Fields

| Field                                                                                            | Type                                                                                             | Required                                                                                         | Description                                                                                      |
| ------------------------------------------------------------------------------------------------ | ------------------------------------------------------------------------------------------------ | ------------------------------------------------------------------------------------------------ | ------------------------------------------------------------------------------------------------ |
| `Error`                                                                                          | [components.RateLimitErrorResponseError](../../models/components/ratelimiterrorresponseerror.md) | :heavy_check_mark:                                                                               | N/A                                                                                              |
| `HTTPMeta`                                                                                       | [components.HTTPMetadata](../../models/components/httpmetadata.md)                               | :heavy_check_mark:                                                                               | N/A                                                                                              |