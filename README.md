## Запуск
1. **Установить git**
2. **Из корня проекта прописать команду:**
```bash
make build
```
или
```powershell
make build-win
```
применчание - cli скомпилируется в папку dist
## Использование
### Флаги
| Флаг  | Описание |По умолчанию| Пример |
| ------------- | ------------- |----------|----|
| -l  | Путь к файлу логов  | Отключено | somefolder/app.log |
| -t  | Таймаут операции (сек)  | 30 | -t 20 |
| -w  | Количество воркеров  | 1 | -w 5 |
### Примеры использования
./mod-updater -l app.log -t 5 -w 10 https://github.com/Oceanic-Oracle/go-mod-updater
## Тесты
Тесты находятся располагаются [тут](internal/infra/checker/checker_test.go) и [тут](internal/infra/git/git_test.go) \
Запуск:
```bash
make test
```

## Линтер
В проекте используется `golangci-lint` для статического анализа кода. \
Конфигурация: [.golangci.yml](.golangci.yml).\
Использовать можно через: [lint.go](tools/lint.go) \
Запуск:
```bash
make lint
```
