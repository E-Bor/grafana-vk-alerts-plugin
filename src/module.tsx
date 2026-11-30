import { AppPlugin } from '@grafana/data';
import { PluginPage } from '@grafana/runtime';

import { SettingsForm } from './SettingsForm';
import type { Settings } from './settings';

export const plugin = new AppPlugin<Settings>()
  .addConfigPage({
    id: 'configuration',
    title: 'Настройки',
    icon: 'cog',
    body: ({ plugin }) => <SettingsForm meta={plugin.meta} />,
  })
  .setRootPage(({ meta }) => (
    <PluginPage>
      <SettingsForm meta={meta} />
    </PluginPage>
  ));
