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
      setNotice({ severity: 'success', text: 'Settings saved.' });
    } catch (err) {
      setNotice({ severity: 'error', text: errorText(err, 'Could not save the settings.') });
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
      setNotice({ severity: 'error', text: errorText(err, 'Could not send the test message.') });
    } finally {
      setBusy(undefined);
    }
  }

  if (config.bootData.user.orgRole !== 'Admin') {
    return <p>Only a Grafana organization administrator can configure VK Alerts.</p>;
  }

  return (
    <div style={{ maxWidth: '40rem' }}>
      <Stack direction="column" gap={3}>
        <form onSubmit={save} onChange={() => setNotice(undefined)}>
          <FieldSet label="VK conversation" disabled={Boolean(busy)}>
            <Field label="Conversation ID (peer_id)" htmlFor="vk-peer"
              description={<>
                For a direct message, enter the numeric VK user ID. For a group chat, invite your community and call
                {' '}<TextLink external href="https://dev.vk.com/ru/method/messages.getConversations">messages.getConversations</TextLink> with
                the community token. Copy <code>conversation.peer.id</code> for that chat.
              </>}
              invalid={peer !== '' && !valid} error={peer !== '' && !valid ? 'Enter a nonzero integer for the conversation ID.' : undefined}>
              <Input id="vk-peer" placeholder="2000000001" value={peer} onChange={(e) => setPeer(e.currentTarget.value)} required />
            </Field>
            <Field label="VK community access token" htmlFor="vk-token"
              description="In your VK community, open Manage → API usage → Access tokens. Create a token with the Messages permission. Add the Photos permission for attachments, then paste the token here.">
              <Input id="vk-token" type="password" autoComplete="new-password" value={token}
                placeholder={saved.hasToken ? 'Saved. Enter a new token to replace it.' : 'Paste the community access token'}
                onChange={(e) => setToken(e.currentTarget.value)} required={!saved.hasToken} />
            </Field>
            <Field label="Webhook signing secret" htmlFor="vk-secret"
              description="Generate a random secret in your password manager. Paste it here and in the HMAC Signature → Secret field of your contact point.">
              <Input id="vk-secret" type="password" autoComplete="new-password" value={secret}
                placeholder={saved.hasSecret ? 'Saved. Enter a new secret to replace it.' : 'Paste the shared signing secret'}
                onChange={(e) => setSecret(e.currentTarget.value)} required={!saved.hasSecret} />
            </Field>
            <Field label="Attach photos to alerts" htmlFor="vk-attach-images"
              description={<>
                For automatic screenshots, enable <TextLink external href="https://grafana.com/docs/grafana/latest/alerting/configure-notifications/template-notifications/images-in-notifications/">screenshots in Grafana</TextLink> and
                select <strong>Link dashboard and panel</strong> in your alert rule.
              </>}>
              <Switch id="vk-attach-images" value={attachImages} onChange={(e) => setAttachImages(e.currentTarget.checked)} />
            </Field>
            {attachImages && (
              <Field label="Image storage URL" htmlFor="vk-image-base"
                description={<>
                  {canUseGrafanaImages
                    ? 'Leave this field empty to use this Grafana instance’s screenshot directory.'
                    : 'To attach photos, enter an HTTPS directory URL or configure HTTPS for Grafana’s root URL.'}
                  {' '}For external storage, copy the URL from <code>alerts[].imageURL</code> in the webhook payload and remove the filename and query string.
                </>}
                invalid={!validBase} error={!validBase ? 'Enter an HTTPS directory URL without credentials, a query string or a fragment. HTTP is allowed for localhost and loopback addresses.' : undefined}>
                <Input id="vk-image-base" type="url" placeholder={canUseGrafanaImages ? grafanaImageBase : 'https://images.example.org/grafana/'}
                  value={imageBase} onChange={(e) => setImageBase(e.currentTarget.value)} />
              </Field>
            )}
            <Stack gap={1} wrap="wrap">
              <Button type="submit" disabled={!canSave}>
                {busy === 'save' ? 'Saving…' : saved.enabled ? 'Save' : 'Enable and save'}
              </Button>
              <Button type="button" variant="secondary" disabled={!canTest} onClick={sendTest}>
                {busy === 'test' ? 'Sending…' : 'Send a test text message to VK'}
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
