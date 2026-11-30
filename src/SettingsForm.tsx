import { useState, type FormEvent } from 'react';
import type { AppPluginMeta } from '@grafana/data';
import { config, isFetchError } from '@grafana/runtime';
import { Alert, Button, Field, FieldSet, Input, Stack, Switch, TextLink } from '@grafana/ui';

import { post, saveSettings, type Settings } from './settings';
import { WebhookGuide } from './WebhookGuide';

type Notice = { severity: 'error' | 'success'; text: string };

function validPeer(value: string) {
  if (!/^-?[1-9]\d{0,18}$/.test(value)) {
    return false;
  }
  const id = BigInt(value);
  return BigInt.asIntN(64, id) === id;
}

function validImageBase(value: string) {
  if (!value) {
    return true;
  }
  try {
    const url = new URL(value);
    const local = url.hostname === 'localhost' || url.hostname === '[::1]' || /^127(?:\.\d{1,3}){3}$/.test(url.hostname);
    return (url.protocol === 'https:' || (url.protocol === 'http:' && local)) &&
      Boolean(url.hostname) && !url.username && !url.password && !/[?#\\]/.test(value) &&
      !/[\\%]/.test(decodeURIComponent(url.pathname));
  } catch {
    return false;
  }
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
    imageBaseUrl: meta.jsonData?.imageBaseUrl ?? null,
    hasToken: Boolean(meta.secureJsonFields?.vkToken),
    hasSecret: Boolean(meta.secureJsonFields?.hmacSecret),
    enabled: Boolean(meta.enabled),
  });
  const [peer, setPeer] = useState(saved.peerId);
  const [attachImages, setAttachImages] = useState(saved.imageBaseUrl !== '');
  const [imageBase, setImageBase] = useState(saved.imageBaseUrl ?? '');
  const [token, setToken] = useState('');
  const [secret, setSecret] = useState('');
  const [busy, setBusy] = useState<'save' | 'test'>();
  const [notice, setNotice] = useState<Notice>();

  const api = 'api/plugins/' + meta.id;
  const grafanaRoot = config.appUrl.replace(/\/?$/, '/');
  const webhookUrl = new URL(api + '/resources/webhook', grafanaRoot).href;
  const grafanaImageBase = new URL('public/img/attachments/', grafanaRoot).href;
  const canUseGrafanaImages = validImageBase(grafanaImageBase);
  const peerId = peer.trim();
  const valid = validPeer(peerId);
  const imageBaseUrl = attachImages ? (imageBase.trim() || null) : '';
  const validBase = validImageBase(imageBaseUrl ?? '');
  const changed = peerId !== saved.peerId || imageBaseUrl !== saved.imageBaseUrl || token !== '' || secret !== '' || !saved.enabled;
  const complete = valid && validBase && (token.trim() !== '' || saved.hasToken) && (secret.trim() !== '' || saved.hasSecret);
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
      const directory = imageBaseUrl ? new URL(imageBaseUrl).href : imageBaseUrl;
      await saveSettings(api, meta.pinned ?? false, { ...meta.jsonData, peerId, imageBaseUrl: directory }, secureJsonData);
      setImageBase(directory ?? '');
      setSaved({ peerId, imageBaseUrl: directory, hasToken: true, hasSecret: true, enabled: true });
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
            <Field label="ID диалога (peer_id)" htmlFor="vk-peer"
              description={<>
                Для личного диалога укажите числовой ID пользователя. Для беседы пригласите сообщество в чат и возьмите
                {' '}<code>conversation.peer.id</code> из ответа <TextLink external href="https://dev.vk.com/ru/method/messages.getConversations">messages.getConversations</TextLink> с ключом сообщества.
              </>}
              invalid={peer !== '' && !valid} error={peer !== '' && !valid ? 'Введите ненулевой целый ID.' : undefined}>
              <Input id="vk-peer" placeholder="2000000001" value={peer} onChange={(e) => setPeer(e.currentTarget.value)} required />
            </Field>
            <Field label="Токен сообщества VK" htmlFor="vk-token"
              description="В сообществе VK откройте Управление → Работа с API → Ключи доступа. Создайте ключ с правом «Сообщения». Для вложений добавьте «Фотографии». Вставьте ключ сюда.">
              <Input id="vk-token" type="password" autoComplete="new-password" value={token}
                placeholder={saved.hasToken ? 'Сохранён. Введите новый для замены.' : 'Вставьте токен сообщества'}
                onChange={(e) => setToken(e.currentTarget.value)} required={!saved.hasToken} />
            </Field>
            <Field label="Секрет подписи Webhook" htmlFor="vk-secret"
              description="Сгенерируйте случайный секрет в менеджере паролей. Вставьте его сюда и в HMAC Signature → Secret вашей точки контакта.">
              <Input id="vk-secret" type="password" autoComplete="new-password" value={secret}
                placeholder={saved.hasSecret ? 'Сохранён. Введите новый для замены.' : 'Вставьте общий секрет'}
                onChange={(e) => setSecret(e.currentTarget.value)} required={!saved.hasSecret} />
            </Field>
            <Field label="Прикладывать фото к алёртам" htmlFor="vk-attach-images"
              description={<>
                Для автоматического снимка включите <TextLink external href="https://grafana.com/docs/grafana/latest/alerting/configure-notifications/template-notifications/images-in-notifications/">скриншоты в Grafana</TextLink> и
                привяжите правило к панели через <strong>Link dashboard and panel</strong>.
              </>}>
              <Switch id="vk-attach-images" value={attachImages} onChange={(e) => setAttachImages(e.currentTarget.checked)} />
            </Field>
            {attachImages && (
              <Field label="Адрес хранилища изображений" htmlFor="vk-image-base"
                description={<>
                  {canUseGrafanaImages
                    ? 'Оставьте поле пустым, чтобы использовать каталог скриншотов этой Grafana.'
                    : 'Для вложений укажите каталог с HTTPS или настройте HTTPS для корневого адреса Grafana.'}
                  {' '}Для внешнего хранилища скопируйте каталог из <code>alerts[].imageURL</code> в Webhook, убрав имя файла и параметры ссылки.
                </>}
                invalid={!validBase} error={!validBase ? 'Укажите HTTPS-адрес каталога без логина, параметров и фрагмента. Для localhost доступен HTTP.' : undefined}>
                <Input id="vk-image-base" type="url" placeholder={canUseGrafanaImages ? grafanaImageBase : 'https://images.example.org/grafana/'}
                  value={imageBase} onChange={(e) => setImageBase(e.currentTarget.value)} />
              </Field>
            )}
            <Stack gap={1} wrap="wrap">
              <Button type="submit" disabled={!canSave}>
                {busy === 'save' ? 'Сохранение…' : saved.enabled ? 'Сохранить' : 'Включить и сохранить'}
              </Button>
              <Button type="button" variant="secondary" disabled={!canTest} onClick={sendTest}>
                {busy === 'test' ? 'Отправка…' : 'Отправить тестовый текст в VK'}
              </Button>
            </Stack>
          </FieldSet>
        </form>
        {notice && <Alert severity={notice.severity} title={notice.text} />}
        <WebhookGuide webhookUrl={webhookUrl} />
      </Stack>
    </div>
  );
}
