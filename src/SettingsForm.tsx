import { useState, type FormEvent } from 'react';
import type { AppPluginMeta } from '@grafana/data';
import { config, isFetchError } from '@grafana/runtime';
import { Alert, Button, ClipboardButton, Field, FieldSet, Input, Stack } from '@grafana/ui';

import { post, saveSettings, type Settings } from './settings';
type Notice = { severity: 'error' | 'success'; text: string };

function validPeer(value: string) {
  if (!/^-?[1-9]\d{0,18}$/.test(value)) {
    return false;
  }
  const id = BigInt(value);
  return BigInt.asIntN(64, id) === id;
}

function errorText(err: unknown, fallback: string) {
  if (isFetchError<{ message?: string }>(err)) {
    return err.data?.message || (fallback + ' HTTP ' + err.status);
  }
  return err instanceof Error ? err.message : fallback;
}

export function SettingsForm({ meta }: { meta: AppPluginMeta<Settings> }) {
  const [saved, setSaved] = useState({
    peerId: String(meta.jsonData?.peerId ?? ''),
    hasToken: Boolean(meta.secureJsonFields?.vkToken),
    hasSecret: Boolean(meta.secureJsonFields?.hmacSecret),
    enabled: Boolean(meta.enabled),
  });
  const [peer, setPeer] = useState(saved.peerId);
  const [token, setToken] = useState('');
  const [secret, setSecret] = useState('');
  const [busy, setBusy] = useState<'save' | 'test'>();
  const [notice, setNotice] = useState<Notice>();

  const api = 'api/plugins/' + meta.id;
  const webhookUrl = new URL(api + '/resources/webhook', config.appUrl.replace(/\/?$/, '/')).href;
  const peerId = peer.trim();
  const valid = validPeer(peerId);
  const changed = peerId !== saved.peerId || token !== '' || secret !== '' || !saved.enabled;
  const complete = valid && (token.trim() !== '' || saved.hasToken) && (secret.trim() !== '' || saved.hasSecret);
  const canSave = complete && changed && !busy;
  const canTest = complete && !changed && !busy;

  async function save(event: FormEvent) {
    event.preventDefault();
    if (!canSave) {
      return;
    }
    setBusy('save');
    setNotice(undefined);
    try {
      const secureJsonData: Record<string, string> = {};
      if (token.trim()) {
        secureJsonData.vkToken = token.trim();
      }
      if (secret.trim()) {
        secureJsonData.hmacSecret = secret;
      }
      await saveSettings(api, meta.pinned ?? false, { ...meta.jsonData, peerId }, secureJsonData);
      setSaved({ peerId, hasToken: true, hasSecret: true, enabled: true });
      setToken('');
      setSecret('');
      setNotice({ severity: 'success', text: 'Настройки сохранены.' });
    } catch (err) {
      setNotice({ severity: 'error', text: errorText(err, 'Не удалось сохранить настройки.') });
    } finally {
      setBusy(undefined);
    }
  }

  async function sendTest() {
    if (!canTest) {
      return;
    }
    setBusy('test');
    setNotice(undefined);
    try {
      const response = await post(api + '/resources/test');
      setNotice({ severity: 'success', text: response.data.message });
    } catch (err) {
      setNotice({ severity: 'error', text: errorText(err, 'Не удалось отправить тестовое сообщение.') });
    } finally {
      setBusy(undefined);
    }
  }

  if (config.bootData.user.orgRole !== 'Admin') {
    return <p>VK Alerts настраивает администратор вашей организации Grafana.</p>;
  }

  return (
    <div style={{ maxWidth: '40rem' }}>
      <Stack direction="column" gap={3}>
        <form onSubmit={save} onChange={() => setNotice(undefined)}>
          <FieldSet label="Диалог ВКонтакте" disabled={Boolean(busy)}>
            <Field label="ID диалога (peer_id)" description="Для беседы укажите её peer_id со стороны сообщества."
              invalid={peer !== '' && !valid} error={peer !== '' && !valid ? 'Введите ненулевой целый ID.' : undefined}>
              <Input id="vk-peer" placeholder="2000000001" value={peer} onChange={(e) => setPeer(e.currentTarget.value)} required />
            </Field>
            <Field label="Токен сообщества VK" description="Ключ доступа сообщества с правом «Сообщения».">
              <Input id="vk-token" type="password" autoComplete="new-password" value={token}
                placeholder={saved.hasToken ? 'Сохранён. Введите новый для замены.' : 'Вставьте токен сообщества'}
                onChange={(e) => setToken(e.currentTarget.value)} required={!saved.hasToken} />
            </Field>
            <Field label="Секрет подписи Webhook" description="Создайте случайный ключ в менеджере паролей. Тот же ключ понадобится в HMAC Secret точки контакта.">
              <Input id="vk-secret" type="password" autoComplete="new-password" value={secret}
                placeholder={saved.hasSecret ? 'Сохранён. Введите новый для замены.' : 'Вставьте общий секрет'}
                onChange={(e) => setSecret(e.currentTarget.value)} required={!saved.hasSecret} />
            </Field>
            <Stack gap={1} wrap="wrap">
              <Button type="submit" disabled={!canSave}>
                {busy === 'save' ? 'Сохранение…' : saved.enabled ? 'Сохранить' : 'Включить и сохранить'}
              </Button>
              <Button type="button" variant="secondary" disabled={!canTest} onClick={sendTest}>
                {busy === 'test' ? 'Отправка…' : 'Отправить тест в VK'}
              </Button>
            </Stack>
          </FieldSet>
        </form>
        {notice && <Alert severity={notice.severity} title={notice.text} />}
        <FieldSet label="Точка контакта Grafana">
          <Field label="URL для Webhook" description="Выберите POST. Если Grafana работает за прокси, используйте адрес, доступный с её сервера.">
            <Input id="vk-webhook" value={webhookUrl} readOnly onFocus={(event) => event.currentTarget.select()} />
          </Field>
          <ClipboardButton type="button" variant="secondary" getText={() => webhookUrl}>Скопировать URL</ClipboardButton>
          <p>В поле Authentication Header Credentials вставьте токен сервисного аккаунта Grafana с ролью Viewer. Схема авторизации — Bearer.</p>
          <p>В HMAC Signature укажите общий секрет. Оставьте стандартное имя заголовка подписи и задайте Timestamp Header <code>X-Grafana-Alerting-Timestamp</code>.</p>
        </FieldSet>
      </Stack>
    </div>
  );
}
