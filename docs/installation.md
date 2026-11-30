# Installation

**English** · [Russian](installation.ru.md)

You'll need self-hosted Grafana 12.4 or later and the ZIP produced by `make build`. By default it contains Linux executables for x86-64 and ARM64. The archive name and plugin directory both start with `ebor-vkalerts-app`. [Build for a different platform](development.md)

Grafana can enable and configure VK Alerts at startup. Supply the conversation ID and secrets in a plugin provisioning file. VK Alerts detects the local screenshot directory automatically. [Example provisioning file](images.md#startup-configuration)

## Linux server

1. Unpack the archive into the directory specified by Grafana's `paths.plugins` setting. The default for a Linux package installation is `/var/lib/grafana/plugins`.

   ```sh
   sudo unzip artifacts/ebor-vkalerts-app-0.3.1.zip -d /var/lib/grafana/plugins
   ```

2. Local builds produce an unsigned plugin. In the `[plugins]` section of `/etc/grafana/grafana.ini`, add the plugin ID to the list of allowed unsigned plugins. Keep any existing IDs in the comma-separated list.

   ```ini
   [plugins]
   allow_loading_unsigned_plugins = ebor-vkalerts-app
   ```

3. Run `sudo systemctl restart grafana-server`. Open the Grafana plugin catalog and enable **VK Alerts** for the organization that will send alerts. [Loading unsigned plugins](https://grafana.com/docs/grafana/latest/administration/plugin-management/plugin-sign/)

To upgrade, stop Grafana and replace the entire existing plugin directory with the one from the new archive. Check that the Grafana service user can read the files and execute `gpx_vkalerts_*`, then start Grafana again. Grafana stores organization settings and encrypted secrets in its database. Grafana provides a signing process for distribution through its public catalog. [Signing a plugin](https://grafana.com/developers/plugin-tools/publish-a-plugin/sign-a-plugin)

## Docker

Unpack the ZIP on the host, for example into `./plugins`. Add the bind mount and environment variable to your existing Grafana service in Compose. Keep its other settings and its data volume.

```yaml
services:
  grafana:
    environment:
      GF_PLUGINS_ALLOW_LOADING_UNSIGNED_PLUGINS: ebor-vkalerts-app
    volumes:
      - ./plugins/ebor-vkalerts-app:/var/lib/grafana/plugins/ebor-vkalerts-app:ro
```

Apply the changes with `docker compose up -d grafana`. If you run multiple replicas, install the same plugin version on each one. The contact point URL must reach Grafana from inside its container and include any subpath used by your reverse proxy. The server needs outbound HTTPS access to `api.vk.com`. For photos, it also needs access to the image directory and the upload server returned by VK. [Screenshot setup](images.md)

If the catalog's **Overview** tab shows a placeholder for a locally installed plugin in Grafana 12.4.0, open **More apps → VK Alerts**. The app home page loads the same overview from your server. Click **Open VK Alerts settings** to configure the connection.

## How to find the peer ID

Once the community has access to the conversation, send a message there. Call `messages.getConversations` with **that community's token**. Find the chat by `chat_settings.title` and copy `conversation.peer.id`. A participant may see a different chat number in their own account.

Run this example in Bash with `curl` and `jq` to list recent conversations. The prompt hides the token as you type.

```bash
read -rs -p 'VK community token: ' vk_token
printf '\n'
printf '%s' "$vk_token" | curl -sS https://api.vk.com/method/messages.getConversations \
  --data-urlencode 'access_token@-' --data 'v=5.199&count=20' |
  jq -r 'if .error then .error.error_code else .response.items[] | [.conversation.peer.id, (.conversation.chat_settings.title // .conversation.peer.type)] | @tsv end'
unset vk_token
```

After choosing a conversation, open **Настройки** (Settings) in VK Alerts. The contact point fields appear next to the webhook URL. [VK Messages API methods](https://github.com/VKCOM/vk-api-schema/blob/master/messages/methods.json)
