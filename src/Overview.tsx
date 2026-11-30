import { useEffect, useState } from 'react';
import { renderMarkdown, type AppRootProps } from '@grafana/data';
import { getBackendSrv, PluginPage } from '@grafana/runtime';
import { Stack, TextLink } from '@grafana/ui';

import type { Settings } from './settings';

export function Overview({ meta }: AppRootProps<Settings>) {
  const [html, setHtml] = useState('');

  useEffect(() => {
    const request = getBackendSrv().fetch<string>({
      url: 'api/plugins/' + meta.id + '/markdown/README',
      responseType: 'text',
      showErrorAlert: false,
    }).subscribe({
      next: ({ data }) => setHtml(renderMarkdown(data)),
      error: () => setHtml(''),
    });
    return () => request.unsubscribe();
  }, [meta.id]);

  return (
    <PluginPage>
      <div style={{ maxWidth: '40rem' }}>
        <Stack direction="column" alignItems="flex-start" gap={2}>
          {html ? <div dangerouslySetInnerHTML={{ __html: html }} /> : <p>{meta.info.description}</p>}
          <TextLink href={'/plugins/' + meta.id + '?page=configuration'}>Открыть настройки VK Alerts</TextLink>
        </Stack>
      </div>
    </PluginPage>
  );
}
