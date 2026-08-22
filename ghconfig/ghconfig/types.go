// Package ghconfig описывает config.json для Greenhouse Controller
// (см. components/core/include/config_model.h — эти структуры
// соответствуют gh_*_config_t 1:1) и умеет собирать финальный байт-слайс
// с checksum, готовый к публикации в MQTT-топик "<prefix>/config/set"
// (см. components/transport/src/mqtt_adapter.c, handle_config_set()).
//
// ВАЖНО про checksum (см. build.go — подробности там): ESP32 считает
// checksum НЕ над "сырым" текстом, который вы отправите, а над
// канонической формой, в которую cJSON пересобирает JSON ПОСЛЕ парсинга
// (см. gh_config_compute_checksum() в config_model.c). Поэтому нельзя
// просто посчитать SHA-256 над произвольно отформатированным JSON —
// нужно воспроизвести то же каноническое представление, которое
// произведёт cJSON на стороне ESP32. Корректность этого пакета
// ПРОВЕРЕНА эмпирически (см. build_test.go, TestGoldenRealDeviceConfig)
// — воспроизводит содержимое реального littlefs_image/config.json этого
// проекта и сверяет получившийся checksum с тем, что посчитал настоящий
// C-код (gh_config_compute_checksum) на этом самом файле. Совпадает
// байт в байт.
package ghconfig

// Config — корневой объект config.json (см. 03 Configuration Package).
type Config struct {
	SchemaVersion int          `json:"schema_version"`
	ControlCycle  ControlCycle `json:"control_cycle"`
	FailSafe      FailSafe     `json:"fail_safe"`
	ModbusTCP     ModbusTCP    `json:"modbus_tcp"`
	MQTT          MQTT         `json:"mqtt"`
	RS485Bus      RS485Bus     `json:"rs485_bus"`
	RTC           RTC          `json:"rtc"`
	RTUDevices    []RTUDevice  `json:"rtu_devices,omitempty"`
	Points        []Point      `json:"points"`
	Rules         []Rule       `json:"rules,omitempty"`
	Schedules     []Schedule   `json:"schedules,omitempty"`
}

type ControlCycle struct {
	PeriodMs int `json:"period_ms"`
}

type FailSafe struct {
	ScadaLinkTimeoutMs int `json:"scada_link_timeout_ms"`
}

type ModbusTCP struct {
	Port           int `json:"port"`
	MaxConnections int `json:"max_connections"`
}

// MQTT — Username/Password намеренно *string (не string), чтобы можно
// было явно отправить null (как в реальном config.json этого проекта),
// отличая "аутентификация не нужна" от "пустая строка как пароль".
type MQTT struct {
	BrokerHost           string  `json:"broker_host"`
	BrokerPort           int     `json:"broker_port"`
	ClientID             string  `json:"client_id"`
	Username             *string `json:"username"`
	Password             *string `json:"password"`
	TopicPrefix          string  `json:"topic_prefix"`
	MinPublishIntervalMs int     `json:"min_publish_interval_ms"`
	KeepaliveSec         int     `json:"keepalive_sec"`
	ReconnectBackoffMs   int     `json:"reconnect_backoff_ms"`
}

type RS485Bus struct {
	UartPort string `json:"uart_port"`
	DeRePin  int    `json:"de_re_pin"`
	RxPin    int    `json:"rx_pin"`
	TxPin    int    `json:"tx_pin"`
	BaudRate int    `json:"baud_rate"`
	Parity   string `json:"parity"`
	StopBits int    `json:"stop_bits"`
}

type RTC struct {
	Driver     string `json:"driver"`
	I2CBus     string `json:"i2c_bus"`
	SdaPin     int    `json:"sda_pin"`
	SclPin     int    `json:"scl_pin"`
	I2CAddress int    `json:"i2c_address"`
}

type RTUDevice struct {
	ID             string `json:"id"`
	SlaveAddress   int    `json:"slave_address"`
	PollIntervalMs int    `json:"poll_interval_ms"`
	TimeoutMs      int    `json:"timeout_ms"`
	RetryCount     int    `json:"retry_count"`
}

