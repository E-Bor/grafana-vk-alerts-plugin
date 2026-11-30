# Delivery and troubleshooting

**English** · [Russian](delivery.ru.md)

## How an alert reaches VK

Grafana Alerting groups alerts and calls the built-in Webhook contact point. Grafana validates the service account's bearer token and passes the request to the app backend through the Grafana Go SDK. For each request, the plugin uses the recipient and secrets from the organization settings supplied by Grafana. The backend verifies the HMAC signature, formats the message and calls `messages.send` over HTTPS with a single recipient in `peer_ids`. It reports success only when VK confirms the expected recipient and returns a message ID. [Grafana app plugin backends](https://grafana.com/developers/plugin-tools/how-to-guides/app-plugins/add-backend-component) · [VK message response schema](https://github.com/VKCOM/vk-api-schema/blob/master/messages/objects.json)

Grafana stores both plugin secrets in `secureJsonData` and the recipient in `jsonData.peerId`. When the browser reads the settings, it sees only whether each secret is set. To rotate a secret, enter its new value in the corresponding field. If you change the signing secret, also update **HMAC Secret** in the contact point. The contact point stores the Grafana service account token in its own secure settings.

When you save the settings, the form writes the same random `secretRevision` value to both the plain and encrypted settings. The backend uses it to detect stale secrets in Grafana's cache and returns HTTP 503 until the cache catches up. The form confirms the save once the backend sees the expected revision. If two updates receive the same database timestamp to the nearest second, the form checks the revision and retries the write after the clock advances to the next second.

| App endpoint | Required access | Purpose |
| --- | --- | --- |
| `POST /resources/webhook` | Access to the app in Grafana and a valid signature | Deliver an alert |
| `POST /resources/test` | Grafana organization administrator | Send a fixed test message to the saved conversation |
| `GET /health` | Grafana permission to check plugin health | Check that the required settings are present |

All paths in the table are relative to `/api/plugins/ebor-vkalerts-app`. The webhook signature is an HMAC-SHA256 over the timestamp, a literal `:` and the raw request body, in that order. The receiver accepts timestamps within five minutes of its own clock. If the payload contains a nonzero `orgId`, it must match the request's organization. The request body limit is 1 MiB. [Grafana webhook payload and signature](https://grafana.com/docs/grafana/latest/alerting/configure-notifications/manage-contact-points/integrations/webhook-notifier/)

## Message content

The plugin labels a `firing` group as firing and a `resolved` group as resolved. It preserves the title and message from Grafana's notification templates. If the message is empty, the plugin builds it from alert names, instances and annotations. For a single alert it includes a link to the rule. For a group it includes the Grafana URL when the notification provides one.

Each VK message can contain up to 4096 bytes of text. When the plugin shortens a message, it keeps whole characters, a truncation marker and the link. If Grafana's **Max Alerts** setting limits the group size, the message ends with the number of omitted alerts.

With photo attachments enabled, the plugin reads the allowed directory from `jsonData.imageBaseUrl` or derives `<root_url>/public/img/attachments/` from the Grafana SDK configuration. If an image URL in the group matches that directory, the plugin downloads up to 5 MiB. It calls `photos.getMessagesUploadServer` for the configured `peer_id`, uploads the file to that server in the `photo` field and calls `photos.saveMessagesPhoto`. The resulting photo ID goes into the `attachment` field of `messages.send`. [VK SDK photo upload example](https://github.com/VKCOM/vk-php-sdk#52-uploading-photos-into-a-private-message) · [Screenshot setup](images.md)

## Retries and delivery guarantees

The plugin allows up to 10 seconds to send a VK message and up to 3 seconds per HTTP request. It makes up to three attempts with increasing, randomized delays after network failures, HTTP 408, 429 or 5xx responses, VK errors 1, 6, 9, 10 or 29, or an unreadable acknowledgement. It honors `Retry-After` within the time available. If the requested delay exceeds the remaining time, it returns a temporary error to Grafana. Canceling the incoming request also cancels the wait and any outgoing request. [VK error codes](https://github.com/VKCOM/vk-api-schema/blob/master/errors.json)

Photo preparation has a separate time limit of 6 seconds. If the incoming request has less than 3 seconds left, the plugin sends the text immediately. Otherwise it reserves 3 seconds to send the message. Each plugin process prepares up to four photos at once. If all four slots are in use or any preparation step fails, the plugin sends the text alone. If VK returns a permanent error rejecting a message with a photo, the plugin drops the attachment and immediately retries once with the same message identifier. If the response is ambiguous, retries reuse the uploaded attachment.

All attempts for one signed request use the same nonzero `random_id`. Replaying the same body with the same signature produces the same ID, even on a different replica. Signing the request with a new timestamp in a different second produces a new ID, which allows scheduled reminders. If an acknowledgement is lost and the notification is signed again after delivery, the recipient may see a duplicate. Delivery is synchronous. After the plugin returns an error, further attempts depend on Grafana Alerting and the notification settings. [VK random_id parameter](https://github.com/VKCOM/vk-api-schema/blob/master/messages/methods.json)

## Troubleshooting

| Symptom | What to check |
| --- | --- |
| The plugin is missing from the catalog | The extracted plugin directory should contain `plugin.json`, `module.js` and an executable for the server platform. Check the list of allowed unsigned plugin IDs and Grafana's startup log. |
| The direct VK test succeeds, but the contact point test returns 401 | The URL must point to Grafana. Check the service account token, its expiration date and the `Bearer` scheme. |
| Grafana or the plugin returns 403 | Check the organization and the account's access to the app. For the webhook, verify the shared secret, both header names and the clocks. The direct test button requires the organization Admin role. |
| HTTP 400 or 413 | Use the default webhook JSON and leave **Custom Payload** empty. For a group that exceeds the size limit, reduce **Max Alerts**. |
| HTTP 422 with a VK error code | For codes 5, 7 or 27, check the community token and its permissions. For 901, 902 or 917, check `peer_id`, the community's invitation to the chat and whether the recipient allows messages. |
| HTTP 503 | Check the required settings, outbound access to VK, rate limits and VK API availability. For VK code 6, reduce the request rate using Grafana grouping and notification policies. |
| Both tests pass, but alerts from rules never arrive | Check the selected contact point, notification policy label matchers, grouping intervals, mute timings and silences. |

The `VK delivery failed` backend log entry includes the organization and error category. The message text, access tokens and raw VK response are excluded from this entry.
