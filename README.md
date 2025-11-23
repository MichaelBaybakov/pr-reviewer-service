# pr-reviewer-service

Сервис для назначения ревьюеров на pull request-ы

Возможности:
- Создание пулл реквестов и назначение до 2 ревьюеров на него (исключая автора PR)
- Создание команд и пользователей
- Мерджить пулл реквесты (операция идемпотентная)
- Переназначить 1 ревьюера в пулл реквесте (если это возможно)
- Получение статистики по назначению пользователей и и назначений по PR
- Логгирование ошибок через slog

Запуск проекта:
### docker-compose up
Сервис слушает порт: 8080

## API

- POST /team/add - добавить команду
- GET /team/get?team_name=<name> - получение команды и ее пользователей
- POST /pullRequest/create - создание PR и назначение до 2 ревьюеров 
- POST /pullRequest/merge - мердж PR
- POST /pullRequest/reassign - переназначение одного ревьюера
- POST /users/setIsActive - установить флаг активности пользователя
- GET /users/getReview?user_id=<id> - список PR на которые пользователь назначен ревьюером
- GET /stats/assignments - статистика по PR & пользователям

## Миграции

Миграции хранятся /migrations:
- 001_create_team.sql
- 002_create_create_users.sql
- 003_create_pull_requests.sql
При запуске они автоматически выполняются

## Допущения
- Пользователь может принадлежать только 1 команде (пользователь не может одновременно состоять в двух командах)
- Если пользователь назначен ревьюером на PR, а затем изменить его статус на is_active=false, то пользователь останется назначенным на PR
- Неактивный автор не может создать PR

## Дополнительные задания
- Описать конфигурацию линтера (выполнено .golangci.yml)
- Добавить простой эндпоинт статистики (выполнено)
- Провести нагрузочное тестирование ( выполнено через hey)

## Нагрузочное тестирование

Нагрузочное тестирование проводилось с помощью инструмента hey.
**Тестирование**
- Эндпоинт: POST /users/setIsActive; 
- Эндпоинт: GET /team/get?team_name=QA
- Эндпоинт: GET /stats/assignments
- Запросы: 150, (-c = 5)
- RPS ~ 5
```bash 
Summary:
  Total:        30.0348 secs
  Slowest:      0.0868 secs
  Fastest:      0.0037 secs
  Average:      0.0258 secs
  Requests/sec: 4.9942

  Total data:   12600 bytes
  Size/request: 84 bytes```

Summary:
  Total:        30.0350 secs
  Slowest:      0.0592 secs
  Fastest:      0.0025 secs
  Average:      0.0190 secs
  Requests/sec: 4.9942

  Total data:   29250 bytes
  Size/request: 195 bytes

Summary:
  Total:        30.0331 secs
  Slowest:      0.2126 secs
  Fastest:      0.0025 secs
  Average:      0.0286 secs
  Requests/sec: 4.9945
```


