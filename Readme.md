# GC & Memory Exporter (Go)

Утилита на Go для анализа памяти и GC: HTTP-сервер отдаёт метрики в формате Prometheus, позволяет менять GCPercent и содержит pprof.

## Запуск

```bash
go run ./cmd/gc-mem-exporter
````

После запуска сервер слушает `:8080`.

## Endpoints

* `GET /metrics` — метрики Prometheus
* `GET /config/gc` — текущее значение `GCPercent`
* `POST /config/gc?percent=50` — установить `GCPercent` (использует `debug.SetGCPercent`)
* `GET /debug/pprof/` — pprof (профилирование)

## Примеры запросов

Метрики:

```bash
curl -s http://localhost:8080/metrics | head -n 50
```

GCPercent:

```bash
curl -s http://localhost:8080/config/gc
curl -s -X POST "http://localhost:8080/config/gc?percent=50"
```

pprof:

```bash
curl -s http://localhost:8080/debug/pprof/ | head
go tool pprof -http=:0 http://localhost:8080/debug/pprof/heap
go tool pprof -http=:0 "http://localhost:8080/debug/pprof/profile?seconds=10"
```

## Экспортируемые метрики

- `runtime_mallocs_total` — количество аллокаций heap-объектов с момента старта (MemStats.Mallocs)
- `runtime_frees_total` — количество освобождений heap-объектов с момента старта (MemStats.Frees)

- `runtime_memory_alloc_bytes` — используемая память (текущие живые аллокации) в байтах (MemStats.Alloc)

- `runtime_gc_cycles_total` — количество завершённых циклов сборщика мусора с момента старта (MemStats.NumGC)
- `runtime_last_gc_time_seconds` — время последнего завершённого GC в Unix seconds (MemStats.LastGC / 1e9)
- `runtime_gc_next_gc_target_bytes` — целевой размер кучи в байтах для следующего GC (MemStats.NextGC)

- `runtime_gc_pause_seconds_total` — суммарное время пауз GC в секундах с момента старта (MemStats.PauseTotalNs / 1e9)
- `runtime_gc_pause_seconds_last` — длительность последней паузы GC в секундах (MemStats.PauseNs[(NumGC-1)%len(PauseNs)] / 1e9)
- `runtime_gc_pause_seconds_max_last256` — максимальная пауза GC в секундах среди последних 256 циклов (max(MemStats.PauseNs) / 1e9)

- `runtime_gc_cpu_fraction` — доля CPU-времени, потраченная на GC (MemStats.GCCPUFraction)
- `runtime_gc_percent` — текущее значение GCPercent, установленное через debug.SetGCPercent (экспортируется из сохранённого значения)
- `runtime_goroutines` — текущее количество горутин (runtime.NumGoroutine())

