# VK Alerts for Grafana

**English** · [Russian](README.ru.md)

Receive firing and resolved alerts in a private conversation or group chat on VK. Your VK community sends the messages. Each Grafana organization can choose its own conversation. [Plugin overview](src/README.md)

### 1. Prepare a VK conversation

Enable community messages in VK. In the community's API settings, create a community access token with the **Community messages** permission. Add **Photos** if you want to attach screenshots. For direct messages, send a message to the community first. For a group chat, allow users to invite the community to chats, add it to the conversation and send a message there.

You'll need the conversation's `peer_id` as seen by the community. For direct messages, use the numeric VK user ID. For a group chat, look up the ID in the community's conversation list. [How to find the peer ID](docs/installation.md#how-to-find-the-peer-id)

### 2. Install VK Alerts from a ZIP file

You'll need access to a self-hosted Grafana server running version 12.4 or later. Use an existing `ebor-vkalerts-app-0.3.1.zip` or run `make build` from the repository root. The command creates `artifacts/ebor-vkalerts-app-0.3.1.zip` with binaries for Linux on amd64 and arm64. [Build requirements](docs/development.md)

Follow the steps for your deployment. Both examples allow Grafana to load this unsigned plugin by its ID, `ebor-vkalerts-app`. If you already allow other unsigned plugins, append this ID to the comma-separated list.

#### Docker Compose

Copy the ZIP to the directory containing `compose.yaml` on the Docker host. Unpack it there.

```sh
mkdir -p plugins
unzip ebor-vkalerts-app-0.3.1.zip -d plugins
```

Add the environment variable and bind mount to your existing Grafana service in `compose.yaml`. Keep the service's other settings and its data volume.

```yaml
services:
  grafana:
    environment:
      GF_PLUGINS_ALLOW_LOADING_UNSIGNED_PLUGINS: ebor-vkalerts-app
    volumes:
      - ./plugins/ebor-vkalerts-app:/var/lib/grafana/plugins/ebor-vkalerts-app:ro
```

Apply the changes. If your service has a different name, use it in place of `grafana`.

```sh
docker compose up -d grafana
```

#### Linux with systemd

Copy the ZIP to the server and run this command from the directory containing the archive. If you set a custom `paths.plugins` in Grafana, use that destination directory.

```sh
sudo unzip ebor-vkalerts-app-0.3.1.zip -d /var/lib/grafana/plugins
```

In `/etc/grafana/grafana.ini`, set the following option in the `[plugins]` section.

```ini
[plugins]
allow_loading_unsigned_plugins = ebor-vkalerts-app
```

Restart the Grafana service.

```sh
sudo systemctl restart grafana-server
```

#### Enable the plugin and send a test message

With the default plugin directory, Grafana should find `/var/lib/grafana/plugins/ebor-vkalerts-app/plugin.json`. [Installation and upgrades](docs/installation.md)

As a Grafana organization administrator, open **Administration → Plugins and data → Plugins → VK Alerts**. Click **Enable** if Grafana prompts you. Open **Настройки** (Settings), enter the conversation ID, your VK community token and a random signing secret from your password manager. Save the settings and click **Отправить тестовый текст в VK** (Send a test text message to VK). The test message should appear in the conversation you selected.

### 3. Connect Grafana Alerting

The plugin's **Настройки** (Settings) tab links to the relevant pages in your Grafana instance and shows the webhook field values. In the same Grafana organization, open **Administration → Users and access → Service accounts**. Create a service account with the **Viewer** role and generate a token for it. Go to **Alerting → Contact points** and add a contact point with the **Webhook** integration. Some Grafana versions put **Contact points** under **Notification configuration**.

| Contact point field | Value |
| --- | --- |
| URL | Copy the webhook URL from VK Alerts. The Grafana server must be able to reach it. |
| HTTP Method | `POST` |
| Authorization Header - Scheme | `Bearer` |
| Authorization Header - Credentials | The Grafana service account token |
| HMAC Signature → Secret | The signing secret you saved in VK Alerts |
| HMAC Signature → Header | Keep the default, `X-Grafana-Alerting-Signature` |
| HMAC Signature → Timestamp header | `X-Grafana-Alerting-Timestamp` |

Keep the default webhook payload. Click **Test → Send test notification** and check that the alert arrives in VK. Save the contact point and select it in your alert rule or in the matching notification policy. To receive a message when the alert resolves, leave **Disable resolved message** off. [Grafana webhook contact points](https://grafana.com/docs/grafana/latest/alerting/configure-notifications/manage-contact-points/integrations/webhook-notifier/)

If the message doesn't arrive, look up the error code. [Troubleshoot delivery](docs/delivery.md#troubleshooting)

### Attach a panel screenshot

Link the alert rule to a panel and enable screenshot capture and publishing in Grafana. On a new installation, VK Alerts automatically uses Grafana's local screenshot directory. For external storage, enter the directory URL in the plugin settings. For text-only notifications, turn off **Прикладывать фото к алёртам** (Attach photos to alerts). [Set up and test screenshots](docs/images.md)

VK Alerts is available under the [MIT license](LICENSE).
