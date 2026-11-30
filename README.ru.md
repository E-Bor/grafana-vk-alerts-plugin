# VK Alerts для Grafana

[English](README.md) · **Russian**

Получайте срабатывания и восстановления алёртов в личных сообщениях или в беседе ВКонтакте. Сообщения отправляет ваше сообщество VK. Для каждой организации Grafana можно выбрать свой диалог. [Обзор возможностей](src/README.ru.md)

### 1. Подготовьте диалог в VK

Включите сообщения сообщества и создайте в его настройках API ключ с правом **«Сообщения сообщества»**. Для скриншотов добавьте право **«Фотографии»**. Для личных уведомлений сначала напишите сообществу. Для общей беседы разрешите приглашать сообщество в чаты, добавьте его в беседу и отправьте туда сообщение.

Вам понадобится `peer_id` диалога со стороны сообщества. Для личной переписки это числовой ID пользователя. Для беседы возьмите значение из списка диалогов сообщества. [Как найти peer_id](docs/installation.ru.md#как-найти-peer_id)

### 2. Установите VK Alerts напрямую из ZIP

Для установки нужен доступ к серверу Grafana 12.4 или новее. Используйте готовый `ebor-vkalerts-app-0.3.1.zip` или выполните `make build` в корне репозитория. Команда создаст `artifacts/ebor-vkalerts-app-0.3.1.zip` с бинарниками для Linux на amd64 и arm64. [Требования к сборке](docs/development.ru.md)

Выберите способ установки ниже. В обоих примерах Grafana разрешает загрузку неподписанной сборки по ID `ebor-vkalerts-app`. Если у вас уже разрешены другие плагины, добавьте этот ID к списку через запятую.

#### Docker Compose

Скопируйте ZIP на хост в папку с `compose.yaml` и распакуйте его из этой папки.

```sh
mkdir -p plugins
unzip ebor-vkalerts-app-0.3.1.zip -d plugins
```

Добавьте переменную окружения и монтирование к существующему сервису Grafana в `compose.yaml`. Сохраните остальные настройки и том с данными.

```yaml
services:
  grafana:
    environment:
      GF_PLUGINS_ALLOW_LOADING_UNSIGNED_PLUGINS: ebor-vkalerts-app
    volumes:
      - ./plugins/ebor-vkalerts-app:/var/lib/grafana/plugins/ebor-vkalerts-app:ro
```

Примените изменения. Если ваш сервис называется иначе, подставьте его имя вместо `grafana`.

```sh
docker compose up -d grafana
```

#### Linux с systemd

Скопируйте ZIP на сервер и выполните команду из папки с архивом. Если вы меняли `paths.plugins` в Grafana, укажите свой каталог назначения.

```sh
sudo unzip ebor-vkalerts-app-0.3.1.zip -d /var/lib/grafana/plugins
```

В файле `/etc/grafana/grafana.ini` задайте параметр в секции `[plugins]`.

```ini
[plugins]
allow_loading_unsigned_plugins = ebor-vkalerts-app
```

Перезапустите службу Grafana.

```sh
sudo systemctl restart grafana-server
```

#### Включите плагин и проверьте отправку

При стандартном пути Grafana должна видеть файл `/var/lib/grafana/plugins/ebor-vkalerts-app/plugin.json`. [Подробности установки и обновления](docs/installation.ru.md)

Откройте **Administration → Plugins and data → Plugins → VK Alerts** от имени администратора организации. Нажмите **Enable**, если Grafana предлагает включить приложение. На вкладке **Настройки** укажите ID диалога, токен VK и случайный секрет подписи из менеджера паролей. Сохраните настройки и нажмите **Отправить тестовый текст в VK**. В выбранном диалоге должно появиться тестовое сообщение.

### 3. Подключите алёрты Grafana

На вкладке **Настройки** плагина есть ссылки на разделы вашей Grafana и значения полей Webhook. В этой же организации откройте **Administration → Users and access → Service accounts**. Создайте сервисный аккаунт с ролью **Viewer** и выпустите для него токен. Затем откройте **Alerting → Contact points** и добавьте точку контакта с интеграцией **Webhook**. В некоторых версиях вкладка **Contact points** находится в **Notification configuration**.

| Поле точки контакта | Что указать |
| --- | --- |
| URL | Скопируйте URL со страницы VK Alerts. Сервер Grafana должен иметь к нему доступ. |
| HTTP Method | `POST` |
| Authorization Header - Scheme | `Bearer` |
| Authorization Header - Credentials | Токен сервисного аккаунта Grafana |
| HMAC Signature → Secret | Секрет подписи, сохранённый в VK Alerts |
| HMAC Signature → Header | Стандартный `X-Grafana-Alerting-Signature` |
| HMAC Signature → Timestamp header | `X-Grafana-Alerting-Timestamp` |

Оставьте стандартный формат Webhook. Нажмите **Test → Send test notification** и проверьте, что в VK пришёл алёрт. Сохраните точку контакта и выберите её в правиле алёрта или в подходящей политике уведомлений. Чтобы получать сообщение о восстановлении, оставьте **Disable resolved message** выключенным. [Точки контакта Webhook в Grafana](https://grafana.com/docs/grafana/latest/alerting/configure-notifications/manage-contact-points/integrations/webhook-notifier/)

Если сообщение не пришло, проверьте код ошибки. [Диагностика доставки](docs/delivery.ru.md#диагностика)

### Как приложить картинку

Привяжите правило к панели и включите создание и публикацию скриншотов в Grafana. На новой установке VK Alerts автоматически использует локальный каталог снимков. Для внешнего хранилища укажите URL каталога в настройках приложения. Для сообщений только с текстом выключите **Прикладывать фото к алёртам**. [Настройка и проверка скриншотов](docs/images.ru.md)

Проект распространяется по [лицензии MIT](LICENSE).
