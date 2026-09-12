// example/main.go — демонстрация использования пакета ghconfig.
// Воспроизводит РЕАЛЬНЫЙ littlefs_image/config.json этого проекта — то
// же самое содержимое, что используется в build_test.go для золотого
// теста против настоящего checksum устройства (см. ghconfig/build_test.go).
//
// Запуск: go run ./example > /tmp/out.json
package main

import (
	"fmt"
	"os"

	"ghconfig/ghconfig"
)

func buildRealDeviceConfig() *ghconfig.Config {
	db02 := 0.2
	db10 := 1.0

	return &ghconfig.Config{
		SchemaVersion: 1,
		ControlCycle:  ghconfig.ControlCycle{PeriodMs: 100},
		FailSafe:      ghconfig.FailSafe{ScadaLinkTimeoutMs: 900000},
		ModbusTCP:     ghconfig.ModbusTCP{Port: 502, MaxConnections: 4},
		MQTT: ghconfig.MQTT{
			BrokerHost: "lab.note", BrokerPort: 1883, ClientID: "greenhouse-controller-1",
			Username: nil, Password: nil, TopicPrefix: "greenhouse/controller1",
			MinPublishIntervalMs: 1000, KeepaliveSec: 60, ReconnectBackoffMs: 5000,
		},
		RS485Bus: ghconfig.RS485Bus{
			UartPort: "UART2", DeRePin: 4, RxPin: 16, TxPin: 17,
			BaudRate: 9600, Parity: "N", StopBits: 1,
		},
		RTC: ghconfig.RTC{
			Driver: "i2c_ds3231", I2CBus: "I2C0", SdaPin: 21, SclPin: 22, I2CAddress: 104,
		},
		RTUDevices: []ghconfig.RTUDevice{
			{ID: "rtu1", SlaveAddress: 1, PollIntervalMs: 1000, TimeoutMs: 200, RetryCount: 3},
			{ID: "rtu2", SlaveAddress: 2, PollIntervalMs: 1000, TimeoutMs: 200, RetryCount: 3},
		},
		Points: []ghconfig.Point{
			{
				LogicalID: "sensor1.temperature", Type: "float32", Persistent: false,
				Deadband:          &db02,
				Source:            ghconfig.NewModbusRTUSource("rtu1", 4, 1, 0.1, true),
				ModbusTCPRegister: &ghconfig.ModbusTCPRegister{Type: ghconfig.RegInput, Address: 30001},
				MqttTopic:         "points/sensor1.temperature",
			},
			{
				LogicalID: "sensor1.humidity", Type: "float32", Persistent: false,
				Deadband:          &db10,
				Source:            ghconfig.NewModbusRTUSource("rtu1", 4, 2, 0.1, false),
				ModbusTCPRegister: &ghconfig.ModbusTCPRegister{Type: ghconfig.RegInput, Address: 30002},
				MqttTopic:         "points/sensor1.humidity",
			},
			{
				LogicalID: "sensor2.temperature", Type: "float32", Persistent: false,
				Deadband:          &db02,
				Source:            ghconfig.NewModbusRTUSource("rtu2", 4, 1, 0.1, true),
				ModbusTCPRegister: &ghconfig.ModbusTCPRegister{Type: ghconfig.RegInput, Address: 30003},
				MqttTopic:         "points/sensor2.temperature",
			},
			{
				LogicalID: "sensor2.humidity", Type: "float32", Persistent: false,
				Deadband:          &db10,
				Source:            ghconfig.NewModbusRTUSource("rtu2", 4, 2, 0.1, false),
				ModbusTCPRegister: &ghconfig.ModbusTCPRegister{Type: ghconfig.RegInput, Address: 30004},
				MqttTopic:         "points/sensor2.humidity",
			},
			{
				LogicalID: "relay.channel1", Type: "bool", Persistent: true,
				Source:            ghconfig.NewLocalGPIOSource(26, false),
				ModbusTCPRegister: &ghconfig.ModbusTCPRegister{Type: ghconfig.RegCoil, Address: 1},
				MqttTopic:         "points/relay.channel1",
				FailSafePolicy:    ghconfig.FailSafeSafeValue,
				FailSafeValue:     false,
			},
			{
				LogicalID: "relay.channel2", Type: "bool", Persistent: true,
				Source:            ghconfig.NewLocalGPIOSource(27, false),
				ModbusTCPRegister: &ghconfig.ModbusTCPRegister{Type: ghconfig.RegCoil, Address: 2},
				MqttTopic:         "points/relay.channel2",
				FailSafePolicy:    ghconfig.FailSafeSafeValue,
				FailSafeValue:     false,
			},
			{
				LogicalID: "relay.channel3", Type: "bool", Persistent: true,
				Source:            ghconfig.NewLocalGPIOSource(32, false),
				ModbusTCPRegister: &ghconfig.ModbusTCPRegister{Type: ghconfig.RegCoil, Address: 3},
				MqttTopic:         "points/relay.channel3",
				FailSafePolicy:    ghconfig.FailSafeSafeValue,
				FailSafeValue:     false,
			},
			{
				LogicalID: "relay.channel4", Type: "bool", Persistent: true,
				Source:            ghconfig.NewLocalGPIOSource(33, false),
				ModbusTCPRegister: &ghconfig.ModbusTCPRegister{Type: ghconfig.RegCoil, Address: 4},
				MqttTopic:         "points/relay.channel4",
				FailSafePolicy:    ghconfig.FailSafeSafeValue,
				FailSafeValue:     false,
			},
		},
	}
}

func main() {
	cfg := buildRealDeviceConfig()

	out, err := ghconfig.BuildConfig(cfg)
	if err != nil {
		fmt.Fprintf(os.Stderr, "BuildConfig: %v\n", err)
		os.Exit(1)
	}

	// В реальном использовании здесь вызов MQTT-клиента, например:
	//   client.Publish("greenhouse/controller1/config/set", 1, false, out)
	// (см. eclipse/paho.mqtt.golang или любой другой MQTT-клиент — этот
	// пакет намеренно не тянет зависимость на конкретную библиотеку).
	fmt.Println(string(out))
}
