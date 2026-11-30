import { config } from '@grafana/runtime';
import { ClipboardButton, Field, FieldSet, Input, Stack, TextLink } from '@grafana/ui';

export function WebhookGuide({ webhookUrl }: { webhookUrl: string }) {
  const contactPointsUrl = config.appSubUrl + '/alerting/notifications';

  return (
    <FieldSet label="Точка контакта Grafana">
      <Stack direction="column" gap={2}>
        <Field label="URL для Webhook" htmlFor="vk-webhook"
          description={<>
            Откройте <TextLink external href={contactPointsUrl + '/receivers/new?alertmanager=grafana'}>новую точку контакта</TextLink>,
            задайте имя и выберите <strong>Integration → Webhook</strong>. В поле <strong>URL</strong> вставьте адрес ниже. Он должен открываться с сервера Grafana.
          </>}>
          <Input id="vk-webhook" value={webhookUrl} readOnly onFocus={(event) => event.currentTarget.select()} />
        </Field>
        <div>
          <ClipboardButton type="button" variant="secondary" getText={() => webhookUrl}>Скопировать URL</ClipboardButton>
        </div>

        <table style={{ width: '100%', textAlign: 'left', borderCollapse: 'separate', borderSpacing: '0 0.5rem', overflowWrap: 'anywhere' }}>
          <caption style={{ captionSide: 'top', textAlign: 'left' }}>Раскройте дополнительные настройки Webhook.</caption>
          <colgroup><col style={{ width: '40%' }} /><col /></colgroup>
          <thead><tr><th scope="col">Поле Grafana</th><th scope="col">Что указать</th></tr></thead>
          <tbody>
            <tr><td>HTTP Method</td><td><code>POST</code></td></tr>
            <tr><td>Authorization Header - Scheme</td><td><code>Bearer</code></td></tr>
            <tr>
              <td>Authorization Header - Credentials</td>
              <td>
                В <TextLink external href={config.appSubUrl + '/org/serviceaccounts'}>Service accounts</TextLink> создайте
                аккаунт с ролью <strong>Viewer</strong>. Нажмите <strong>Add service account token</strong> и вставьте в это поле только токен.
              </td>
            </tr>
            <tr><td>HMAC Signature → Secret</td><td>Тот же ключ, что в поле «Секрет подписи Webhook» плагина.</td></tr>
            <tr><td>HMAC Signature → Header</td><td>Оставьте стандартное значение <code>X-Grafana-Alerting-Signature</code>.</td></tr>
            <tr><td>HMAC Signature → Timestamp header</td><td><code>X-Grafana-Alerting-Timestamp</code></td></tr>
          </tbody>
        </table>

        <p>Оставьте <strong>Custom Payload</strong> пустым и нажмите <strong>Save contact point</strong>. В
          {' '}<TextLink external href={config.appSubUrl + '/alerting/list'}>правиле алёрта</TextLink> выберите эту точку в разделе <strong>Configure notifications</strong>.</p>
        <p>Чтобы проверить фото, откройте <TextLink external href={contactPointsUrl + '?alertmanager=grafana'}>точку контакта</TextLink>.
          В <strong>Test → Custom → Annotations</strong> добавьте <code>image_url</code> с полным URL снимка из выбранного хранилища и нажмите <strong>Send test notification</strong>.</p>
      </Stack>
    </FieldSet>
  );
}
