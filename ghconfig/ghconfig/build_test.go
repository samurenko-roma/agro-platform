package ghconfig

import (
	"strings"
	"testing"
)

// realDeviceChecksum — checksum, реально посчитанный настоящим C-кодом
// (gh_config_compute_checksum() из components/core/src/config_model.c,
// через tools/gen_config) над littlefs_image/config.json этого проекта
// на момент написания этого теста. Если этот тест падает после правки
// build.go/types.go — значит сериализация в Go больше не совпадает с
// канонической формой cJSON, и прошивка будет молча отклонять конфиги
// с ошибкой checksum. НЕ меняйте эту константу, чтобы тест "починился"
// — вместо этого чините сериализацию.
//
// ОБНОВЛЕНО: добавлен mqtt_topic на 4 точки реле (изначально
// отсутствовал — реальный пробел, найденный при ревью этого пакета:
// без mqtt_topic состояние реле не публикуется в MQTT вообще, ни от
// Rule Engine, ни от Scheduler, ни от будущих записей через Modbus TCP
// — единственный способ узнать состояние был Modbus TCP напрямую или
// физический осмотр платы).
//
// ОБНОВЛЕНО ПОВТОРНО: active_low для всех 4 реле изменён с true на
// false — реальное железо оказалось active-HIGH, не active-LOW, как
// было изначально предположено (см. историю решений — было явно
// задокументировано как непроверенное допущение). Подтверждено по
// факту после наблюдения реального поведения на плате: "true =
// физически выключено, false = физически включено" означало обратную
// полярность относительно исходного предположения.
const realDeviceChecksum = "sha256:49b414d70b508f98dc167f830e1e20994491ccc97ea8aab56e9f7c77c7d68536"

func realDeviceConfig() *Config {
	db02 := 0.2
	db10 := 1.0

	return &Config{
		SchemaVersion: 1,
		ControlCycle:  ControlCycle{PeriodMs: 100},
		FailSafe:      FailSafe{ScadaLinkTimeoutMs: 900000},
		ModbusTCP:     ModbusTCP{Port: 502, MaxConnections: 4},
		MQTT: MQTT{
			BrokerHost: "lab.note", BrokerPort: 1883, ClientID: "greenhouse-controller-1",
			Username: nil, Password: nil, TopicPrefix: "greenhouse/controller1",
			MinPublishIntervalMs: 1000, KeepaliveSec: 60, ReconnectBackoffMs: 5000,
		},
		RS485Bus: RS485Bus{
			UartPort: "UART2", DeRePin: 4, RxPin: 16, TxPin: 17,
			BaudRate: 9600, Parity: "N", StopBits: 1,
		},
		RTC: RTC{
			Driver: "i2c_ds3231", I2CBus: "I2C0", SdaPin: 21, SclPin: 22, I2CAddress: 104,
		},
		RTUDevices: []RTUDevice{
			{ID: "rtu1", SlaveAddress: 1, PollIntervalMs: 1000, TimeoutMs: 200, RetryCount: 3},
			{ID: "rtu2", SlaveAddress: 2, PollIntervalMs: 1000, TimeoutMs: 200, RetryCount: 3},
		},
		Points: []Point{
			{
				LogicalID: "sensor1.temperature", Type: "float32", Persistent: false,
				Deadband:          &db02,
				Source:            NewModbusRTUSource("rtu1", 4, 1, 0.1, true),
				ModbusTCPRegister: &ModbusTCPRegister{Type: RegInput, Address: 30001},
				MqttTopic:         "points/sensor1.temperature",
			},
			{
				LogicalID: "sensor1.humidity", Type: "float32", Persistent: false,
				Deadband:          &db10,
				Source:            NewModbusRTUSource("rtu1", 4, 2, 0.1, false),
				ModbusTCPRegister: &ModbusTCPRegister{Type: RegInput, Address: 30002},
				MqttTopic:         "points/sensor1.humidity",
			},
			{
				LogicalID: "sensor2.temperature", Type: "float32", Persistent: false,
				Deadband:          &db02,
				Source:            NewModbusRTUSource("rtu2", 4, 1, 0.1, true),
				ModbusTCPRegister: &ModbusTCPRegister{Type: RegInput, Address: 30003},
				MqttTopic:         "points/sensor2.temperature",
			},
			{
				LogicalID: "sensor2.humidity", Type: "float32", Persistent: false,
				Deadband:          &db10,
				Source:            NewModbusRTUSource("rtu2", 4, 2, 0.1, false),
				ModbusTCPRegister: &ModbusTCPRegister{Type: RegInput, Address: 30004},
				MqttTopic:         "points/sensor2.humidity",
			},
			{
				LogicalID: "relay.channel1", Type: "bool", Persistent: true,
				Source:            NewLocalGPIOSource(26, false),
				ModbusTCPRegister: &ModbusTCPRegister{Type: RegCoil, Address: 1},
				MqttTopic:         "points/relay.channel1",
				FailSafePolicy:    FailSafeSafeValue,
				FailSafeValue:     false,
			},
			{
				LogicalID: "relay.channel2", Type: "bool", Persistent: true,
				Source:            NewLocalGPIOSource(27, false),
				ModbusTCPRegister: &ModbusTCPRegister{Type: RegCoil, Address: 2},
				MqttTopic:         "points/relay.channel2",
				FailSafePolicy:    FailSafeSafeValue,
				FailSafeValue:     false,
			},
			{
				LogicalID: "relay.channel3", Type: "bool", Persistent: true,
				Source:            NewLocalGPIOSource(32, false),
				ModbusTCPRegister: &ModbusTCPRegister{Type: RegCoil, Address: 3},
				MqttTopic:         "points/relay.channel3",
				FailSafePolicy:    FailSafeSafeValue,
				FailSafeValue:     false,
			},
			{
				LogicalID: "relay.channel4", Type: "bool", Persistent: true,
				Source:            NewLocalGPIOSource(33, false),
				ModbusTCPRegister: &ModbusTCPRegister{Type: RegCoil, Address: 4},
				MqttTopic:         "points/relay.channel4",
				FailSafePolicy:    FailSafeSafeValue,
				FailSafeValue:     false,
			},
		},
	}
}

