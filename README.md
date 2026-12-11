# Практическая работа 6

**Вариант 2.** Сервис применяет промокод к заказу через `POST /apply`. Текущую стоимость заказа и признак другой скидки сервис получает от Pricing Service.

- `PERCENT` рассчитывается от текущей стоимости заказа. `FIXED` вычитает фиксированную сумму. Скидка ограничена стоимостью заказа, поэтому итоговая сумма всегда неотрицательна.
- Сервис проверяет срок действия промокода, минимальную стоимость заказа, общий лимит использований, ограничение «один раз на пользователя» и совместимость с другими скидками.
- При успехе сервис возвращает исходную стоимость, скидку и итоговую стоимость. Проверка лимита и запись успешного применения выполняются в одной транзакции. При отказе счетчик использований и история применения сохраняют прежние значения.

## Установка и запуск

Требуется Go 1.25.0 или новее. Проект использует стандартную библиотеку Go. Тесты используют временные файлы и локальные заглушки, поэтому для запуска достаточно Git и Go. Код и тесты находятся в ветке `pr6-final`.

```bash
git clone --branch pr6-final https://github.com/loikx/tests-labwork5.git
cd tests-labwork5
go test -count=1 ./...
```

Запуск отдельных наборов:

```bash
go test -count=1 -v ./internal/domain/service ./internal/application/usecase  # Unit
go test -count=1 -v ./internal/transport/httpapi                               # API
go test -count=1 -v ./internal/infrastructure/pricing                          # Contract
go test -count=1 -v ./internal/system                                          # System
```

`cmd/main.go` содержит заглушку. Рабочий HTTP-обработчик `POST /apply` запускается в тестах. Системные тесты поднимают его на локальном сервере `httptest`.

## API и контракт с Pricing Service

Тело запроса `POST /apply` с обязательными строковыми полями:

```json
{"code":"SALE20","user_id":"u1","order_id":"o1"}
```

Пример ответа `200 OK` для заказа стоимостью 2000 и скидки 20%. `original_price` содержит текущую стоимость из Pricing Service до применения нового промокода.

```json
{"original_price":2000,"discount_amount":400,"final_price":1600}
```

Ошибки применения возвращаются в поле `reason`.

| HTTP | Значение `reason` |
| --- | --- |
| `400` | `invalid_request` |
| `404` | `promocode_not_found` |
| `409` | `promocode_not_started`, `promocode_expired`, `minimum_price_not_met`, `usage_limit_reached`, `already_used_by_user` или `incompatible_discount` |
| `503` | `pricing_unavailable` |
| `500` | `internal_error` |

Клиент отправляет `GET /orders/{order_id}/pricing` без тела и экранирует идентификатор в пути. Ответ `200 OK` должен содержать один JSON-объект с тремя обязательными полями: `order_id` совпадает с запрошенным ID, `current_price` является неотрицательным целым числом в диапазоне `int64`, `has_applied_discount` является логическим значением. Дополнительные поля допустимы. Сетевой сбой, некорректный ответ или статус Pricing Service, отличный от `200` (включая `404` для отсутствующего заказа), дают `503 pricing_unavailable` в `POST /apply`.

## Границы тестов

| Вид | Проверяемые сценарии | Компоненты |
| --- | --- | --- |
| Unit | Расчет `PERCENT` и `FIXED`, скидка 100%, ограничение скидки стоимостью заказа, нулевые и некорректные значения. Проверки правил охватывают границы срока и минимальной суммы, лимиты, несовместимость скидок и сбои при учете применения. | Калькулятор, правила и сценарий применения вызываются напрямую. В тестах сценария хранилище, часы и Pricing Service заменены тестовыми реализациями. |
| API | Статусы, JSON и число использований для успеха, ошибок запроса, неизвестного кода, повторного применения, конфликта скидок и повтора после сбоя Pricing Service. | Настоящий обработчик через `ServeHTTP` и `httptest.ResponseRecorder`, временное файловое хранилище и настоящий HTTP-клиент с локальной заглушкой Pricing Service. |
| Contract | Метод, путь и экранирование ID, структура ответа, совпадение ID, диапазон и тип цены, наличие признака скидки, ошибочные статусы и отмена запроса. | Настоящий HTTP-клиент и сервер-заглушка Pricing Service с заданными ответами. |
| System | Сценарии S1-S4 из отчета: расчет скидки, одно использование на пользователя, конфликт скидок и повтор после сбоя. Отдельный сценарий проверяет общий лимит при параллельных запросах. | Запросы идут по HTTP к собранному сервису. Тесты повторно открывают настоящее JSON-хранилище и проверяют сохраненные записи. Pricing Service заменен заглушкой на уровне интерфейса. |

