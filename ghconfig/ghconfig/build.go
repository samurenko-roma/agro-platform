package ghconfig

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
)

// marshalCompact сериализует v в компактный JSON (без отступов, без
// завершающего перевода строки) С ОТКЛЮЧЁННЫМ HTML-экранированием.
//
// ПОЧЕМУ отключено HTML-экранирование — это принципиально, не
// стилистика: encoding/json ПО УМОЛЧАНИЮ заменяет '<', '>', '&' на
// \u003c/\u003e/\u0026 (защита от XSS при вставке JSON в HTML — здесь
// не нужна и вредна). cJSON на стороне ESP32 НЕ делает HTML-
// экранирование вообще — если бы мы оставили дефолтное поведение
// encoding/json, checksum, посчитанный ЗДЕСЬ (над экранированным
// текстом), разошёлся бы с тем, что посчитает ESP32 после
// parse->re-serialize (см. gh_config_compute_checksum() в
// config_model.c — она работает с ТЕКСТОМ ПОСЛЕ cJSON_PrintUnformatted,
// который никогда не создаёт \u003c-подобных escape-последовательностей
// для этих трёх символов).
func marshalCompact(v interface{}) ([]byte, error) {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(v); err != nil {
		return nil, err
	}
	// json.Encoder.Encode добавляет '\n' в конце — убираем, канонический
	// текст не должен его содержать (cJSON_PrintUnformatted тоже не
	// добавляет).
	return bytes.TrimRight(buf.Bytes(), "\n"), nil
}

// ComputeChecksum — тот же алгоритм, что gh_config_compute_checksum()
// в config_model.c: SHA-256 над байтами, префикс "sha256:", hex в
// нижнем регистре. canonicalJSON должен НЕ содержать поле "checksum"
// (см. BuildConfig — вызывающий код сам гарантирует это порядком
// вызовов, эта функция ничего не проверяет и не вырезает).
func ComputeChecksum(canonicalJSON []byte) string {
	sum := sha256.Sum256(canonicalJSON)
	return "sha256:" + hex.EncodeToString(sum[:])
}

// BuildConfig сериализует cfg, считает checksum над этой же
// сериализацией и возвращает финальный JSON с полем "checksum" —
// готовый к публикации как есть в MQTT-топик "<prefix>/config/set"
// (см. mqtt_adapter.c, handle_config_set()).
//
// КРИТИЧНО для корректности: checksum вычисляется НАД ТЕМИ ЖЕ САМЫМИ
// байтами, что попадают в результат (не пересобирается заново из cfg
// во второй раз) — это гарантирует, что "то, что хэшировали" и "то, что
// отправили" совпадают побайтово по построению, а не полагается на то,
// что два отдельных вызова marshalCompact(cfg) дадут одинаковый
// результат (они бы дали, encoding/json детерминирован для одного и
// того же значения — но зависеть от этого явно не нужно, когда можно
// просто не пересобирать).
func BuildConfig(cfg *Config) ([]byte, error) {
	body, err := marshalCompact(cfg)
	if err != nil {
		return nil, fmt.Errorf("marshal config: %w", err)
	}
	if len(body) == 0 || body[0] != '{' {
		return nil, fmt.Errorf("unexpected marshal output (не начинается с '{'): %q", body)
	}

	checksum := ComputeChecksum(body)

	// Вставляем "checksum" как первое поле верхнеуровневого объекта —
	// просто склейка байт, не повторный Marshal (см. комментарий выше).
	out := make([]byte, 0, len(body)+len(checksum)+16)
	out = append(out, []byte(`{"checksum":"`)...)
	out = append(out, []byte(checksum)...)
	out = append(out, []byte(`",`)...)
	out = append(out, body[1:]...) // пропускаем оригинальную '{'
	return out, nil
}