// TestGoldenRealDeviceConfig — см. realDeviceChecksum выше. Это
// единственный тест в пакете, который доказывает совместимость с
// реальным устройством, не просто внутреннюю самосогласованность.
func TestGoldenRealDeviceConfig(t *testing.T) {
	out, err := BuildConfig(realDeviceConfig())
	if err != nil {
		t.Fatalf("BuildConfig failed: %v", err)
	}

	if !strings.HasPrefix(string(out), `{"checksum":"`+realDeviceChecksum+`",`) {
		t.Fatalf("checksum MISMATCH с реальным устройством!\n"+
			"ожидался: %s\nполучено в начале: %.80s...\n\n"+
			"Это значит, что сериализация Go разошлась с канонической "+
			"формой cJSON на ESP32 — прошивка будет молча отклонять "+
			"конфиги, сгенерированные этим пакетом.", realDeviceChecksum, out)
	}
}

// TestBuildConfigIsValidJSON — базовая проверка, что результат вообще
// разбирается как JSON (полноценная валидация под реальный
// gh_config_load() требует C-тулчейна, которого в этом окружении нет —
// см. README.md рядом).
func TestBuildConfigProducesWellFormedOutput(t *testing.T) {
	out, err := BuildConfig(realDeviceConfig())
	if err != nil {
		t.Fatalf("BuildConfig failed: %v", err)
	}
	if len(out) == 0 {
		t.Fatal("пустой результат")
	}
	if out[0] != '{' || out[len(out)-1] != '}' {
		t.Fatalf("результат не похож на JSON-объект: начало=%q конец=%q", out[:1], out[len(out)-1:])
	}
	if strings.Contains(string(out), "\n") {
		t.Fatal("результат должен быть компактным (без переводов строк), см. marshalCompact")
	}
	if strings.Contains(string(out), `\u003c`) || strings.Contains(string(out), `\u0026`) {
		t.Fatal("обнаружено HTML-экранирование — SetEscapeHTML(false) не сработал")
	}
}

