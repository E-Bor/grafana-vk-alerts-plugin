import { AppPlugin } from '@grafana/data';

import { Overview } from './Overview';
import { SettingsForm } from './SettingsForm';
import type { Settings } from './settings';

export const plugin = new AppPlugin<Settings>()
  .addConfigPage({
    id: 'configuration',
    title: 'Настройки',
    icon: 'cog',
    body: ({ plugin }) => <SettingsForm meta={plugin.meta} />,
  })
  .setRootPage(Overview);
