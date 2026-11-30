# Images in VK notifications

**English** · [Russian](images.ru.md)

When an alert rule fires or resolves, Grafana uses the Image Renderer to capture the panel. Grafana publishes the file and includes its URL in the default webhook payload. To attach a photo to the VK message, VK Alerts downloads that file and uploads it to VK. To include a link in the message text, use a contact point template. [Images in Grafana Alerting notifications](https://grafana.com/docs/grafana/latest/alerting/configure-notifications/template-notifications/images-in-notifications/)

## Connect image storage

On a new installation, **Прикладывать фото к алёртам** (Attach photos to alerts) is on. With `provider = local`, leave **Адрес хранилища изображений** (Image storage URL) empty. VK Alerts appends `public/img/attachments/` to Grafana's root URL and shows the resulting address in the field. For `http://localhost:3000/`, the directory is `http://localhost:3000/public/img/attachments/`. For `https://example.org/grafana/`, it is `https://example.org/grafana/public/img/attachments/`.

For external storage, find the URL of a published screenshot in `alerts[].imageURL` in the default webhook payload. You can also add a link to the contact point's message and trigger a new alert to see the URL in VK. Copy the directory prefix shared by screenshots for that alert. For example, if the file URL is `https://images.example.org/grafana/cpu.png?signature=example`, enter `https://images.example.org/grafana/` and click **Сохранить** (Save). [Screenshot link template](#include-a-screenshot-link-in-the-message)

An upgrade keeps any directory you set manually. If you saved an empty field in version 0.2.0, photo attachments will be off after the upgrade. To use the automatic directory, turn on **Прикладывать фото к алёртам** (Attach photos to alerts) and click **Сохранить** (Save).

Use an HTTPS directory on your server or in object storage. Local deployments can also use HTTP on `localhost` or on a loopback IP address. The plugin checks the scheme, host, port and directory. The download preserves signed URL query parameters. Redirects are disabled, and both the Grafana and VK tokens are kept out of the download request. The URL must work from the plugin server without a browser login.

## Startup configuration

Grafana can apply organization settings from a YAML file at startup. After installing the plugin, place `vk-alerts.yaml` in `provisioning/plugins` (`/etc/grafana/provisioning/plugins` in the standard Docker image). Set the environment variables in the example on the Grafana container. [Grafana app provisioning](https://grafana.com/docs/grafana/latest/administration/provisioning/#plugins)

```yaml
apiVersion: 1
apps:
  - type: ebor-vkalerts-app
    org_id: 1
    disabled: false
    jsonData:
      peerId: "$VK_PEER_ID"
    secureJsonData:
      vkToken: "$VK_TOKEN"
      hmacSecret: "$VK_HMAC_SECRET"
```

Omit `jsonData.imageBaseUrl` or set it to `null` to use Grafana's automatic directory. For external storage, add `imageBaseUrl: "https://images.example.org/grafana/"` under `jsonData`. Set `imageBaseUrl: ""` for text-only notifications. If you manage settings with YAML, make permanent changes in this file. Grafana reads it at each startup.

## Test with an existing image

1. Place a PNG or JPEG up to 5 MiB in the configured directory.
2. Open **Alerting → Contact points**, select your Webhook contact point and click **Test**. Choose **Custom** and add an annotation named `image_url`. Set its value to the full file URL, for example `https://images.example.org/grafana/cpu.png`.
3. Click **Send test notification**. The VK conversation should receive one message with both the alert text and a photo attachment. You can use the same annotation in an alert rule. The plugin's **Отправить тестовый текст в VK** (Send a test text message to VK) button checks plain-text delivery.

## Capture a panel screenshot automatically

1. Connect your Grafana instance to the **Grafana Image Renderer** service. In Docker, the two services must be able to reach each other. With services named `grafana` and `renderer`, Grafana calls the renderer at `http://renderer:8081/render` and the renderer calls Grafana at `http://grafana:3000/`. Use the same secret for the renderer's `AUTH_TOKEN` and Grafana's `renderer_token`. [Install Grafana Image Renderer](https://grafana.com/docs/grafana/latest/setup-grafana/image-rendering/)
2. Enable screenshot capture and publishing. The example below is for a single Grafana instance that serves its own files. If you already use object storage for images, keep its existing `provider`. [Grafana screenshot settings](https://grafana.com/docs/grafana/latest/alerting/configure-notifications/template-notifications/images-in-notifications/)

   ```ini
   [rendering]
   server_url = http://renderer:8081/render
   callback_url = http://grafana:3000/
   renderer_token = <shared-renderer-secret>

   [unified_alerting.screenshots]
   capture = true
   upload_external_image_storage = true

   [external_image_storage]
   provider = local
   ```

3. Restart Grafana. With `provider = local`, Grafana publishes screenshots at `<root_url>/public/img/attachments/`. For a local test with `root_url = http://localhost:3000/`, this is `http://localhost:3000/public/img/attachments/`. If Grafana uses a subpath, include it in the URL. VK Alerts detects the local directory automatically. For object storage, enter its directory URL in the plugin settings.
4. Open a Grafana-managed test rule under **Alerting → Alert rules**. Under **Link dashboard and panel**, select a dashboard and a specific panel. Select the VK contact point and save the rule.
5. Trigger a **new firing alert**. For example, temporarily lower the test rule's threshold below the panel's current value. Allow time for rule evaluation, the pending period and the notification grouping delay. Check VK for the firing message and its photo or screenshot link, then restore the original threshold. The standard contact point test uses a synthetic alert. To exercise the renderer, trigger a state change in a rule linked to a panel.

With the local provider, Grafana serves the files at direct URLs. The Grafana process needs write access to the image directory. If you run multiple replicas, the replica handling the webhook must be able to access the screenshots. [Grafana image storage options](https://grafana.com/docs/grafana/latest/setup-grafana/configure-grafana/#external_image_storage)

## Include a screenshot link in the message

For text with a screenshot link, turn off **Прикладывать фото к алёртам** (Attach photos to alerts) and save the plugin settings. In the contact point, paste the template below into **Webhook → Message**. Leave **Custom Payload** empty and save the contact point. If you already have a custom message, add just the `range` loop to your template.

```gotemplate
{{ range .Alerts -}}
{{ with .ImageURL }}Panel screenshot — {{ . }}
{{ end -}}
{{ end -}}
{{ template "default.message" . }}
```

The template adds a link for every alert that has a screenshot. Alerts without a screenshot still produce their usual text. To generate screenshots automatically, follow the panel capture steps above. Recipients open links on their own devices, so configure Grafana with a server or storage address they can reach. A `localhost` link points to the recipient's device. [Image URL in the Grafana webhook payload](https://grafana.com/docs/grafana/latest/alerting/configure-notifications/manage-contact-points/integrations/webhook-notifier/#alert)

## If only the text arrives

- If you expected a photo attachment, check **Прикладывать фото к алёртам** (Attach photos to alerts) and the image directory in VK Alerts.
- If automatic capture fails, first test delivery of an existing file with `image_url`. Then check the rule's panel link and Grafana's renderer logs. A published screenshot appears in `alerts[].imageURL` in the default webhook payload. [Grafana webhook fields](https://grafana.com/docs/grafana/latest/alerting/configure-notifications/manage-contact-points/integrations/webhook-notifier/#alert)
- If the webhook includes an image but VK shows only text, look for `VK screenshot skipped` in the plugin log. The reason tells you whether to check the directory, URL expiration, file format or size, or the VK API response. For permission errors in `photos.*`, check that the community token has both photo and messaging permissions. [VK Photos API methods](https://github.com/VKCOM/vk-api-schema/blob/master/photos/methods.json)
- Each alert group gets at most **one photo**. The plugin checks alerts in order. For each alert it checks `imageURL` first, then `annotations.image_url`. It tries the first URL in the allowed directory once. If that upload fails, it still sends the alert text.
