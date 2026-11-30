import { config } from '@grafana/runtime';
import { ClipboardButton, Field, FieldSet, Input, Stack, TextLink } from '@grafana/ui';

export function WebhookGuide({ webhookUrl }: { webhookUrl: string }) {
  const contactPointsUrl = config.appSubUrl + '/alerting/notifications';

  return (
    <FieldSet label="Grafana contact point">
      <Stack direction="column" gap={2}>
        <Field label="Webhook URL" htmlFor="vk-webhook"
          description={<>
            Create a <TextLink external href={contactPointsUrl + '/receivers/new?alertmanager=grafana'}>new contact point</TextLink>,
            give it a name and select <strong>Webhook</strong> as the integration. Paste the address below into <strong>URL</strong>.
            The Grafana server must be able to reach it.
          </>}>
          <Input id="vk-webhook" value={webhookUrl} readOnly onFocus={(event) => event.currentTarget.select()} />
        </Field>
        <div>
          <ClipboardButton type="button" variant="secondary" getText={() => webhookUrl}>Copy URL</ClipboardButton>
        </div>

        <table style={{ width: '100%', textAlign: 'left', borderCollapse: 'separate', borderSpacing: '0 0.5rem', overflowWrap: 'anywhere' }}>
          <caption style={{ captionSide: 'top', textAlign: 'left' }}>Expand the optional webhook settings.</caption>
          <colgroup><col style={{ width: '40%' }} /><col /></colgroup>
          <thead><tr><th scope="col">Grafana field</th><th scope="col">Value</th></tr></thead>
          <tbody>
            <tr><td>HTTP Method</td><td><code>POST</code></td></tr>
            <tr><td>Authorization Header - Scheme</td><td><code>Bearer</code></td></tr>
            <tr>
              <td>Authorization Header - Credentials</td>
              <td>
                In <TextLink external href={config.appSubUrl + '/org/serviceaccounts'}>Service accounts</TextLink>, create an
                account with the <strong>Viewer</strong> role. Select <strong>Add service account token</strong> and paste only the token into this field.
              </td>
            </tr>
            <tr><td>HMAC Signature → Secret</td><td>Use the same value as <strong>Webhook signing secret</strong> above.</td></tr>
            <tr><td>HMAC Signature → Header</td><td>Keep the default value, <code>X-Grafana-Alerting-Signature</code>.</td></tr>
            <tr><td>HMAC Signature → Timestamp header</td><td><code>X-Grafana-Alerting-Timestamp</code></td></tr>
          </tbody>
        </table>

        <p>Leave <strong>Custom Payload</strong> empty and click <strong>Save contact point</strong>. In your
          {' '}<TextLink external href={config.appSubUrl + '/alerting/list'}>alert rule</TextLink>, select this contact point under <strong>Configure notifications</strong>.</p>
        <p>To test a photo attachment, open the <TextLink external href={contactPointsUrl + '?alertmanager=grafana'}>contact point</TextLink>.
          Under <strong>Test → Custom → Annotations</strong>, add <code>image_url</code> with the full URL of a screenshot in your configured image directory.
          Click <strong>Send test notification</strong>.</p>
      </Stack>
    </FieldSet>
  );
}
