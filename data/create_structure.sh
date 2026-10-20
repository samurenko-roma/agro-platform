#!/usr/bin/env bash
set -eo pipefail

usage() {
    cat <<'EOF'
Usage: create_structure.sh <tree_file|-> [target_dir]

  <tree_file>  файл с деревом (формат утилиты tree)
  -            читать дерево из stdin
  target_dir   каталог, где создавать структуру (по умолчанию: .)
EOF
    exit 1
}

TREE_SRC="${1:-}"
TARGET_DIR="${2:-.}"

[[ -z "$TREE_SRC" ]] && usage

if [[ "$TREE_SRC" == "-" ]]; then
    mapfile -t LINES
else
    [[ -f "$TREE_SRC" ]] || { echo "Ошибка: файл '$TREE_SRC' не найден" >&2; exit 1; }
    mapfile -t LINES < "$TREE_SRC"
fi

mkdir -p "$TARGET_DIR"

# Стек уровней: массивы фиксированного размера с явным счётчиком
STACK_DEPTH=()
STACK_NAME=()
STACK_SIZE=0

# Отбрасывает элементы стека с depth >= заданного
pop_stack() {
    local cur_len=$1
    while (( STACK_SIZE > 0 )) && (( STACK_DEPTH[STACK_SIZE-1] >= cur_len )); do
        STACK_SIZE=$((STACK_SIZE - 1))
        STACK_DEPTH[$STACK_SIZE]=""
        STACK_NAME[$STACK_SIZE]=""
    done
}

# Собирает путь из стека + имя, результат в REPLY
join_path() {
    local name=$1
    local IFS=/
    local i
    local parts=()
    for (( i=0; i<STACK_SIZE; i++ )); do
        parts+=("${STACK_NAME[i]}")
    done
    parts+=("$name")
    REPLY="${parts[*]}"
}

create_file() {
    local path=$1
    local full="$TARGET_DIR/$path"
    mkdir -p "$(dirname "$full")"
    [[ -e "$full" ]] || : > "$full"
    echo "  file: $path"
}

create_dir() {
    local path=$1
    mkdir -p "$TARGET_DIR/$path"
    echo "  dir:  $path/"
}

for raw in "${LINES[@]}"; do
    [[ -z "${raw// /}" ]] && continue

    line=${raw//$'\u00a0'/ }

    if [[ "$line" =~ ^([│├└─\ ]+)(.*)$ ]]; then
        prefix="${BASH_REMATCH[1]}"
        name="${BASH_REMATCH[2]}"
    else
        prefix=""
        name="$line"
    fi

    name="${name%"${name##*[![:space:]]}"}"
    [[ -z "$name" ]] && continue

    # Корень дерева (без префикса) пропускаем
    if [[ -z "$prefix" ]]; then
        continue
    fi

    depth=${#prefix}
    pop_stack "$depth"

    if [[ "$name" == */ ]]; then
        # явный каталог
        dir_name="${name%/}"
        join_path "$dir_name"
        create_dir "$REPLY"
        STACK_DEPTH[$STACK_SIZE]="$depth"
        STACK_NAME[$STACK_SIZE]="$dir_name"
        STACK_SIZE=$((STACK_SIZE + 1))
    elif [[ "$name" == *.* && "$name" != *"/"* ]]; then
        # файл
        join_path "$name"
        create_file "$REPLY"
    else
        # каталог
        join_path "$name"
        create_dir "$REPLY"
        STACK_DEPTH[$STACK_SIZE]="$depth"
        STACK_NAME[$STACK_SIZE]="$name"
        STACK_SIZE=$((STACK_SIZE + 1))
    fi
done

echo
echo "Готово: структура создана в '$TARGET_DIR'"