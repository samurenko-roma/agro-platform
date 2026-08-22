# ghconfig

Go-пакет для сборки `config.json` под Greenhouse Controller (ESP32) с
корректным `checksum`, готового к публикации в MQTT-топик
`<prefix>/config/set` (см. `components/transport/src/mqtt_adapter.c`,
`handle_config_set()` в основном проекте).

## Почему это не тривиально

ESP32 считает `checksum` **не над текстом, который вы отправите**, а
над канонической формой, в которую его пересобирает `cJSON` уже ПОСЛЕ
парсинга (см. `gh_config_compute_checksum()` в `config_model.c`).
Наивная реализация — просто посчитать SHA-256 над своим JSON — работает
не всегда: другой порядок ключей, другое форматирование чисел,
HTML-экранирование `encoding/json` по умолчанию (`<`,`>`,`&` →
`\u003c` и т.п., которого cJSON никогда не делает) — и checksum
разойдётся, а прошивка будет молча отклонять каждый конфиг с
confusing-ошибкой на удалённом устройстве.

Этот пакет решает это не приблизительно, а проверяемо:

- `SetEscapeHTML(false)` — отключает единственное известное
  систематическое расхождение между `encoding/json` и `cJSON`.
- Все kind-специфичные поля (`Source` — `modbus_rtu` vs `local_gpio`)
  реализованы через указатели, а не `omitempty` на обычных типах —
  иначе поля одного `kind` "протекали" бы в JSON другого, либо терялись
  легитимные нулевые значения (`register: 0`, `gpio_pin: 0`).
- **`ghconfig/build_test.go`, `TestGoldenRealDeviceConfig`** —
  воспроизводит РЕАЛЬНЫЙ `littlefs_image/config.json` основного проекта
  и сверяет получившийся checksum с тем, что посчитал настоящий C-код
  (`gh_config_compute_checksum()`) на этом же файле. Совпадает байт в
  байт — это не теоретическое рассуждение, а измеренный факт.
- Вывод пакета дополнительно прогонен через настоящую `gh_config_load()`
  (собранную из актуального `components/core/src/config_model.c`) —
  и для валидного конфига (`example/`, `example_with_rules/`), и для
  намеренно испорченного (несуществующая ссылка в правиле) — оба раза
  результат совпал с ожидаемым (`GH_CFG_OK` / `GH_CFG_ERR_BAD_REFERENCE`).

## Установка

```
go get <путь до этого модуля, если опубликуете в свой VCS>
```
Или просто скопируйте папку `ghconfig/` к себе в проект — зависимостей
кроме стандартной библиотеки нет.

## Использование

```go
import "ghconfig/ghconfig"

deadband := 0.2
cfg := &ghconfig.Config{
    SchemaVersion: 1,
    ControlCycle:  ghconfig.ControlCycle{PeriodMs: 100},
    FailSafe:      ghconfig.FailSafe{ScadaLinkTimeoutMs: 900000},
    ModbusTCP:     ghconfig.ModbusTCP{Port: 502, MaxConnections: 4},
    MQTT: ghconfig.MQTT{
        BrokerHost: "lab.note", BrokerPort: 1883, ClientID: "greenhouse-controller-1",
        TopicPrefix: "greenhouse/controller1",
        MinPublishIntervalMs: 1000, KeepaliveSec: 60, ReconnectBackoffMs: 5000,
    },
    RS485Bus: ghconfig.RS485Bus{UartPort: "UART2", DeRePin: 4, RxPin: 16, TxPin: 17, BaudRate: 9600, Parity: "N", StopBits: 1},
    RTC:      ghconfig.RTC{Driver: "i2c_ds3231", I2CBus: "I2C0", SdaPin: 21, SclPin: 22, I2CAddress: 104},
    Points: []ghconfig.Point{
        {
            LogicalID: "sensor1.temperature", Type: "float32", Deadband: &deadband,
            Source: ghconfig.NewModbusRTUSource("rtu1", 4, 1, 0.1, true),
        },
        {
            LogicalID: "relay.channel1", Type: "bool",
            Source: ghconfig.NewLocalGPIOSource(26, true),
            FailSafePolicy: ghconfig.FailSafeSafeValue, FailSafeValue: false,
        },
    },
}

out, err := ghconfig.BuildConfig(cfg)
if err != nil { /* ... */ }

// out — []byte, готовый как есть к публикации:
client.Publish("greenhouse/controller1/config/set", 1, false, out)
```

