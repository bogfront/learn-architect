# Project_template

Это шаблон для решения проектной работы. Структура этого файла повторяет структуру заданий. Заполняйте его по мере работы над решением.

# Задание 1. Анализ и планирование

<aside>

Чтобы составить документ с описанием текущей архитектуры приложения, можно часть информации взять из описания компании и условия задания. Это нормально.

</aside>

### 1. Описание функциональности монолитного приложения

**Управление отоплением:**

- Пользователи могут удалённо включать и выключать отопление через веб-интерфейс.
- Система поддерживает отправку команд на реле отопления в доме пользователя.
- Подключение нового дома выполняется только через специалиста, self-service отсутствует.

**Мониторинг температуры:**

- Пользователи могут просматривать текущую температуру в доме.
- Система получает данные с датчиков по синхронному запросу из серверного приложения.
- Данные отображаются в веб-интерфейсе и хранятся в PostgreSQL.

### 2. Анализ архитектуры монолитного приложения

- Язык программирования: Go.
- База данных: PostgreSQL.
- Архитектура: монолитная. В одном приложении объединены API, бизнес-логика, интеграция с датчиками и доступ к БД.
- Взаимодействие: синхронное, запросы обрабатываются последовательно.
- Масштабируемость: ограничена, невозможно независимо масштабировать отдельные бизнес-функции.
- Развёртывание: обновление требует релиза и перезапуска всего приложения.

### 3. Определение доменов и границы контекстов

Для целевой системы выделены следующие домены и контексты:

- Управление идентификацией и доступом (Identity & Access): учётные записи, роли, авторизация.
- Управление домами и устройствами (Home & Device Registry): дома, помещения, устройства, статусы подключения.
- Управление устройствами (Device Control): команды для отопления, света, ворот и других управляемых модулей.
- Телеметрия (Telemetry): сбор, хранение и предоставление метрик.
- Сценарии автоматизации (Automation/Scenarios): пользовательские правила и сценарии.
- Интеграция с партнёрскими устройствами (Partner Integration): адаптеры протоколов и слой для вендоров.

### **4. Проблемы монолитного решения**

- Сильная связанность модулей: изменение в одной части системы повышает риск регрессии в остальных частях.
- Отсутствует независимое масштабирование подсистем (например, телеметрии и управления устройствами).
- Единая точка отказа: деградация монолита влияет сразу на все функции.
- Релизы рискованные и долгие: для любого изменения нужен деплой всего приложения.
- Сложно добавлять новые типы устройств и интеграции с партнёрами без роста технического долга.
- Нет self-service подключения устройств пользователем, что ограничивает масштабирование бизнеса.

### 5. Визуализация контекста системы — диаграмма С4

Диаграмма контекста (C4, AS-IS): [docs/c4/task1-as-is-context.puml](docs/c4/task1-as-is-context.puml)

# Задание 2. Проектирование микросервисной архитектуры

В этом задании вам нужно предоставить только диаграммы в модели C4. Мы не просим вас отдельно описывать получившиеся микросервисы и то, как вы определили взаимодействия между компонентами To-Be системы. Если вы правильно подготовите диаграммы C4, они и так это покажут.

**Диаграмма контейнеров (Containers)**

- TO-BE контейнерная диаграмма: [docs/c4/task2-to-be-containers.puml](docs/c4/task2-to-be-containers.puml)

**Диаграмма компонентов (Components)**

- Device Control Service: [docs/c4/task2-components-device-control.puml](docs/c4/task2-components-device-control.puml)
- Telemetry Service: [docs/c4/task2-components-telemetry.puml](docs/c4/task2-components-telemetry.puml)
- Automation Service: [docs/c4/task2-components-automation.puml](docs/c4/task2-components-automation.puml)
- Partner Integration Service: [docs/c4/task2-components-partner-integration.puml](docs/c4/task2-components-partner-integration.puml)

**Диаграмма кода (Code)**

- Поток исполнения команды устройству: [docs/uml/task2-code-command-flow-sequence.puml](docs/uml/task2-code-command-flow-sequence.puml)
- Поток телеметрии и запуск автоматизации: [docs/uml/task2-code-telemetry-flow-sequence.puml](docs/uml/task2-code-telemetry-flow-sequence.puml)

# Задание 3. Разработка ER-диаграммы

ER-диаграмма: [docs/er/task3-er-diagram.puml](docs/er/task3-er-diagram.puml)

# Задание 4. Создание и документирование API

### 1. Тип API

Используется гибридный подход:

- REST API (OpenAPI) для синхронных операций, где нужен быстрый ответ: получение данных об устройствах, отправка команд, чтение телеметрии, создание сценариев.
- AsyncAPI для событийного обмена между микросервисами: телеметрия, постановка и завершение команд, срабатывание сценариев.

Объяснение:
- REST даёт простой и понятный контракт для UI/BFF и внутренних запросов request-response.
- AsyncAPI разгружает синхронные цепочки, повышает отказоустойчивость и позволяет масштабировать обработку событий независимо.

### 2. Документация API

Документация REST API (OpenAPI): [docs/api/openapi.yaml](docs/api/openapi.yaml)

Спроектированные REST endpoint'ы (MVP):
- `GET /v1/houses/{houseId}/devices`
- `GET /v1/devices/{deviceId}`
- `POST /v1/devices/{deviceId}/commands`
- `GET /v1/devices/{deviceId}/telemetry`
- `POST /v1/scenarios`

