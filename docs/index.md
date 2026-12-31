---
aside: false
outline: false
pageClass: api-page
---

<script setup>
import { useOpenapi } from 'vitepress-openapi/client'
import spec from './public/openapi.json'

const openapi = useOpenapi()

function responsesOf(operationId) {
  const resolved = openapi?.getOperation?.(operationId)?.responses
  if (resolved) return resolved
  for (const path of Object.values(spec.paths)) {
    for (const op of Object.values(path)) {
      if (op && op.operationId === operationId) return op.responses ?? {}
    }
  }
  return {}
}
</script>

# StreamShop Public API {#top}

Публичный API для внешних клиентов: каталог услуг, баланс и заказы «Живой чат», «Комментарии» (Telegram), услуги Telegram (просмотры, подписчики, реакции, звёзды, нейрокомменты) и «Премия SLAY». Автонакрутка через API недоступна.
Аутентификация по заголовку `x-api-key`, успешные ответы — в конверте `{ success, data }`.
Об изменении статуса заказа сообщает [callback (webhook)](#webhooks): адрес для ключа настраивается
в панели (`panel/settings`).

<div class="api-callout">

**Base URL** · <code>https://shop-stream.ru/api/v1</code> — путь эндпоинта добавляется к базе
(итоговый пример: `https://shop-stream.ru/api/v1/services`). Версия API — часть пути.

</div>

## Аутентификация {#auth}

Каждый запрос должен содержать заголовок:

```http
x-api-key: <ключ>
```

- Ключ привязан к **конкретному пользователю** и даёт доступ ТОЛЬКО к его данным.
- Выпускается **только администратором** (admin/moder). Полный ключ показывается
  **один раз** при выпуске; список своих ключей пользователь видит в `panel/settings`.
- Cookie-сессии публичным API **не принимаются**.

Нет ключа / невалидный ключ → **401**.

## Конверт ответа {#envelope}

Успех:

```json
{ "success": true, "data": { "...": "payload" } }
```

| Поле | Тип | Описание |
|------|-----|----------|
| `success` | boolean | всегда `true` при успехе |
| `data` | object | полезная нагрузка |

Ошибка (HTTP-статус 4xx/5xx, тело не использует конверт `success`):

```json
{
  "error": true,
  "url": "https://shop-stream.ru/api/v1/orders",
  "statusCode": 409,
  "statusMessage": "insufficient balance",
  "message": "insufficient balance",
  "data": { "code": "free_test_used_chat" }
}
```

| Поле | Тип | Описание |
|------|-----|----------|
| `error` | boolean | всегда `true` |
| `url` | string | URL запроса |
| `statusCode` | integer | HTTP-статус |
| `statusMessage` / `message` | string | причина отказа (одинаковы) |
| `data.code` | string? | стабильный код ошибки заказа, если известен (необязательно) |

> Все [SDK](#sdk) распаковывают конверт автоматически: методы возвращают сразу `data`,
> а при ошибке бросают типизированный `ShopStreamApiError(status, errors, requestId)`
> (`errors` — тело ответа-ошибки; `requestId` для публичного API не приходит).

## Ошибки и лимиты {#errors}

| Код | Когда |
|-----|-------|
| **400** | ошибка валидации тела запроса или некорректный id заказа |
| **401** | нет ключа / невалидный или истёкший ключ |
| **403** | пользователь заблокирован |
| **404** | чужой или несуществующий заказ |
| **409** | бизнес-ограничение, например недостаточно средств (`insufficient balance`) или бесплатный тест уже использован |
| **429** | превышен лимит запросов |
| **502** | сервис заказов недоступен или вернул ошибку |

**Лимит:** 60 запросов в минуту на ключ. Превышение → **429** (рекомендуется
экспоненциальный backoff).

## Callback (webhook) {#webhooks}

Пользователь ключа может указать адрес callback в `panel/settings` (адрес только `https`, без
логина/пароля, не `localhost` и не приватные сети). Когда у заказа, **оформленного этим ключом**,
меняется статус, на адрес приходит `POST` с JSON:

```json
{
  "id": "<delivery id>",
  "type": "order.status_changed",
  "createdAt": "2026-07-01T18:00:00.000Z",
  "data": {
    "orderId": "3f1a9c2e4b7d4a109c1e2b6f5a8d0e11",
    "status": "InProgress",
    "previousStatus": "Accepted",
    "order": { "...": "тот же объект, что возвращает GET /orders/{id}" }
  }
}
```

Заголовки: `x-streamshop-event`, `x-streamshop-delivery`, `x-streamshop-timestamp`,
`x-streamshop-signature: sha256=<hex>`. Подпись — HMAC-SHA256 от строки `<timestamp>.<тело>`
с секретом вида `whsec_…` (его показывает панель); проверяйте и подпись, и свежесть timestamp.

Ответ получателя с кодом 2xx считается успехом. При ошибке или таймауте (10 с) доставка
повторяется ещё 3 раза: через 5 с, 30 с и 5 минут. Очередь повторов хранится в памяти сервера и
после его перезапуска теряется, поэтому для надёжности периодически сверяйтесь через
`GET /orders/{id}`.

#### Статусы в webhook для услуг Telegram (`TgService`)

Заказы `TgService` после создания сразу переходят в `InProgress` (либо `Completed`). Далее при
синхронизации с поставщиком могут приходить события `order.status_changed` со статусами:

| `status` | `params.providerStatus` | Значение |
|----------|-------------------------|----------|
| `InProgress` | `pending` / `in_progress` / `unconfirmed` | Заказ принят и выполняется (прогресс — в `params.delivered`). `unconfirmed` — ожидается подтверждение поставщика. |
| `InProgress` | `partial` | Поставщик выполнил заказ частично; итоговое решение по возврату принимает администратор. |
| `Completed` | `completed` | Заказ успешно выполнен. |
| `Cancelled` | `failed` | Поставщик не выполнил заказ (или не подтвердил в течение 15 мин) — полная сумма автоматически возвращена на баланс. |

## Перечисления {#enums}

- **Platform:** `Twitch` · `Kick` · `Youtube` · `Wtv` · `Vkplay` · `Telegram` · `Slay` — `Telegram` у услуг `Comment` и `TgService`, `Slay` у услуги `Slay`
- **ServiceType:** `Follow` · `Chat` · `Viewer` · `Comment` · `TgService` · `View` · `Slay` — в `GET /services` и при создании заказов доступны
  `Chat` (`POST /orders`), `Comment` (`POST /orders/comments`), `TgService` (`POST /orders/tg-services`) и `Slay` (`POST /orders/slay`). Автонакрутка в API не выводится.
- **OrderStatus:** `Searching` · `Accepted` · `InProgress` · `Paused` · `Cancelled` · `Completed`

<div class="op-card op-grid">
<div class="op-col">

## Список услуг {#op-listServices}

<OAOperation operationId="listServices" />

</div>
<div class="op-col">
<ClientOnly>
<OAOperationContext operationId="listServices" :openapi="openapi">

<OAResponses operationId="listServices" :responses="responsesOf('listServices')" />

<OACodeSamples operationId="listServices" />

</OAOperationContext>
</ClientOnly>
</div>
</div>

<div class="op-card op-grid">
<div class="op-col">

## Баланс {#op-getBalance}

<OAOperation operationId="getBalance" />

</div>
<div class="op-col">
<ClientOnly>
<OAOperationContext operationId="getBalance" :openapi="openapi">

<OAResponses operationId="getBalance" :responses="responsesOf('getBalance')" />

<OACodeSamples operationId="getBalance" />

</OAOperationContext>
</ClientOnly>
</div>
</div>

<div class="op-card op-grid">
<div class="op-col">

## Создать заказ «Живой чат» {#op-createChatOrder}

### Поле `channelUrl` {#channel-url}

Передавайте **название канала** или **ссылку на канал** выбранной площадки.

- **YouTube** — принимаются все виды ссылок, и в заказе сохраняется **ровно та ссылка, которую вы передали**
  (без каких-либо изменений), она же возвращается в `params.channelUrl`.
- **Остальные площадки** — сервер приводит значение к каноничной ссылке канала (берёт ник из пути ссылки,
  хвост вроде `/videos/…` отбрасывает), именно она сохраняется в заказе.

| Площадка | Принимается | Сохраняется как |
|----------|-------------|-----------------|
| Twitch | `somechannel`, `twitch.tv/somechannel` | `https://twitch.tv/somechannel` |
| Kick | `somechannel`, `kick.com/somechannel` | `https://kick.com/somechannel` |
| YouTube | ссылка любого вида из таблицы ниже | та же ссылка без изменений |
| YouTube | ник `MrBeast` или `@MrBeast` (без ссылки) | `https://youtube.com/@MrBeast` |
| Wtv | `somechannel`, `https://w.tv/somechannel` | `https://w.tv/somechannel` |
| Vkplay | `somechannel`, `https://live.vkvideo.ru/somechannel`, `https://vkplay.live/somechannel` | `https://live.vkvideo.ru/somechannel` |

Ссылка другой площадки или ник неподходящей длины → **400**.

#### YouTube: поддерживаемые ссылки {#youtube-links}

Схема (`https://`) необязательна, `www.`, `m.` и `music.` допускаются, параметры (`?si=…`) и завершающий `/` не мешают.

| Вид | Пример |
|-----|--------|
| Хэндл | `https://www.youtube.com/@MrBeast`, `https://www.youtube.com/@MrBeast/live`, `…/@MrBeast/videos` |
| Идентификатор канала | `https://www.youtube.com/channel/UCX6OQ3DkcsbYNE6H8uQQuVA` |
| Пользователь (старый вид) | `https://www.youtube.com/user/PewDiePie` |
| Пользовательский адрес | `https://www.youtube.com/c/SomeName`, `https://www.youtube.com/SomeName` |
| Видео и трансляции | `https://www.youtube.com/watch?v=dQw4w9WgXcQ`, `https://www.youtube.com/live/dQw4w9WgXcQ`, `https://youtu.be/dQw4w9WgXcQ`, `…/shorts/…`, `…/embed/…` |

Если ссылка не распознана (например, плейлист или результаты поиска) — **400**.

<OAOperation operationId="createChatOrder" />

</div>
<div class="op-col">
<ClientOnly>
<OAOperationContext operationId="createChatOrder" :openapi="openapi">

<OAResponses operationId="createChatOrder" :responses="responsesOf('createChatOrder')" />

<OACodeSamples operationId="createChatOrder" />

</OAOperationContext>
</ClientOnly>
</div>
</div>

<div class="op-card op-grid">
<div class="op-col">

## Создать заказ «Комментарии» {#op-createCommentOrder}

Заказ комментариев под постом в Telegram. Два вида: **пост уже вышел** (`postUrl`) — работа начинается
сразу; **пост запланирован** (`channelUrl` + `startAt`) — оформлять нужно минимум за 30 минут до выхода.
Цена поста и цены подписок — в `GET /services` (услуга `Telegram` / `Comment`). Оформить подписку через
API нельзя: цены подписок отдаются только для вывода. Бесплатный тест и промокоды недоступны.
Статусы заказа приходят на [callback (webhook)](#webhooks), адрес которого настраивается для ключа в `panel/settings`.

<OAOperation operationId="createCommentOrder" />

</div>
<div class="op-col">
<ClientOnly>
<OAOperationContext operationId="createCommentOrder" :openapi="openapi">

<OAResponses operationId="createCommentOrder" :responses="responsesOf('createCommentOrder')" />

<OACodeSamples operationId="createCommentOrder" />

</OAOperationContext>
</ClientOnly>
</div>
</div>

<div class="op-card op-grid">
<div class="op-col">

## Создать заказ услуги Telegram {#op-createTgServiceOrder}

Заказ на услуги Telegram (просмотры, подписчики, реакции, звёзды, нейрокомменты).
Актуальный список кодов услуг (`code`), лимитов (`minQuantity`..`maxQuantity`), типа цели (`needs`:
`post`, `channel` или `username`), групп вариантов и цен (`cost.price` — за 1000 ед., `cost.perUnit` — за 1 ед.)
отдаётся в `GET /services` (тип `TgService`).

- Скидки из профиля пользователя (персональная скидка, фиксированная цена за единицу, накопительная
  скидка) автоматически учитываются как при выдаче цен в `GET /services` (если для ключа включена
  настройка `showDiscountedPrices`), так и при расчёте и списании заказа.
- Для `neyrokommenty` доступны дополнительные необязательные поля:
  - `durationMin` — время распределения доставки в минутах (`10..360`);
  - `userContext` — контекст поста для ИИ (`15..300` символов);
  - `streamerGender` — пол стримера: `male` (мужской), `female` (женский), `auto` (без явного указания).
- Автонакрутка, промокоды и бесплатный тест через API недоступны.
- Статусы заказа и прогресс (`delivered`, `providerStatus`) приходят на [callback (webhook)](#webhooks).

<OAOperation operationId="createTgServiceOrder" />

</div>
<div class="op-col">
<ClientOnly>
<OAOperationContext operationId="createTgServiceOrder" :openapi="openapi">

<OAResponses operationId="createTgServiceOrder" :responses="responsesOf('createTgServiceOrder')" />

<OACodeSamples operationId="createTgServiceOrder" />

</OAOperationContext>
</ClientOnly>
</div>
</div>

<div class="op-card op-grid">
<div class="op-col">

## Создать заказ «Премия SLAY» {#op-createSlayOrder}

Заказ накрутки голосов в номинациях «Премия SLAY». Выберите номинацию (`nominationId`), участника (`contender` — обязателен, если для выбранной номинации в каталоге задан список претендентов) и количество голосов (`votes` в пределах `minVotes`..`maxVotes`). Категорию (`category`: `streamers` или `nominations`) указывать необязательно — сервер определяет её автоматически по номинации.

Тариф за 1 голос, лимиты голосов, дата окончания голосования и список доступных номинаций с участниками отдаются в `GET /services` (услуга `Slay` / `Slay`). Сумму рассчитывает сервер по тарифу и скидкам владельца ключа и списывает с баланса.

Статусы заказа приходят на [callback (webhook)](#webhooks), адрес которого настраивается для ключа в `panel/settings`.

<OAOperation operationId="createSlayOrder" />

</div>
<div class="op-col">
<ClientOnly>
<OAOperationContext operationId="createSlayOrder" :openapi="openapi">

<OAResponses operationId="createSlayOrder" :responses="responsesOf('createSlayOrder')" />

<OACodeSamples operationId="createSlayOrder" />

</OAOperationContext>
</ClientOnly>
</div>
</div>

<div class="op-card op-grid">
<div class="op-col">

## Получить заказ по id {#op-getOrder}

<OAOperation operationId="getOrder" />

</div>
<div class="op-col">
<ClientOnly>
<OAOperationContext operationId="getOrder" :openapi="openapi">

<OAResponses operationId="getOrder" :responses="responsesOf('getOrder')" />

<OACodeSamples operationId="getOrder" />

</OAOperationContext>
</ClientOnly>
</div>
</div>

## SDK {#sdk}

Готовые тонкие клиенты под 4 языка. Одинаковый набор методов, авто-распаковка конверта,
типизированная ошибка `ShopStreamApiError`. Исходники — в директориях `*-sdk/` репозитория.

::: code-group

```ts [JavaScript / TS]
import { ShopStreamClient } from '@shopstream/sdk';

const client = new ShopStreamClient({
  apiKey: process.env.SHOPSTREAM_API_KEY!,
  baseUrl: 'https://shop-stream.ru/api/v1',
});

const { services } = await client.listServices();
const { balance } = await client.getBalance();

const order = await client.createChatOrder({
  platform: 'Twitch',
  channelUrl: 'https://twitch.tv/example',
  startAt: '2026-07-01T18:00:00.000Z',
  durationMinutes: 120,
});

const fetched = await client.getOrder(order.id);

// Комментарии (Telegram): пост уже вышел
const commentOrder = await client.createCommentOrder({
  postUrl: 'https://t.me/channel/123',
});

// Услуги Telegram: просмотры / нейрокомменты
const tgOrder = await client.createTgServiceOrder({
  service: 'neyrokommenty',
  link: 'https://t.me/example/123',
  quantity: 10,
  durationMin: 30,
  streamerGender: 'female',
});

// Премия SLAY: выбор номинации, участника и количества голосов
const slayOrder = await client.createSlayOrder({
  nominationId: 'slay-king',
  contender: 'Bratishkin',
  votes: 100,
});
```

```python [Python]
from shopstream import ShopStreamClient, CreateChatOrderInput, CreateCommentOrderInput, CreateTgServiceOrderInput, CreateSlayOrderInput, Platform

client = ShopStreamClient(
    api_key="sk_live_...",
    base_url="https://shop-stream.ru/api/v1",
)

services = client.list_services()
balance = client.get_balance()

order = client.create_chat_order(
    CreateChatOrderInput(
        platform=Platform.TWITCH,
        channel_url="https://twitch.tv/example",
        start_at="2026-07-01T18:00:00.000Z",
        duration_minutes=120,
    )
)

fetched = client.get_order(order.id)

# Комментарии (Telegram): пост уже вышел
comment_order = client.create_comment_order(
    CreateCommentOrderInput(post_url="https://t.me/channel/123")
)

# Услуги Telegram: просмотры / нейрокомменты
tg_order = client.create_tg_service_order(
    CreateTgServiceOrderInput(
        service="neyrokommenty",
        link="https://t.me/example/123",
        quantity=10,
        duration_min=30,
        streamer_gender="female",
    )
)

# Премия SLAY: выбор номинации, участника и количества голосов
slay_order = client.create_slay_order(
    CreateSlayOrderInput(nomination_id="slay-king", contender="Bratishkin", votes=100)
)
```

```php [PHP]
use ShopStream\Client;
use ShopStream\CreateChatOrderInput;
use ShopStream\CreateCommentOrderInput;
use ShopStream\CreateTgServiceOrderInput;
use ShopStream\CreateSlayOrderInput;
use ShopStream\Enums\Platform;

$client = new Client('sk_live_...', 'https://shop-stream.ru/api/v1');

$services = $client->listServices();
$balance = $client->getBalance();

$order = $client->createChatOrder(new CreateChatOrderInput(
    platform: Platform::Twitch,
    channelUrl: 'https://twitch.tv/example',
    startAt: '2026-07-01T18:00:00.000Z',
    durationMinutes: 120,
));

$fetched = $client->getOrder($order->id);

// Комментарии (Telegram): пост уже вышел
$commentOrder = $client->createCommentOrder(new CreateCommentOrderInput(
    postUrl: 'https://t.me/channel/123',
));

// Услуги Telegram: просмотры / нейрокомменты
$tgOrder = $client->createTgServiceOrder(new CreateTgServiceOrderInput(
    service: 'neyrokommenty',
    link: 'https://t.me/example/123',
    quantity: 10,
    durationMin: 30,
    streamerGender: 'female',
));

// Премия SLAY: выбор номинации, участника и количества голосов
$slayOrder = $client->createSlayOrder(new CreateSlayOrderInput(
    nominationId: 'slay-king',
    votes: 100,
    contender: 'Bratishkin',
));
```

```go [Go]
import (
    "context"
    shopstream "github.com/shopstream/go-sdk"
)

client, _ := shopstream.NewClient("sk_live_...", "https://shop-stream.ru/api/v1")
ctx := context.Background()

services, _ := client.ListServices(ctx)
balance, _ := client.GetBalance(ctx)

order, _ := client.CreateChatOrder(ctx, shopstream.CreateChatOrderInput{
    Platform:        shopstream.PlatformTwitch,
    ChannelURL:      "https://twitch.tv/example",
    StartAt:         "2026-07-01T18:00:00.000Z",
    DurationMinutes: 120,
})

fetched, _ := client.GetOrder(ctx, order.ID)

// Комментарии (Telegram): пост уже вышел
postURL := "https://t.me/channel/123"
commentOrder, _ := client.CreateCommentOrder(ctx, shopstream.CreateCommentOrderInput{PostURL: &postURL})

// Услуги Telegram: просмотры / нейрокомменты
durationMin := 30
gender := "female"
tgOrder, _ := client.CreateTgServiceOrder(ctx, shopstream.CreateTgServiceOrderInput{
    Service:        "neyrokommenty",
    Link:           "https://t.me/example/123",
    Quantity:       10,
    DurationMin:    &durationMin,
    StreamerGender: &gender,
})

// Премия SLAY: выбор номинации, участника и количества голосов
contender := "Bratishkin"
slayOrder, _ := client.CreateSlayOrder(ctx, shopstream.CreateSlayOrderInput{
    NominationID: "slay-king",
    Contender:    &contender,
    Votes:        100,
})
```

:::

| Метод | Запрос |
|-------|--------|
| `listServices()` | `GET /services` |
| `getBalance()` | `GET /balance` |
| `createChatOrder(...)` | `POST /orders` |
| `createCommentOrder(...)` | `POST /orders/comments` |
| `createTgServiceOrder(...)` | `POST /orders/tg-services` |
| `createSlayOrder(...)` | `POST /orders/slay` |
| `getOrder(id)` | `GET /orders/{id}` |

Полные README — в `javascript-sdk/`, `python-sdk/`, `php-sdk/`, `go-sdk/`.
