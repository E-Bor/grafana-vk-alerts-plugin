# Установка

[English](installation.md) · **Russian**

Нужны самостоятельно размещённая Grafana 12.4 или новее и архив из `make build`. По умолчанию он содержит исполняемые файлы для Linux на x86-64 и ARM64. Архив и каталог приложения имеют префикс `ebor-vkalerts-app`. [Сборка для другой платформы](development.ru.md)

Чтобы Grafana включала и настраивала VK Alerts при запуске, передайте ей файл provisioning с ID диалога и секретами. Локальный каталог снимков плагин определит сам. [Пример YAML](images.ru.md#настройки-при-запуске)

## Сервер Linux

1. Распакуйте архив в каталог из настройки Grafana `paths.plugins`. В стандартной пакетной установке путь к нему — `/var/lib/grafana/plugins`.

   ```sh
   sudo unzip artifacts/ebor-vkalerts-app-0.3.1.zip -d /var/lib/grafana/plugins
   ```

2. Локальная сборка выпускает неподписанный архив. В секции `[plugins]` файла `/etc/grafana/grafana.ini` добавьте ID плагина к списку разрешённых. Если там уже есть другие ID, сохраните их через запятую.

   ```ini
   [plugins]
   allow_loading_unsigned_plugins = ebor-vkalerts-app
   ```

3. Выполните `sudo systemctl restart grafana-server`. Откройте каталог плагинов и включите **VK Alerts** в нужной организации. [Загрузка неподписанных плагинов](https://grafana.com/docs/grafana/latest/administration/plugin-management/plugin-sign/)

При обновлении замените прежний каталог целиком во время остановки Grafana. Убедитесь, что пользователь Grafana может читать файлы и исполнять `gpx_vkalerts_*`. Настройки организации и зашифрованные секреты хранятся в базе Grafana. Для публичного распространения через каталог Grafana предусмотрена процедура подписи. [Подпись плагина](https://grafana.com/developers/plugin-tools/publish-a-plugin/sign-a-plugin)

## Docker

Распакуйте ZIP на хосте, например в `./plugins`. Добавьте монтирование и переменную окружения к существующему сервису Grafana в Compose, сохранив его остальные настройки и том с данными.

```yaml
services:
  grafana:
    environment:
      GF_PLUGINS_ALLOW_LOADING_UNSIGNED_PLUGINS: ebor-vkalerts-app
    volumes:
      - ./plugins/ebor-vkalerts-app:/var/lib/grafana/plugins/ebor-vkalerts-app:ro
```

Примените изменения через `docker compose up -d grafana`. При нескольких репликах установите ту же версию на каждую из них. В URL точки контакта укажите адрес Grafana, доступный из контейнера, с учётом подкаталога и настроек обратного прокси. Для обращения к VK серверу нужен исходящий HTTPS-доступ к `api.vk.com`. Для фотографий также нужен доступ к вашему каталогу изображений и выданному VK серверу загрузки. [Настройка скриншотов](images.ru.md)

Если в Grafana 12.4.0 вкладка **Overview** показывает заглушку для локального плагина, откройте **More apps → VK Alerts**. Главная страница приложения загружает тот же обзор с вашего сервера. Ссылка **Open VK Alerts settings** («Открыть настройки VK Alerts») ведёт к полям подключения.

## Как найти peer_id

Отправьте сообщение в нужный диалог после того, как сообщество получило к нему доступ. Вызовите `messages.getConversations` с ключом **этого сообщества**. Найдите беседу по `chat_settings.title` и скопируйте `conversation.peer.id`. Номер беседы, видимый в аккаунте участника, может отличаться.

Пример для Bash с `curl` и `jq` выводит последние диалоги. Введите токен в скрытом приглашении.

```bash
read -rs -p 'Токен сообщества VK: ' vk_token
printf '\n'
printf '%s' "$vk_token" | curl -sS https://api.vk.com/method/messages.getConversations \
  --data-urlencode 'access_token@-' --data 'v=5.199&count=20' |
  jq -r 'if .error then .error.error_code else .response.items[] | [.conversation.peer.id, (.conversation.chat_settings.title // .conversation.peer.type)] | @tsv end'
unset vk_token
```

После выбора диалога откройте вкладку **Настройки** в VK Alerts. Рядом с URL Webhook указаны поля точки контакта. [Схема методов VK](https://github.com/VKCOM/vk-api-schema/blob/master/messages/methods.json)
