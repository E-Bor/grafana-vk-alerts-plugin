# Building and testing

**English** · [Russian](development.ru.md)

To build the plugin, install Git, Go 1.27.3 or later, Node.js 22.18 or later with npm, Make, a POSIX shell, `zip` and `unzip`. The first run needs access to the public Go and npm registries and to GitHub for a Grafana UI dependency. On Windows, you can use WSL.

```sh
make test
make build
```

`make test` type-checks TypeScript and runs the Go tests. `make build` installs the locked npm dependencies and builds the frontend module and backend executables. By default, one ZIP contains both **Linux amd64 and arm64** binaries. For version 0.3.2, the output is `artifacts/ebor-vkalerts-app-0.3.2.zip`. The archive has a single top-level directory named after the plugin ID. The packaging script stages the files in a temporary directory, sets executable permissions and tests the ZIP's integrity before replacing the previous archive. [Grafana plugin package format](https://grafana.com/developers/plugin-tools/publish-a-plugin/package-a-plugin)

To build for a different set of platforms, pass a space-separated list. It applies to this build and replaces the ZIP for the same version.

```sh
make build PLATFORMS="linux/amd64 darwin/arm64 windows/amd64"
```

Supported targets are Linux, macOS and Windows, each on `amd64` and `arm64`. The archive version comes from `src/plugin.json`. For a release, update the version and date there and synchronize the npm package version and lockfile.

## Source files

| Path | Purpose |
| --- | --- |
| `src/module.tsx`, `src/SettingsForm.tsx`, `src/WebhookGuide.tsx`, `src/settings.ts` | Register the app plugin, render the settings and webhook instructions, and save the configuration. |
| `src/README.md`, `src/README.ru.md`, `src/Overview.tsx` | The installable ZIP includes both versions of the plugin overview. The Grafana catalog and app home page read `README.md` from the plugin directory. The overview opens in English. Expand **Russian** to read the translation. |
| `src/plugin.json` | Defines the plugin ID, minimum Grafana version and backend executable name. |
| `pkg/main.go` | Starts the backend using the official Grafana Plugin SDK. |
| `pkg/plugin/` | Handles organization settings, incoming webhooks and VK delivery. Includes the Go tests. |
| `scripts/package.sh` | Assembles the installable ZIP archive. |

The UI uses Grafana components and the host's shared instances of React, the JSX runtime and RxJS through SystemJS. Grafana library types are pinned to the minimum supported version. Test dependency updates against both that version and the current Grafana release. [Grafana plugin dependencies](https://grafana.com/developers/plugin-tools/key-concepts/npm-dependencies)

Run `go test -race ./...` to check concurrent calls. After changing transport or access control, install the built archive in a test Grafana instance and run both checks from the README. The direct VK test checks the community's access to the conversation. The contact point test also exercises Grafana authentication, signature verification and webhook handling.

Version 0.1.0 was tested end to end with Grafana 12.4.0 and 13.3.2. The second instance used the `/grafana` subpath. Browser checks covered both app pages, switching conversations and rotating the secret. A local HTTPS server simulated VK responses and recorded the recipient for both firing and resolved notifications.

For version 0.2.0, a separate Grafana 13.3.2 instance loaded the plugin from the ZIP. A webhook with a Viewer service account token and HMAC signature exercised text delivery, a photo from an annotation and an unavailable image file. A panel-linked alert rule then fired. Grafana received a PNG from the test renderer and published it using `provider = local`. The VK test server verified the file bytes and the photo attachment in the same message as the text.

Version 0.3.0 was tested with Grafana 12.4.0 and 13.3.2 under the `/grafana/` subpath. Both instances loaded provisioning YAML that omitted `imageBaseUrl`. The first signed webhook delivered a PNG to the VK test server. Checks covered delivery after a restart, the hint showing the actual image directory URL and saving the photo attachment switch in the browser. On Grafana 13.3.2, the built-in Webhook contact point test also delivered the same file.
