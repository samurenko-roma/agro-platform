// example_with_rules/main.go — демонстрация Rule Engine (06) и
// Scheduler (07) в пакете ghconfig: пара правил с гистерезисом +
// COPY-действие + оба типа расписаний, тот же набор, что в
// config_demo_full.json из предыдущей сессии.
package main

import (
	"fmt"
	"os"

	"ghconfig/ghconfig"
)

func main() {
	hyst := 1.0
	overrideMs := 300000
	intervalMs := 3600000
	onDurationMs := 300000  // 5 минут
	offDurationMs := 900000 // 15 минут

	cfg := &ghconfig.Config{
		SchemaVersion: 1,
		ControlCycle:  ghconfig.ControlCycle{PeriodMs: 100},
		FailSafe:      ghconfig.FailSafe{ScadaLinkTimeoutMs: 900000},
		ModbusTCP:     ghconfig.ModbusTCP{Port: 502, MaxConnections: 4},
		MQTT: ghconfig.MQTT{
			BrokerHost: "lab.note", BrokerPort: 1883, ClientID: "greenhouse-controller-1",
			TopicPrefix: "greenhouse/controller1", MinPublishIntervalMs: 1000,
			KeepaliveSec: 60, ReconnectBackoffMs: 5000,
		},
		RS485Bus: ghconfig.RS485Bus{UartPort: "UART2", DeRePin: 4, RxPin: 16, TxPin: 17, BaudRate: 9600, Parity: "N", StopBits: 1},
		RTC:      ghconfig.RTC{Driver: "i2c_ds3231", I2CBus: "I2C0", SdaPin: 21, SclPin: 22, I2CAddress: 104},
		RTUDevices: []ghconfig.RTUDevice{
			{ID: "rtu1", SlaveAddress: 1, PollIntervalMs: 1000, TimeoutMs: 200, RetryCount: 3},
		},
		Points: []ghconfig.Point{
			// sensor1.temperature — как на реальном устройстве: Modbus RTU,
			// не local_gpio (в предыдущей версии этого примера тут по
			// ошибке был local_gpio — датчики температуры/влажности на
			// этом проекте физически висят на RS485, GPIO у них нет).
			{LogicalID: "sensor1.temperature", Type: "float32", Source: ghconfig.NewModbusRTUSource("rtu1", 4, 1, 0.1, true)},
			{LogicalID: "relay.channel1", Type: "bool", Source: ghconfig.NewLocalGPIOSource(26, false)},
			{LogicalID: "relay.channel2", Type: "bool", Source: ghconfig.NewLocalGPIOSource(27, false)},
			{LogicalID: "relay.channel3", Type: "bool", Source: ghconfig.NewLocalGPIOSource(32, false)},
			{LogicalID: "relay.channel4", Type: "bool", Source: ghconfig.NewLocalGPIOSource(33, false)},
			// irrigation.pump — отдельная демо-точка специально под CYCLE
			// ниже (все 4 реле уже заняты другими примерами выше).
			{LogicalID: "irrigation.pump", Type: "bool", Source: ghconfig.NewLocalGPIOSource(15, true)},
		},
		Rules: []ghconfig.Rule{
			{
				ID: 1, Enabled: true, Priority: 10,
				Condition:         ghconfig.Condition{Left: "sensor1.temperature", Operator: ghconfig.OpGT, Right: ghconfig.RightConstant(28), Hysteresis: &hyst},
				Action:            ghconfig.Action{Target: "relay.channel1", Value: ghconfig.ActionConstant(true)},
				OverrideTimeoutMs: &overrideMs,
			},
			{
				ID: 2, Enabled: true, Priority: 20,
				Condition:         ghconfig.Condition{Left: "sensor1.temperature", Operator: ghconfig.OpLT, Right: ghconfig.RightConstant(25), Hysteresis: &hyst},
				Action:            ghconfig.Action{Target: "relay.channel1", Value: ghconfig.ActionConstant(false)},
				OverrideTimeoutMs: &overrideMs,
			},
			{
				ID: 3, Enabled: true, Priority: 30,
				Condition: ghconfig.Condition{Left: "sensor1.temperature", Operator: ghconfig.OpGTE, Right: ghconfig.RightConstant(-1000)},
				Action:    ghconfig.Action{Target: "relay.channel2", Value: ghconfig.ActionFrom("relay.channel1")},
			},
		},
		Schedules: []ghconfig.Schedule{
			{
				ID: 1, Enabled: true, Type: ghconfig.ScheduleDailyTimeRange,
				StartTime: "06:00", EndTime: "22:00",
				Action:            ghconfig.Action{Target: "relay.channel3", Value: ghconfig.ActionConstant(true)},
				OverrideTimeoutMs: &overrideMs,
			},
			{
				ID: 2, Enabled: true, Type: ghconfig.ScheduleInterval,
				IntervalMs: &intervalMs,
				Action:     ghconfig.Action{Target: "relay.channel4", Value: ghconfig.ActionConstant(true)},
			},
			{
				// CYCLE — полив: 5 минут включено, 15 минут выключено,
				// повторять. Стартует сразу с ON (см. ghconfig/types.go,
				// комментарий у ScheduleCycle).
				ID: 3, Enabled: true, Type: ghconfig.ScheduleCycle,
				OnDurationMs: &onDurationMs, OffDurationMs: &offDurationMs,
				Action:            ghconfig.Action{Target: "irrigation.pump", Value: ghconfig.ActionConstant(true)},
				OverrideTimeoutMs: &overrideMs,
			},
		},
	}

	out, err := ghconfig.BuildConfig(cfg)
	if err != nil {
		fmt.Fprintf(os.Stderr, "BuildConfig: %v\n", err)
		os.Exit(1)
	}
	fmt.Println(string(out))
}