// Source — see config_model.c, parse_one_point(): форма зависит от
// Kind ("modbus_rtu" | "local_gpio"), но представлена одной плоской
// структурой (Go не умеет union-типы в JSON естественно). Все
// kind-специфичные поля — указатели: это единственный надёжный способ
// одновременно (а) не "протекать" полями modbus_rtu в точки local_gpio
// и наоборот (omitempty на НЕ-указателе только прячет НУЛЕВОЕ значение,
// но само поле всё равно есть в структуре и будет сериализовано, если
// не 0/false) и (б) не терять легитимные нулевые значения (register
// адрес 0 — валиден, gpio_pin 0 — валиден). Используйте конструкторы
// NewModbusRTUSource/NewLocalGPIOSource ниже, не создавайте Source
// напрямую.
type Source struct {
	Kind string `json:"kind"`

	// modbus_rtu
	DeviceID string   `json:"device_id,omitempty"`
	Function *int     `json:"function,omitempty"`
	Register *int     `json:"register,omitempty"`
	Scale    *float64 `json:"scale,omitempty"`
	Signed   *bool    `json:"signed,omitempty"`

	// local_gpio
	GpioPin   *int  `json:"gpio_pin,omitempty"`
	ActiveLow *bool `json:"active_low,omitempty"`
}

// NewModbusRTUSource — scale обязателен явно (дефолт на стороне ESP32
// — 1.0, НЕ 0.0, поэтому здесь нет "тихого" дефолта — если забудете
// передать реальный scale, получите буквально то, что передали).
func NewModbusRTUSource(deviceID string, function, register int, scale float64, signed bool) Source {
	return Source{
		Kind: "modbus_rtu", DeviceID: deviceID,
		Function: &function, Register: &register, Scale: &scale, Signed: &signed,
	}
}

func NewLocalGPIOSource(gpioPin int, activeLow bool) Source {
	return Source{Kind: "local_gpio", GpioPin: &gpioPin, ActiveLow: &activeLow}
}

// ModbusTCPRegType — см. gh_modbus_reg_type_t в config_model.h.
type ModbusTCPRegType string

const (
	RegCoil          ModbusTCPRegType = "coil"
	RegDiscreteInput ModbusTCPRegType = "discrete_input"
	RegHolding       ModbusTCPRegType = "holding"
	RegInput         ModbusTCPRegType = "input"
)

type ModbusTCPRegister struct {
	Type    ModbusTCPRegType `json:"type"`
	Address int              `json:"address"`
}

// FailSafePolicy — см. gh_failsafe_policy_t в config_model.h.
type FailSafePolicy string

const (
	FailSafeHoldLast        FailSafePolicy = "HOLD_LAST"
	FailSafeSafeValue       FailSafePolicy = "SAFE_VALUE"
	FailSafeContinueByRules FailSafePolicy = "CONTINUE_BY_RULES"
)

// Point — см. 03 Configuration Package, разд.2.
type Point struct {
	LogicalID  string `json:"logical_id"`
	Type       string `json:"type"` // "bool" | "int16" | "uint16" | "float32"
	Persistent bool   `json:"persistent"`
	// Deadband — *float64, не float64: присутствие поля само по себе
	// включает Deadband-фильтрацию в Runtime Model (см. 02, разд.5),
	// отсутствие != "0.0", это РАЗНОЕ поведение — omitempty на пустом
	// указателе корректно передаёт "поле отсутствует", в отличие от
	// float64 с нулевым значением, которое было бы неотличимо от "0.0".
	Deadband *float64 `json:"deadband,omitempty"`

	Source Source `json:"source"`

	ModbusTCPRegister *ModbusTCPRegister `json:"modbus_tcp_register,omitempty"`
	MqttTopic         string             `json:"mqtt_topic,omitempty"`

	FailSafePolicy FailSafePolicy `json:"fail_safe_policy,omitempty"`
	// FailSafeValue — interface{}, тип значения должен соответствовать
	// Type этой же точки (bool/float64/int) — как и на стороне ESP32
	// (см. config_model.c, parse_value_by_type()), это не проверяется
	// здесь на этапе сборки, только при валидации на самом устройстве.
	FailSafeValue interface{} `json:"fail_safe_value,omitempty"`
}

// ===================== Rule Engine (см. 06) =====================

type RuleOperator string

