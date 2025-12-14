# config

Библиотека для загрузки конфигурации в Go-приложениях.  

- Парсит файл конфига в структуру. Соответствие поля в файле-конфиге и в структуре определяется по названию поля в структуре
- Если значение вида `{ "env": "ENV_NAME }`, то считывает переменную `ENV_NAME` и подставляет ее значение вместо `{ "env": "ENV_NAME }`
- Лишние поля в YAML → ошибка.
- Отсутствуют обязательные (не pointer) поля → ошибка.
- Отсутствуют pointer-поля → допустимо (не ошибка).
## Пример использования

### config.yaml:

```yaml
Port: 8080
LogLevel: { "env": "LOG_LEVEL" }
Timeout: 5s
```

### sh:
```bash
export LOG_LEVEL=debug
```

### main.go:
```go
package main

import (
	"fmt"
	"log"
	"time"

	"github.com/rostislaved/cleanconfig"
)

type Config struct {
	Port     int
	LogLevel string
	Timeout  time.Duration
}

func main() {
	cfg, err := cleanconfig.ReadYaml[Config]("config.yaml")
	if err != nil {
		log.Fatalf("failed to load config: %v", err)
	}

	fmt.Printf("Loaded config: %+v\n", cfg)
}
```


### Результат:
```text
Loaded config: {Port:8080 LogLevel:debug Timeout:5s}
```

## Несколько источников (merge)

Чтение нескольких конфигов идёт в порядке Add(...): последние перекрывают первые.

```go
cfg, err := cleanconfig.NewReader[Cfg]().
    Add(yaml.Parser(), file.Provider("config.yaml")).
    Add(yaml.Parser(), file.Provider("config.development.yaml"), cleanconfig.AllowUnset(), cleanconfig.Enable(environment.IsDev())).
    Read()
```
`cleanconfig.AllowUnset()` необходим для «патч-конфигов», где присутствуют только поля для переопределения и намеренно отсутствуют обязательные поля из базового файла.


`cleanconfig.Enable(...)` - для условного подключение источника