Документация событийного API (AsyncAPI): [docs/api/asyncapi.yaml](docs/api/asyncapi.yaml)

Спроектированные события:
- `telemetry.received`
- `device.command.requested`
- `device.command.executed`
- `scenario.triggered`

# Задание 5. Работа с docker и docker-compose

Перейдите в apps.

Там находится приложение-монолит для работы с датчиками температуры. В README.md описано как запустить решение.

Вам нужно:

1) сделать простое приложение temperature-api на любом удобном для вас языке программирования, которое при запросе /temperature?location= будет отдавать рандомное значение температуры.

Locations - название комнаты, sensorId - идентификатор названия комнаты

```
	// If no location is provided, use a default based on sensor ID
	if location == "" {
		switch sensorID {
		case "1":
			location = "Living Room"
		case "2":
			location = "Bedroom"
		case "3":
			location = "Kitchen"
		default:
			location = "Unknown"
		}
	}

	// If no sensor ID is provided, generate one based on location
	if sensorID == "" {
		switch location {
		case "Living Room":
			sensorID = "1"
		case "Bedroom":
			sensorID = "2"
		case "Kitchen":
			sensorID = "3"
		default:
			sensorID = "0"
		}
	}
```

2) Приложение следует упаковать в Docker и добавить в docker-compose. Порт по умолчанию должен быть 8081

3) Кроме того для smart_home приложения требуется база данных - добавьте в docker-compose файл настройки для запуска postgres с указанием скрипта инициализации ./smart_home/init.sql

Для проверки можно использовать Postman коллекцию smarthome-api.postman_collection.json и вызвать:

- Create Sensor
- Get All Sensors

Должно при каждом вызове отображаться разное значение температуры

Ревьюер будет проверять точно так же.

Реализация:
- Сервис `temperature-api` добавлен в [apps/temperature_api/main.go](apps/temperature_api/main.go) с endpoint'ами:
  - `GET /temperature?location=`
  - `GET /temperature/{sensorId}`
- Dockerfile для него: [apps/temperature_api/Dockerfile](apps/temperature_api/Dockerfile)
- `docker-compose` обновлён: [apps/docker-compose.yml](apps/docker-compose.yml)
  - добавлен сервис `temperature-api` (внутренний порт `8081`, внешний по умолчанию `8081`);
  - добавлен и настроен `postgres` с монтированием init-скрипта `./smart_home/init.sql`;
  - для `app` сохранён внутренний порт `8080` (внешний по умолчанию `8080`).


# **Задание 6. Разработка MVP**

Необходимо создать новые микросервисы и обеспечить их интеграции с существующим монолитом для плавного перехода к микросервисной архитектуре. 

### **Что нужно сделать**

1. Создайте новые микросервисы для управления телеметрией и устройствами (с простейшей логикой), которые будут интегрированы с существующим монолитным приложением. Каждый микросервис на своем ООП языке.
2. Обеспечьте взаимодействие между микросервисами и монолитом (при желании с помощью брокера сообщений), чтобы постепенно перенести функциональность из монолита в микросервисы. 

В результате у вас должны быть созданы Dockerfiles и docker-compose для запуска микросервисов. 

Реализация MVP:

- Создан микросервис телеметрии (Python, ООП):
  - [apps/telemetry_api/app.py](apps/telemetry_api/app.py)
  - [apps/telemetry_api/Dockerfile](apps/telemetry_api/Dockerfile)
  - Основные endpoint'ы:
    - `GET /health`
    - `GET /telemetry?location=...`
    - `GET /telemetry/{sensorId}`
    - `GET /telemetry/{sensorId}/history`

- Создан микросервис управления устройствами (Node.js, ООП):
  - [apps/device_control_api/server.js](apps/device_control_api/server.js)
  - [apps/device_control_api/Dockerfile](apps/device_control_api/Dockerfile)
  - Основные endpoint'ы:
    - `GET /health`
    - `GET /devices/{deviceId}/state`
    - `POST /devices/{deviceId}/commands`

- Монолит интегрирован с новыми микросервисами:
  - [apps/smart_home/main.go](apps/smart_home/main.go)
  - [apps/smart_home/handlers/sensors.go](apps/smart_home/handlers/sensors.go)
  - [apps/smart_home/services/temperature_service.go](apps/smart_home/services/temperature_service.go)
  - [apps/smart_home/services/device_control_service.go](apps/smart_home/services/device_control_service.go)
  - Изменения:
    - запрос температуры в монолите идёт через `telemetry-api`;
    - статус устройств в монолите читается из `device-control-api`.

- Docker Compose расширен для запуска всего MVP-ландшафта:
  - [apps/docker-compose.yml](apps/docker-compose.yml)
  - Добавлены сервисы:
    - `telemetry-api` (порт контейнера `8090`, внешний `${TELEMETRY_API_PORT:-8090}`)
    - `device-control-api` (порт контейнера `8091`, внешний `${DEVICE_CONTROL_API_PORT:-8091}`)
  - Монолит получает адреса через env:
    - `TELEMETRY_API_URL=http://telemetry-api:8090`
    - `DEVICE_CONTROL_API_URL=http://device-control-api:8091`
