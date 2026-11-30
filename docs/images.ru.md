# Изображения в уведомлениях VK

[English](images.md) · **Russian**

Скриншот панели создаёт Grafana через Image Renderer при срабатывании или восстановлении правила. Grafana публикует файл и передаёт его URL в стандартном Webhook. Для фотографии внутри сообщения VK Alerts скачивает готовый файл и загружает его в VK. Для ссылки в тексте достаточно шаблона точки контакта. [Скриншоты в Grafana Alerting](https://grafana.com/docs/grafana/latest/alerting/configure-notifications/template-notifications/images-in-notifications/)

## Подключение хранилища

На новой установке **Прикладывать фото к алёртам** включено. При `provider = local` оставьте **Адрес хранилища изображений** пустым. VK Alerts берёт корневой URL у Grafana и добавляет `public/img/attachments/`. Получившийся адрес виден в поле. Например, для `http://localhost:3000/` это `http://localhost:3000/public/img/attachments/`, а для `https://example.org/grafana/` каталог начинается с `https://example.org/grafana/public/img/attachments/`.

Для внешнего хранилища возьмите ссылку на готовый снимок. Она приходит в поле `alerts[].imageURL` стандартного Webhook. Чтобы увидеть её в сообщении VK, можно использовать [шаблон точки контакта](#ссылка-на-снимок-в-тексте) и вызвать новое срабатывание. Используйте общий каталог, в котором хранилище публикует снимки этого алёрта. Например, для `https://images.example.org/grafana/cpu.png?signature=example` укажите `https://images.example.org/grafana/` и нажмите **Сохранить**.

При обновлении сохраняется выбранный вручную каталог. Если в версии 0.2.0 вы сохранили пустое поле, переключатель будет выключен. Чтобы перейти на автоматический каталог, включите **Прикладывать фото к алёртам** и нажмите **Сохранить**.

Подходит HTTPS-каталог на вашем сервере или в объектном хранилище. Для локальной установки также поддерживается HTTP на `localhost` и на петлевых IP-адресах. Плагин сверяет схему, имя хоста, порт и каталог. Он скачивает файл по прямой ссылке, включая параметры временной подписанной ссылки. Перенаправления отключены. Токены Grafana и VK при скачивании не передаются. Ссылка должна работать с сервера плагина без входа в браузере.

## Настройки при запуске

Grafana может применить настройки организации из YAML при старте. После установки плагина положите файл `vk-alerts.yaml` в каталог `provisioning/plugins` (в стандартном Docker-образе это `/etc/grafana/provisioning/plugins`). Передайте контейнеру переменные из примера со своими значениями. [Provisioning приложений Grafana](https://grafana.com/docs/grafana/latest/administration/provisioning/#plugins)

```yaml
apiVersion: 1
apps:
  - type: ebor-vkalerts-app
    org_id: 1
    disabled: false
    jsonData:
      peerId: "$VK_PEER_ID"
    secureJsonData:
      vkToken: "$VK_TOKEN"
      hmacSecret: "$VK_HMAC_SECRET"
```

При отсутствии `jsonData.imageBaseUrl` или при значении `null` действует автоматический каталог Grafana. Для внешнего хранилища добавьте в `jsonData` строку `imageBaseUrl: "https://images.example.org/grafana/"`. Значение `imageBaseUrl: ""` включает отправку только текста. Если вы управляете настройками через YAML, вносите постоянные изменения в этот файл. Grafana читает его при каждом запуске.

## Быстрая проверка с готовой картинкой

1. Положите PNG или JPEG размером до 5 МиБ в указанный каталог.
2. Откройте **Alerting → Contact points**, выберите вашу точку контакта Webhook и нажмите **Test**. Выберите **Custom** и добавьте аннотацию с именем `image_url`. В значение вставьте полный URL файла, например `https://images.example.org/grafana/cpu.png`.
3. Нажмите **Send test notification**. В диалог VK должно прийти одно сообщение с текстом и прикреплённой фотографией. Та же аннотация работает в обычном правиле. Кнопка **Отправить тестовый текст в VK** на странице плагина проверяет отправку простого текста.

## Автоматический скриншот панели

1. Подключите к своей Grafana сервис **Grafana Image Renderer**. Для Docker сервисы должны видеть друг друга. Например, при именах сервисов `grafana` и `renderer` адрес рендерера для Grafana — `http://renderer:8081/render`, обратный адрес Grafana для рендерера — `http://grafana:3000/`. Задайте один и тот же секрет в `AUTH_TOKEN` рендерера и `renderer_token` Grafana. [Установка Grafana Image Renderer](https://grafana.com/docs/grafana/latest/setup-grafana/image-rendering/)
2. Включите создание и публикацию снимков. Ниже пример для одной локальной Grafana, которая сама раздаёт файлы. Если у вас уже настроено объектное хранилище для изображений, сохраните его текущий `provider`. [Настройки скриншотов Grafana](https://grafana.com/docs/grafana/latest/alerting/configure-notifications/template-notifications/images-in-notifications/)

   ```ini
   [rendering]
   server_url = http://renderer:8081/render
   callback_url = http://grafana:3000/
   renderer_token = <общий-секрет-рендерера>

   [unified_alerting.screenshots]
   capture = true
   upload_external_image_storage = true

   [external_image_storage]
   provider = local
   ```

3. Перезапустите Grafana. При `provider = local` Grafana публикует снимки в `<root_url>/public/img/attachments/`. Для локальной проверки с `root_url = http://localhost:3000/` это `http://localhost:3000/public/img/attachments/`. При подкаталоге Grafana сохраните его в URL. VK Alerts определяет локальный каталог автоматически. Для объектного хранилища укажите в плагине URL его каталога.
4. В **Alerting → Alert rules** откройте тестовое правило, которым управляет Grafana. В **Link dashboard and panel** выберите дашборд и конкретную панель. Выберите точку контакта VK и сохраните правило.
5. Вызовите **новое** срабатывание. Например, для тестового правила временно опустите порог ниже текущего значения графика. Дождитесь окончания интервала оценки, периода ожидания правила и задержки группировки. Проверьте в VK текст срабатывания и фото или ссылку на снимок панели, затем верните исходный порог. Стандартный тест точки контакта использует синтетический алёрт. Для проверки самого рендерера нужен переход состояния связанного с панелью правила.

При локальном провайдере Grafana публикует файлы по прямым ссылкам. У процесса Grafana должны быть права на запись в каталог изображений. Для нескольких реплик хранилище должно быть доступно той реплике, которая обрабатывает Webhook. [Варианты хранения изображений в Grafana](https://grafana.com/docs/grafana/latest/setup-grafana/configure-grafana/#external_image_storage)

## Ссылка на снимок в тексте

Чтобы VK Alerts только пересылал сообщение, выключите **Прикладывать фото к алёртам** и сохраните настройки. В точке контакта **Webhook → Message** вставьте шаблон ниже. Поле **Custom Payload** оставьте пустым и сохраните точку контакта. Если вы уже настроили собственный текст сообщения, добавьте к нему только цикл `range`.

```gotemplate
{{ range .Alerts -}}
{{ with .ImageURL }}Снимок панели — {{ . }}
{{ end -}}
{{ end -}}
{{ template "default.message" . }}
```

Шаблон добавляет ссылку для каждого алёрта с готовым снимком. Если снимков нет, в VK приходит обычный текст. Для автоматической съёмки выполните шаги из раздела «Автоматический скриншот панели». Получатели открывают ссылки со своих устройств, поэтому укажите в Grafana доступный им адрес сервера или хранилища. Адрес с `localhost` ведёт на устройство того, кто его открыл. [Свойство imageURL в Webhook Grafana](https://grafana.com/docs/grafana/latest/alerting/configure-notifications/manage-contact-points/integrations/webhook-notifier/#alert)

## Если пришёл только текст

- Если ожидаете фотовложение, сначала проверьте переключатель **Прикладывать фото к алёртам** и каталог в настройках VK Alerts.
- Если не работает автоматический снимок, сначала проверьте доставку готового файла через `image_url`. Затем проверьте привязку правила к панели и сообщения Grafana о работе рендерера. В стандартном Webhook ссылка на готовый снимок приходит в `alerts[].imageURL`. [Поля Webhook Grafana](https://grafana.com/docs/grafana/latest/alerting/configure-notifications/manage-contact-points/integrations/webhook-notifier/#alert)
- Если картинка указана, но отсутствует в VK, найдите в журнале плагина запись `VK screenshot skipped`. Причина подскажет, что проверить — каталог, срок действия ссылки, формат и размер файла или ответ метода VK. При ошибке доступа в `photos.*` проверьте права ключа сообщества на работу с фотографиями и сообщениями. [Методы фотографий VK](https://github.com/VKCOM/vk-api-schema/blob/master/photos/methods.json)
- В группе прикладывается **одна** картинка. Плагин просматривает алёрты по порядку. Для каждого он сначала проверяет `imageURL`, затем `annotations.image_url`. Первую ссылку из разрешённого каталога он пробует загрузить один раз. Если загрузка не удалась, текст всё равно отправляется.
