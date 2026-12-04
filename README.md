# go-tools

## Installation

`go get -u github.com/INT-Game/go-tools`

## slog

`slog` uses Zap with synchronous writes and Lumberjack size-based file rotation.
`LogConfig` supports JSON, YAML and mapstructure with the same field names:

```yaml
log:
  name: connector
  level: -1
  dir: "./logs"
  console: true
  file: false
  rotate:
    max_size: 200
    max_age: 7
    max_backups: 20
```

`file: false` disables file output and does not create the log directory.
Set it to `true` to write `debug.log`, `output.log` (info/warn), and `error.log`.
The configured minimum level applies to console and file output.
Rotation occurs when each file exceeds `max_size` MB. Backup retention is limited
by `max_age` days and `max_backups` files for each log stream. Call `slog.Close()`
after logging goroutines have stopped to synchronize and close the writers.