### Публикация через MQTT (пример с paho)

Пакет намеренно НЕ тянет зависимость на конкретный MQTT-клиент — вот
как подключить самый распространённый (`eclipse/paho.mqtt.golang`,
нужно `go get github.com/eclipse/paho.mqtt.golang` отдельно):

```go
import (
    mqtt "github.com/eclipse/paho.mqtt.golang"
)

func publishConfig(broker, topicPrefix string, cfg *ghconfig.Config) error {
    out, err := ghconfig.BuildConfig(cfg)
    if err != nil {
        return fmt.Errorf("build config: %w", err)
    }

    opts := mqtt.NewClientOptions().AddBroker(broker)
    client := mqtt.NewClient(opts)
    if token := client.Connect(); token.Wait() && token.Error() != nil {
        return token.Error()
    }
    defer client.Disconnect(250)

    token := client.Publish(topicPrefix+"/config/set", 1, false, out)
    token.Wait()
    return token.Error()
}
```

Помните: устройство само перезагружается через ~2с после успешного
`config/set` (см. `mqtt_adapter.c` в основном проекте) — новой ручной
перезагрузки не требуется, но и мгновенного "hot apply" тоже нет.

## Правила (Rule Engine, 06) и расписания (Scheduler, 07)

```go
hyst := 1.0
overrideMs := 300000

cfg.Rules = []ghconfig.Rule{
    {
        ID: 1, Enabled: true, Priority: 10,
        Condition: ghconfig.Condition{
            Left: "sensor1.temperature", Operator: ghconfig.OpGT,
            Right: ghconfig.RightConstant(28), Hysteresis: &hyst,
        },
        Action:            ghconfig.Action{Target: "relay.channel1", Value: ghconfig.ActionConstant(true)},
        OverrideTimeoutMs: &overrideMs,
    },
}

intervalMs := 3600000
cfg.Schedules = []ghconfig.Schedule{
    {
        ID: 2, Enabled: true, Type: ghconfig.ScheduleInterval,
        IntervalMs: &intervalMs,
        Action:     ghconfig.Action{Target: "relay.channel4", Value: ghconfig.ActionConstant(true)},
    },
}

// CYCLE — duty cycle по uptime (RTC не нужен): "N мс включено / M мс
// выключено", повторять. Стартует сразу с ON. Пример: полив 5 минут
// включён, 15 минут выключен.
onDurationMs := 300000
offDurationMs := 900000
cfg.Schedules = append(cfg.Schedules, ghconfig.Schedule{
    ID: 3, Enabled: true, Type: ghconfig.ScheduleCycle,
    OnDurationMs: &onDurationMs, OffDurationMs: &offDurationMs,
    Action: ghconfig.Action{Target: "irrigation.pump", Value: ghconfig.ActionConstant(true)},
})
```

Полный пример со связкой Rule Engine + Scheduler (термостат с
гистерезисом, COPY-действие, все три типа расписания — включая CYCLE
для полива) — см. `example_with_rules/main.go`.

## Запуск тестов / примеров

```
go test ./...                    # золотой тест + внутренние проверки
go run ./example                 # печатает воспроизведённый реальный config.json
go run ./example_with_rules      # печатает конфиг с правилами/расписаниями
```

## Известные ограничения

- `FailSafeValue` — `interface{}`, тип значения ДОЛЖЕН соответствовать
  `Type` этой же точки (`bool`/`float64`/`int`) — пакет это не проверяет
  на своей стороне, только устройство при валидации (`gh_config_load()`
  вернёт `GH_CFG_ERR_BAD_VALUE`, если типы не совпали).
- `StartTime`/`EndTime` в `Schedule` — строго формат `"HH:MM"` (5
  символов), `"6:00"` будет отклонено устройством
  (`config_model.c`, `parse_hhmm()`).
- Полная гарантия совместимости checksum опирается на текущую версию
  `cJSON` (v1.7.18, см. `components/core/third_party/cjson` основного
  проекта) — если основной проект когда-нибудь обновит `cJSON`, стоит
  перепрогнать `TestGoldenRealDeviceConfig` против свежепосчитанного
  checksum на всякий случай (маловероятно, что изменит формат чисел, но
  дёшево перепроверить).
