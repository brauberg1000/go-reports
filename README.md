# go-reports

Автономная библиотека/сервис на Go для генерации отчетов в `xlsx` и `pdf` из данных, заданных прямо в коде (без БД и без интеграции с Laravel).

## Требования

- Go 1.22+

## Запуск

```bash
cd go-reports
go mod tidy
go run .
```

По умолчанию сервис запускается на `:8088`. Можно изменить через переменную `PORT`.

## Эндпоинты

- `GET /health`
- `POST /v1/reports/render` — рендер по входному JSON payload
- `GET /report/sample/{type}.{format}` — встроенные примеры
  - `type`: `project_registry`, `income_and_expenses`, `tasks_and_problems`, `tasks_tree_body`, `employees`
  - `format`: `xlsx` или `pdf`

## CLI без HTTP

Можно генерировать файлы как обычный скрипт, без запуска сервера:

```bash
cd go-reports
go run ./cmd/generate --type project_registry --format xlsx --out ./project_registry.xlsx
go run ./cmd/generate --type employees --format pdf --out ./employees.pdf
go run ./cmd/generate --type tasks_tree_body --format xlsx --out ./tasks_tree_body.xlsx
```

## Проверка через curl

```bash
curl -fS "http://localhost:8088/health"
curl -fSLo sample-projects.xlsx "http://localhost:8088/report/sample/project_registry.xlsx"
curl -fSLo sample-employees.pdf "http://localhost:8088/report/sample/employees.pdf"
```

## Пример payload для `POST /v1/reports/render`

```json
{
  "report_type": "project_registry",
  "format": "xlsx",
  "title": "Реестр проектов",
  "header_data": {
    "project_name": "Название проекта",
    "project_status": "Статус",
    "project_budget": "Бюджет"
  },
  "structure": {
    "project_name": { "parent_field_name": null },
    "project_status": { "parent_field_name": null },
    "project_budget": { "parent_field_name": null }
  },
  "rows": [
    {
      "nodes": [
        { "field_name": "project_name", "item": "Сигнализация", "children": [] },
        { "field_name": "project_status", "item": "В работе", "children": [] },
        { "field_name": "project_budget", "item": "850000", "children": [] }
      ]
    }
  ]
}
```

