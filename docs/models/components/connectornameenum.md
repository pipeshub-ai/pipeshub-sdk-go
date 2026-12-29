# ConnectorNameEnum

Name of the source connector. Mirrors the values of the backend
`Connectors` enum (`backend/python/app/config/constants/arangodb.py`);
records store the enum value (e.g. Google Drive is `DRIVE`,
SharePoint Online is `SHAREPOINT ONLINE`), not the enum member name.


## Example Usage

```go
import (
	"github.com/pipeshub-ai/pipeshub-sdk-go/v3/models/components"
)

value := components.ConnectorNameEnumDrive

// Open enum: custom values can be created with a direct type cast
custom := components.ConnectorNameEnum("custom_value")
```


## Values

| Name                                            | Value                                           |
| ----------------------------------------------- | ----------------------------------------------- |
| `ConnectorNameEnumDrive`                        | DRIVE                                           |
| `ConnectorNameEnumDriveWorkspace`               | DRIVE WORKSPACE                                 |
| `ConnectorNameEnumGmail`                        | GMAIL                                           |
| `ConnectorNameEnumGmailWorkspace`               | GMAIL WORKSPACE                                 |
| `ConnectorNameEnumCalendar`                     | CALENDAR                                        |
| `ConnectorNameEnumOnedrive`                     | ONEDRIVE                                        |
| `ConnectorNameEnumSharepointOnline`             | SHAREPOINT ONLINE                               |
| `ConnectorNameEnumOutlook`                      | OUTLOOK                                         |
| `ConnectorNameEnumOutlookPersonal`              | OUTLOOK PERSONAL                                |
| `ConnectorNameEnumOutlookCalendar`              | OUTLOOK CALENDAR                                |
| `ConnectorNameEnumMicrosoftTeams`               | MICROSOFT TEAMS                                 |
| `ConnectorNameEnumNotion`                       | NOTION                                          |
| `ConnectorNameEnumNotionPersonal`               | NOTION PERSONAL                                 |
| `ConnectorNameEnumSlack`                        | SLACK                                           |
| `ConnectorNameEnumSlackWorkspace`               | SLACK WORKSPACE                                 |
| `ConnectorNameEnumKb`                           | KB                                              |
| `ConnectorNameEnumConfluence`                   | CONFLUENCE                                      |
| `ConnectorNameEnumConfluenceDataCenter`         | CONFLUENCE DATA CENTER                          |
| `ConnectorNameEnumConfluenceDataCenterPersonal` | CONFLUENCE DATA CENTER PERSONAL                 |
| `ConnectorNameEnumJira`                         | JIRA                                            |
| `ConnectorNameEnumJiraPersonal`                 | JIRA PERSONAL                                   |
| `ConnectorNameEnumJiraCloudPersonal`            | JIRA CLOUD PERSONAL                             |
| `ConnectorNameEnumJiraDataCenter`               | JIRA DATA CENTER                                |
| `ConnectorNameEnumJiraDataCenterPersonal`       | JIRA DATA CENTER PERSONAL                       |
| `ConnectorNameEnumBox`                          | BOX                                             |
| `ConnectorNameEnumBoxPersonal`                  | BOX PERSONAL                                    |
| `ConnectorNameEnumNextcloud`                    | NEXTCLOUD                                       |
| `ConnectorNameEnumDropbox`                      | DROPBOX                                         |
| `ConnectorNameEnumDropboxPersonal`              | DROPBOX PERSONAL                                |
| `ConnectorNameEnumWeb`                          | WEB                                             |
| `ConnectorNameEnumBookstack`                    | BOOKSTACK                                       |
| `ConnectorNameEnumDrupalWiki`                   | DRUPAL WIKI                                     |
| `ConnectorNameEnumGithub`                       | GITHUB                                          |
| `ConnectorNameEnumGithubTeams`                  | GITHUB TEAMS                                    |
| `ConnectorNameEnumServicenow`                   | SERVICENOW                                      |
| `ConnectorNameEnumSalesforce`                   | SALESFORCE                                      |
| `ConnectorNameEnumS3`                           | S3                                              |
| `ConnectorNameEnumMinio`                        | MINIO                                           |
| `ConnectorNameEnumCloudflareR2`                 | CLOUDFLARE R2                                   |
| `ConnectorNameEnumGcs`                          | GCS                                             |
| `ConnectorNameEnumAzureBlob`                    | AZURE BLOB                                      |
| `ConnectorNameEnumAzureFiles`                   | AZURE FILES                                     |
| `ConnectorNameEnumLinear`                       | LINEAR                                          |
| `ConnectorNameEnumZammad`                       | ZAMMAD                                          |
| `ConnectorNameEnumZendesk`                      | ZENDESK                                         |
| `ConnectorNameEnumZoom`                         | ZOOM                                            |
| `ConnectorNameEnumGitlab`                       | GITLAB                                          |
| `ConnectorNameEnumGitlabPersonal`               | GITLAB PERSONAL                                 |
| `ConnectorNameEnumSnowflake`                    | SNOWFLAKE                                       |
| `ConnectorNameEnumPostgresql`                   | POSTGRESQL                                      |
| `ConnectorNameEnumMariadb`                      | MARIADB                                         |
| `ConnectorNameEnumUnknown`                      | UNKNOWN                                         |
| `ConnectorNameEnumRss`                          | RSS                                             |
| `ConnectorNameEnumLocalFs`                      | LOCAL_FS                                        |
| `ConnectorNameEnumCodingSandbox`                | CODING_SANDBOX                                  |
| `ConnectorNameEnumDatabaseSandbox`              | DATABASE_SANDBOX                                |
| `ConnectorNameEnumImageGeneration`              | IMAGE_GENERATION                                |
| `ConnectorNameEnumAttachments`                  | ATTACHMENTS                                     |
| `ConnectorNameEnumDemo`                         | DEMO                                            |
| `ConnectorNameEnumSmb`                          | SMB                                             |
| `ConnectorNameEnumCifs`                         | CIFS                                            |