const (
	OpGT  RuleOperator = "GT"
	OpLT  RuleOperator = "LT"
	OpGTE RuleOperator = "GTE"
	OpLTE RuleOperator = "LTE"
	OpEQ  RuleOperator = "EQ"
	OpNEQ RuleOperator = "NEQ"
)

// RightVal — {"constant": ...} ИЛИ {"point": "..."} (см. 06, разд.2) —
// заполните ровно одно из полей, используйте RightConstant()/RightPoint().
type RightVal struct {
	Constant *float64 `json:"constant,omitempty"`
	Point    *string  `json:"point,omitempty"`
}

func RightConstant(v float64) RightVal     { return RightVal{Constant: &v} }
func RightPoint(logicalID string) RightVal { return RightVal{Point: &logicalID} }

type Condition struct {
	Left       string       `json:"left"`
	Operator   RuleOperator `json:"operator"`
	Right      RightVal     `json:"right"`
	Hysteresis *float64     `json:"hysteresis,omitempty"`
}

// ActionVal — {"constant": ...} ИЛИ {"from": "..."} (COPY, только для
// Rule; Schedule поддерживает только constant, см. 07, разд.3) —
// заполните ровно одно поле, используйте ActionConstant()/ActionFrom().
type ActionVal struct {
	Constant interface{} `json:"constant,omitempty"`
	From     *string     `json:"from,omitempty"`
}

func ActionConstant(v interface{}) ActionVal { return ActionVal{Constant: v} }
func ActionFrom(logicalID string) ActionVal  { return ActionVal{From: &logicalID} }

type Action struct {
	Target string    `json:"target"`
	Value  ActionVal `json:"value"`
}

// Rule — см. 06 Rule Engine, разд.2. OverrideTimeoutMs — *int, не int:
// отсутствие поля означает "используй дефолт 5 минут на стороне ESP32"
// (см. config_model.c, GH_CONFIG_DEFAULT_RULE_OVERRIDE_TIMEOUT_MS), это
// сознательно оставлено опциональным, в отличие от Source.Scale выше.
type Rule struct {
	ID                int       `json:"id"`
	Enabled           bool      `json:"enabled"`
	Priority          int       `json:"priority"`
	Condition         Condition `json:"condition"`
	Action            Action    `json:"action"`
	OverrideTimeoutMs *int      `json:"override_timeout_ms,omitempty"`
}

// ===================== Scheduler (см. 07) =====================

type ScheduleType string

const (
	ScheduleDailyTimeRange ScheduleType = "DAILY_TIME_RANGE"
	ScheduleInterval       ScheduleType = "INTERVAL"
	// ScheduleCycle — duty cycle по uptime (RTC не нужен, в отличие от
	// DAILY_TIME_RANGE): OnDurationMs держит action.value, затем
	// OffDurationMs держит логическое отрицание, повторять. Стартует
	// ВСЕГДА с ON-фазы сразу после регистрации (см. scheduler.c) —
	// только для target типа bool (та же оговорка, что у
	// DAILY_TIME_RANGE — "отрицание" float32-уставки не определено).
	ScheduleCycle ScheduleType = "CYCLE"
)

// Schedule — см. 07 Scheduler, разд.3. StartTime/EndTime — формат
// "HH:MM" (см. config_model.c, parse_hhmm() — строго 5 символов,
// "6:00" будет отклонено, нужно "06:00"), используются только при
// Type == ScheduleDailyTimeRange. IntervalMs — только при
// Type == ScheduleInterval. OnDurationMs/OffDurationMs — только при
// Type == ScheduleCycle (оба обязательны вместе, оба > 0).
type Schedule struct {
	ID                int          `json:"id"`
	Enabled           bool         `json:"enabled"`
	Type              ScheduleType `json:"type"`
	StartTime         string       `json:"start_time,omitempty"`
	EndTime           string       `json:"end_time,omitempty"`
	IntervalMs        *int         `json:"interval_ms,omitempty"`
	OnDurationMs      *int         `json:"on_duration_ms,omitempty"`
	OffDurationMs     *int         `json:"off_duration_ms,omitempty"`
	Action            Action       `json:"action"`
	OverrideTimeoutMs *int         `json:"override_timeout_ms,omitempty"`
}
