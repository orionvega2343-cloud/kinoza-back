# Friends

Домен социальных связей: заявки в друзья, список друзей, блокировки.

## Сущности

- **FriendRequest** — заявка в друзья. Статусы: `pending`, `accepted`, `declined`.
- **Friendship** — симметричная связь (`user_id_a < user_id_b`), создаётся при accept заявки.
- **Block** — симметричная блокировка (`user_id_a < user_id_b`).

## Эндпоинты

| Метод | Путь | Описание |
|-------|------|----------|
| POST | `/friends/requests` | отправить заявку |
| POST | `/friends/requests/:id/accept` | принять заявку |
| POST | `/friends/requests/:id/decline` | отклонить заявку |
| GET | `/friends/requests/incoming` | входящие заявки |
| GET | `/friends/requests/outgoing` | исходящие заявки |
| GET | `/friends` | список друзей |
| DELETE | `/friends/:friendId` | удалить из друзей |
| POST | `/blocks` | заблокировать |
| DELETE | `/blocks` | разблокировать |
| GET | `/blocks` | список блокировок |

## Ошибки

| Ошибка | HTTP |
|--------|------|
| `ErrSelfRequest` / `ErrBlockSelf` | 400 |
| `ErrNotRecipient` | 403 |
| `ErrRequestNotFound` / `ErrFriendshipNotFound` / `ErrBlockNotFound` / `ErrUserNotFound` | 404 |
| `ErrRequestAlreadyExists` / `ErrAlreadyFriends` / `ErrInvalidTransition` / `ErrBlockAlreadyExists` | 409 |

## Транзакции

- **Accept** — одна транзакция: `friend_requests` (статус → accepted) + `friendships` (создание), с `FOR UPDATE` по заявке.

## Тесты

- `service/block_service_test.go` — unit-тесты сервиса Block.
- `handler/block_handler_test.go` — httptest-тесты хендлера Block.

## TODO

- Rate limiting на `POST /friends/requests` (token bucket в Redis).
- Блокировка не блокирует автоматически дружбу — при необходимости добавить.