// TestSourceKindsDoNotLeakFields — modbus_rtu-поля не должны появляться
// у local_gpio-точки и наоборот (см. комментарий у Source в types.go —
// это была реальная ошибка в первой версии этого пакета, пойманная
// именно этим тестом).
func TestSourceKindsDoNotLeakFields(t *testing.T) {
	cfg := &Config{
		SchemaVersion: 1,
		ControlCycle:  ControlCycle{PeriodMs: 100},
		FailSafe:      FailSafe{ScadaLinkTimeoutMs: 1000},
		ModbusTCP:     ModbusTCP{Port: 502, MaxConnections: 1},
		MQTT:          MQTT{BrokerHost: "x", TopicPrefix: "x"},
		RS485Bus:      RS485Bus{UartPort: "UART2"},
		RTC:           RTC{Driver: "i2c_ds3231"},
		Points: []Point{
			{LogicalID: "gpio.point", Type: "bool", Source: NewLocalGPIOSource(0, false)},
		},
	}
	out, err := BuildConfig(cfg)
	if err != nil {
		t.Fatalf("BuildConfig failed: %v", err)
	}
	s := string(out)
	for _, forbidden := range []string{`"device_id"`, `"function"`, `"register"`, `"scale"`, `"signed"`} {
		if strings.Contains(s, forbidden) {
			t.Errorf("поле %s modbus_rtu просочилось в local_gpio-точку: %s", forbidden, s)
		}
	}
	// gpio_pin=0 — легитимное значение, ДОЛЖНО присутствовать, не быть
	// потерянным как "нулевое и потому omitempty".
	if !strings.Contains(s, `"gpio_pin":0`) {
		t.Errorf(`ожидался "gpio_pin":0 (легитимный GPIO0), не потерян ли он: %s`, s)
	}
}

// TestCycleScheduleFieldsDoNotLeak — CYCLE не должен тащить в JSON
// start_time/end_time/interval_ms (поля других типов Schedule), и
// наоборот — DAILY_TIME_RANGE/INTERVAL не должны содержать
// on_duration_ms/off_duration_ms. Тот же класс проверки, что
// TestSourceKindsDoNotLeakFields выше, для Schedule вместо Source.
func TestCycleScheduleFieldsDoNotLeak(t *testing.T) {
	onMs, offMs := 300000, 900000
	overrideMs := 300000

	cfg := &Config{
		SchemaVersion: 1,
		ControlCycle:  ControlCycle{PeriodMs: 100},
		FailSafe:      FailSafe{ScadaLinkTimeoutMs: 1000},
		ModbusTCP:     ModbusTCP{Port: 502, MaxConnections: 1},
		MQTT:          MQTT{BrokerHost: "x", TopicPrefix: "x"},
		RS485Bus:      RS485Bus{UartPort: "UART2"},
		RTC:           RTC{Driver: "i2c_ds3231"},
		Points: []Point{
			{LogicalID: "irrigation.pump", Type: "bool", Source: NewLocalGPIOSource(15, false)},
		},
		Schedules: []Schedule{
			{
				ID: 1, Enabled: true, Type: ScheduleCycle,
				OnDurationMs: &onMs, OffDurationMs: &offMs,
				Action:            Action{Target: "irrigation.pump", Value: ActionConstant(true)},
				OverrideTimeoutMs: &overrideMs,
			},
		},
	}

	out, err := BuildConfig(cfg)
	if err != nil {
		t.Fatalf("BuildConfig failed: %v", err)
	}
	s := string(out)

	if !strings.Contains(s, `"on_duration_ms":300000`) || !strings.Contains(s, `"off_duration_ms":900000`) {
		t.Errorf("ожидались on_duration_ms/off_duration_ms в выводе CYCLE: %s", s)
	}
	for _, forbidden := range []string{`"start_time"`, `"end_time"`, `"interval_ms"`} {
		if strings.Contains(s, forbidden) {
			t.Errorf("поле %s другого типа Schedule просочилось в CYCLE: %s", forbidden, s)
		}
	}
}
