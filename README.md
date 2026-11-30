# VK Alerts для Grafana

Получайте срабатывания и восстановления алёртов в личных сообщениях или в беседе ВКонтакте. Сообщения отправляет ваше сообщество VK. Для каждой организации Grafana можно выбрать свой диалог.

### 1. Подготовьте диалог в VK

Включите сообщения сообщества и создайте в его настройках API ключ с правом **«Сообщения сообщества»**. Для личных уведомлений сначала напишите сообществу. Для общей беседы разрешите приглашать сообщество в чаты, добавьте его в беседу и отправьте туда сообщение.

Вам понадобится `peer_id` диалога со стороны сообщества. Для личной переписки это числовой ID пользователя. Для беседы возьмите значение из списка диалогов сообщества. [Как найти peer_id](docs/installation.md#как-найти-peer_id)

### 2. Установите и настройте VK Alerts

Плагин предназначен для собственной Grafana версии 12.4 и новее. Установочный ZIP можно собрать командой `make build`. Распакуйте его в каталог плагинов Grafana, разрешите загрузку `ebor-vkalerts-app` и перезапустите Grafana. [Установка на сервере или в Docker](docs/installation.md) · [Сборка ZIP](docs/development.md)

Откройте **Administration → Plugins and data → Plugins → VK Alerts** от имени администратора организации. Нажмите **Enable**, если Grafana предлагает включить приложение. На вкладке **Настройки** укажите ID диалога, токен VK и случайный секрет подписи из менеджера паролей. Сохраните настройки и нажмите **Отправить тест в VK**. В выбранном диалоге должно появиться тестовое сообщение.

### 3. Подключите алёрты Grafana

В этой же организации откройте **Administration → Users and access → Service accounts**. Создайте сервисный аккаунт с ролью **Viewer** и выпустите для него токен. Затем откройте **Alerting → Contact points** и добавьте точку контакта с интеграцией **Webhook**. В некоторых версиях вкладка **Contact points** находится в **Notification configuration**.

| Поле точки контакта | Что указать |
| --- | --- |
| URL | Скопируйте URL со страницы VK Alerts. Сервер Grafana должен иметь к нему доступ. |
| HTTP Method | `POST` |
| Authentication Header Scheme | `Bearer` |
| Authentication Header Credentials | Токен сервисного аккаунта Grafana |
| HMAC Signature → Secret | Секрет подписи, сохранённый в VK Alerts |
| HMAC Signature → Header | Стандартный `X-Grafana-Alerting-Signature` |
| HMAC Signature → Timestamp Header | `X-Grafana-Alerting-Timestamp` |

Оставьте стандартный формат Webhook. Нажмите **Test → Send test notification** и проверьте, что в VK пришёл алёрт. Сохраните точку контакта и выберите её в правиле алёрта или в подходящей политике уведомлений. Чтобы получать сообщение о восстановлении, оставьте **Disable resolved message** выключенным. [Точки контакта Webhook в Grafana](https://grafana.com/docs/grafana/latest/alerting/configure-notifications/manage-contact-points/integrations/webhook-notifier/)

Если сообщение не пришло, найдите код ошибки в [руководстве по диагностике](docs/delivery.md#диагностика).

Проект распространяется по [лицензии MIT](LICENSE).
