import type { AppPluginMeta } from '@grafana/data';
import { getBackendSrv, isFetchError } from '@grafana/runtime';
import { lastValueFrom } from 'rxjs';

export type Settings = { peerId?: string | number; imageBaseUrl?: string | null; secretRevision?: string };
const quiet = { showErrorAlert: false, showSuccessAlert: false };

export function post(url: string, data?: unknown) {
  return lastValueFrom(getBackendSrv().fetch<{ message: string }>({ url, data, method: 'POST', ...quiet }));
}

function get<T>(url: string) {
  return lastValueFrom(getBackendSrv().fetch<T>({ url, method: 'GET', ...quiet }));
}

async function applied(api: string, revision: string) {
  try {
    const { data } = await get<{ details?: { revision?: string } }>(api + '/health');
    return data.details?.revision === revision;
  } catch (err) {
    if (isFetchError<{ details?: { reason?: string } }>(err) && err.data?.details?.reason === 'staleSecrets') {
      return false;
    }
    throw err;
  }
}

export async function saveSettings(api: string, pinned: boolean, jsonData: Settings, secrets: Record<string, string>) {
  const settingsUrl = api + '/settings';
  const secretRevision = crypto.getRandomValues(new Uint32Array(4)).join('-');
  const updated = { ...jsonData, secretRevision };
  await post(settingsUrl, { enabled: true, pinned, jsonData: updated, secureJsonData: { ...secrets, secretRevision } });
  if (await applied(api, secretRevision)) {
    return;
  }

  // Grafana caches decrypted fields by update time. Advance that timestamp if
  // the database rounded two saves to the same second and this edit is still current.
  await new Promise<void>((resolve) => setTimeout(resolve, 1100));
  const { data: current } = await get<AppPluginMeta<Settings>>(settingsUrl);
  if (!current.enabled || current.jsonData?.secretRevision !== secretRevision) {
    throw new Error('Настройки изменились во время сохранения. Обновите страницу.');
  }
  await post(settingsUrl, {
    enabled: true, pinned: current.pinned, jsonData: current.jsonData, secureJsonData: { secretRevision },
  });
  if (!(await applied(api, secretRevision))) {
    throw new Error('Grafana ещё применяет настройки. Проверьте их и повторите сохранение.');
  }
}
