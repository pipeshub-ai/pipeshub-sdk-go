# Changelog

## 3.0.0

Built for PipesHub [v2.0.0](https://github.com/pipeshub-ai/pipeshub-ai/releases/tag/v2.0.0). Against another PipesHub release the SDK still works, but it logs one warning, and calls that release does not have fail.

### What's new

- **Exact search:** `SemanticSearch.GrepRecords` finds an exact string or a regular expression in your records and returns the matching lines.
- **Entity search:** `SemanticSearch.SearchEntities` finds people, topics, projects and other entities by name or meaning. `SemanticSearch.EntityNeighbors` returns an entity's records and related entities. It does not take a person or an organization (`400`).
- **Temporary chats:** pass `Temporary` when you start a streamed chat, and delete it for good with `Conversations.PurgeTemporaryConversation`.
- **Filters on chat:** limit an answer to records created or modified between two dates with `CreatedAfter`, `CreatedBefore`, `ModifiedAfter` and `ModifiedBefore`.
- **Uploads:** `KnowledgeBase.GetUploadReadiness` says whether an upload would be accepted before you send any file.
- **Connectors:** `ConnectorInstances.GetConnectorDeletionStatus` reports how far a connector's removal has got.
- **Personal access tokens:** `PersonalAccessTokens.UpdatePersonalAccessTokenKnowledgeLimit` changes what one of your own tokens can see.
- **Paging:** `Connector.NavigateKnowledgeGraph` accepts a `Cursor`, which pages past the limit on page numbers.

### Fixes

- **Request ids:** the id the SDK sends with each request no longer contains your user id. `RequestID()` on an `apierrors.APIError` returns the id to quote when you report a failure.

### Breaking changes and how to fix them

#### The import path ends in `/v3`

Replace `github.com/pipeshub-ai/pipeshub-sdk-go/v2` with `github.com/pipeshub-ai/pipeshub-sdk-go/v3` in your imports, then run:

```bash
go get github.com/pipeshub-ai/pipeshub-sdk-go/v3
```

#### Chat and agents need a token that belongs to a person

A chat or agent call made with an app's own `client_credentials` token now gets a `403`. Use a [personal access token](https://docs.pipeshub.com/developer/personal-access-tokens), or an OAuth token a person signed in for. Search still works with it.

#### Personal access tokens always expire

`PersonalAccessTokens.CreatePersonalAccessToken` no longer accepts `"never"` for `ExpiryDays`. Use `7`, `30`, `90` or `365`. Tokens you already have keep their expiry.

#### Connector credentials need a signed-in session

These calls now answer `403` to a personal access token or an OAuth access token. Use the PipesHub app, or the access token you get by signing in with `UserAccount.Authenticate`.

- `OAuthConfiguration.CreateOAuthConfig`, `OAuthConfiguration.UpdateOAuthConfig` and `OAuthConfiguration.DeleteOAuthConfig`
- `ConnectorConfiguration.UpdateConnectorAuthConfig`

Three more calls still work with a token, but accept only these fields from it. Any other field, such as `BaseURL` or `OauthConfigID`, gets a `403`:

- `ConnectorInstances.CreateConnectorInstance`: `ConnectorType`, `InstanceName`, `Scope`, `AuthType`, and in `Config` only `Sync`, `Filters` and an empty `Auth`
- `ConnectorConfiguration.UpdateConnectorConfig`: `Sync` and `Filters`
- `ConnectorRegistry.TestConnectorConnection`: `ConnectorID`, `AuthType` and an empty `Auth`, which tests the saved credentials

The password calls in `UserAccount` and the changes in `OrganizationAuthConfig` need a signed-in session too.

#### Stored secrets come back hidden

These calls used to give an administrator the stored client secret or key. They now return a placeholder (`••••••••`, or `****************` for web search):

- `OAuthConfiguration.ListOAuthConfigsByType` and `OAuthConfiguration.GetOAuthConfig`
- `WebSearch.GetWebSearchProviders`

To read the real value, send the access token of a signed-in administrator and set `Reveal` to `components.RevealStoredSecretsTrue.ToPointer()`. A personal access token or an OAuth access token can't do this. If your server sets `HIDE_SECRET_CONFIG=false`, the first two calls return the real value as before; `WebSearch.GetWebSearchProviders` does so only for a signed-in administrator.

#### Deleting from a collection is permanent

A collection has no trash any more, even if your server had it turned on in Labs. Keep your own copy of anything you may need again.

- `KnowledgeBase.DeleteRecord` and `KnowledgeBase.DeleteFolder` delete for good. `DeleteRecord` no longer returns `SoftDeleted` and `BatchID`.
- `KnowledgeBase.ListTrash` and `KnowledgeBase.RestoreRecord` always answer `403`.
- `KnowledgeBase.RestoreRecords` answers `200`, with `code: 403` for every id.

#### Some errors have another status

| Call | Before | Now |
|---|---|---|
| `UserAccount.ResetPassword` with a wrong current password | `401` | `400` |
| `Connector.GetRecordContent` of a record that does not exist | `403` | `404` |
| Archiving what is already archived, or unarchiving what is not (conversations, agent conversations, searches) | `400` | `409` |
| `OAuthApps.SuspendOAuthApp` on a suspended app, `OAuthApps.ActivateOAuthApp` on an active one | `400` | `409` |

#### A chat that fails now raises an error

`Conversations.CreateConversation`, `Conversations.AddMessage`, `Agents.CreateAgentConversation` and `Agents.AddAgentConversationMessage` used to return a normal result when the model failed partway. They now fail with that error's status, for example `429` for a rate limit. Handle the error instead of checking the answer for `"Error"`.

#### Some fields can be empty, and some are gone

- The name, type and connector of a source in a message's `AppliedFilters`, and the record name in a citation's metadata, can be missing. Check them before you use them.
- `OpenIDConnect.OauthUserInfo` no longer returns `Picture`.

#### Some arguments are stricter

- `Connector.NavigateKnowledgeGraph` refuses a `Page` above 50 with `400`. To read further, send the `Pagination.NextCursor` of the last answer as `Cursor`.
- `Agents.StreamAgentConversation` and `Agents.CreateAgentConversation` refuse a `ProjectID` with `403`: a chat with an agent can't be in a project. Start an assistant chat in the project instead.
- A `RunID` can be used once. The same one sent again within an hour gets a `409`.
- `IncludeRetrievalContext` works only for an organization admin or a service account. For anyone else it is ignored.
- `Conversations.RegenerateAnswer` accepts only `agent`, `internal_search` or `web_search` as `ChatMode`.
- When you create or configure a connector with filters, `sync` and `indexing` each need `Values`.

## 1.7.0

Compatible with PipesHub [v0.9.1](https://github.com/pipeshub-ai/pipeshub-ai/releases/tag/v0.9.1). This version is generated from the PipesHub v0.9.1 API spec. The changes for all three SDKs are also in the [PipesHub changelog](https://github.com/pipeshub-ai/pipeshub-ai/blob/main/changelog/0.9.0.md#sdks--170-typescript-python-go).

> **1.7.0 is a minor version, but it contains breaking changes.** Read the list below before you upgrade.

### What's new

- **Projects:** a new `Projects` namespace. You can create, list, get, update, delete, archive, unarchive, pin and unpin projects. You can also manage project members, the project knowledge base, and a project's conversations. `Conversations.SetConversationProject`, `Conversations.SetConversationProjectVisibility`, `Projects.SetAgentConversationProject` and `Projects.SetAgentConversationProjectVisibility` move a conversation into a project and set its visibility.
- **Non-streaming chat:** `Conversations.CreateConversation`, `Conversations.AddMessage`, `Agents.CreateAgentConversation` and `Agents.AddAgentConversationMessage` return the finished answer as JSON.
- **Stop a running answer:** `Conversations.CancelConversationStream` and `Agents.CancelAgentConversationStream`.
- **Examples:** `examples/` has one folder for each example, built against the published SDK.

### Breaking changes and how to fix them

#### Go `1.26.8` or newer is required

`go.mod` now declares `go 1.26.8` (it was `1.22`). Upgrade Go, or let Go download the toolchain with the default `GOTOOLCHAIN=auto`.

#### Renaming a conversation no longer returns `messages`

Get the messages with a second call.

```go
sdk.Conversations.UpdateConversationTitle(ctx, ...)
res, _ := sdk.Conversations.GetConversationByID(ctx, operations.GetConversationByIDRequest{ConversationID: id})
```

#### Delete agent conversation: `Conversation` can be empty

Check that the conversation exists before you read it.

```go
if c := res.AgentConversationDeleteResponse.Conversation; c != nil && c.StoredAgentConversation != nil {
    fmt.Println(c.StoredAgentConversation.ID)
}
```

#### Some type names changed

Use the new name. The data inside is the same.

| Old name | New name |
|---|---|
| `Meta` | `MessageFeedbackUpdateResponseMeta` |
| `ModelInfo` | `ConversationListItemModelInfo` |
| `IsArchived` | `ListAgentConversationsIsArchived` |
| `GetConversationByIDMessage` | `Message` |
| `GetConversationByIDMessageMessageType` | `MessageMessageType` |
| `GetConversationByIDContentFormat` | `ContentFormat` |
| `GetConversationByIDReferenceDatum` | `ReferenceDatum` |
| `GetConversationByIDAppliedFilters` | `AppliedFilters` |

The `UpdateConversationTitle*` message types are removed, because renaming a conversation no longer returns messages.

#### Two errors have a new error class

A `500` from `KnowledgeBase.UploadRecords` is now an `apierrors.ErrorResponse`. A `410` from `UserAccount.Authenticate` is now the default `apierrors.APIError` instead of an `apierrors.ErrorResponse`. Check for both.

```go
var apiErr *apierrors.APIError
var errResp *apierrors.ErrorResponse
if errors.As(err, &errResp) || errors.As(err, &apiErr) { ... }
```

#### `Success` is always `true`

On the delete-record, reindex-record, reindex-record-group and knowledge-hub-nodes responses, `Success` is no longer a public field. Use the method, or drop the check: a 200 response already means success.

```go
// ❌ if res.DeleteRecordResponseSchema.Success { ... }
// ✅
if res.DeleteRecordResponseSchema.GetSuccess() { ... }
```

#### A citation can have two shapes

A message citation is now a `CitationReference` or a `PopulatedCitationReference`. Read it through its wrapper.

```go
// ❌ c.CitationID
// ✅
for _, c := range msg.Citations {
    if c.CitationReference != nil { fmt.Println(*c.CitationReference.CitationID) }
}
```

### Behavior notes (not breaking)

- **Login on 22 endpoints** (OAuth apps, access tokens, user info, org auth config, reset password): these calls send only the user token. If you set up only an app token, add a user token.
  ```go
  s := pipeshub.New(pipeshub.WithSecurity(components.Security{BearerAuth: pipeshub.Pointer(userToken)}))
  ```
- **Stream event `data` stays a string.** Code that reads `ev.Data` keeps working.