Отчет описывает общий лимит (A2) и успешную фиксированную скидку (A5) как API-сценарии. В текущем коде общий лимит проверяется системным тестом параллельных запросов и unit-тестами правил применения. Расчет фиксированной скидки покрыт unit-тестами калькулятора. Позитивный API-сценарий использует процентную скидку.

## Участники и pull requests

| Участник | Вклад | Pull request |
| --- | --- | --- |
| Леонтий Вартанян (`loikx`) | Базовые модели и интерфейсы, калькулятор процентных и фиксированных скидок, unit-тесты расчета | [#1](https://github.com/loikx/tests-labwork5/pull/1), [#2](https://github.com/loikx/tests-labwork5/pull/2) |
| Александр Дашкевич (`Mega1od0n`) | Правила применения промокода, сценарий учета успешного применения и unit-тесты | [#3](https://github.com/loikx/tests-labwork5/pull/3) |
| Петр Григорьев (`Consoooomer`) | Обработчик `POST /apply`, правила и учет применения в собранном сервисе, файловое хранилище и системные тесты | [#4](https://github.com/loikx/tests-labwork5/pull/4) |
| Константин Губанов (`wox-ty`) | HTTP-клиент Pricing Service, API-тесты и контрактные тесты | [#5](https://github.com/loikx/tests-labwork5/pull/5) |

## TDD-коммиты

| Что проверяли | Red | Green | Refactor |
| --- | --- | --- | --- |
| Базовый расчет `PERCENT` и `FIXED` | [`bf9161a`](https://github.com/loikx/tests-labwork5/commit/bf9161aead452177810b134eb17559e2825bdcea) | [`7bf736d`](https://github.com/loikx/tests-labwork5/commit/7bf736d4807ef4749132e9df9a57e54282e0c92f) | - |
| Границы и ошибки калькулятора | [`b92ca6e`](https://github.com/loikx/tests-labwork5/commit/b92ca6e8efee0045d60e2fa6f5a8250bd08e2faf) | [`6bbd757`](https://github.com/loikx/tests-labwork5/commit/6bbd757cc4987edb5df7253a7c3ea5317b68096e) | - |
| Правила применения и запись использования | [`14f9395`](https://github.com/loikx/tests-labwork5/commit/14f93958feb581f438a02067d15ed2680c2b8fa2) | [`99a0c4c`](https://github.com/loikx/tests-labwork5/commit/99a0c4c43076c47792a90ea3f19244536737862a) | Общая настройка unit-тестов [`2669f5c`](https://github.com/loikx/tests-labwork5/commit/2669f5c004fe54329442aab805e504436be667dd) |
| Системные сценарии с файловым хранилищем | [`faed8d4`](https://github.com/loikx/tests-labwork5/commit/faed8d41643f8180541fdea3817580d75877721f) | [`8893124`](https://github.com/loikx/tests-labwork5/commit/8893124e3f29389733df838df886fe6a0c9eb523) | Выделение транзакции хранилища [`9c47cd4`](https://github.com/loikx/tests-labwork5/commit/9c47cd4288042bb8311cdf382a82cf23d266f090) |
| API и контракт Pricing Service | [`08523de`](https://github.com/loikx/tests-labwork5/commit/08523de5df1787a59d084c9e1cfc4379d42bcfb0) | [`80899cd`](https://github.com/loikx/tests-labwork5/commit/80899cd49e0e6dc2a436d0d4e62330ff36c33c79) | Общая настройка API-тестов, дополнительные контрактные проверки и документация [`5da0316`](https://github.com/loikx/tests-labwork5/commit/5da03162e484d923dfc25f422b58083c4e04b2a2) |

## Итоговый коммит

[`be09ce2577a5f226585da924cba8fb60a07905ae`](https://github.com/loikx/tests-labwork5/commit/be09ce2577a5f226585da924cba8fb60a07905ae) объединяет изменения всех пяти PR. Все четыре вида тестов запускаются из одного дерева исходников командой `go test -count=1 ./...`.
