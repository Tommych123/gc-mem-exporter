package metrics

import (
	"bytes"
	"fmt"
	"runtime"
	"time"
)

type Snapshot struct {
	Mem        runtime.MemStats
	Captured   time.Time
	GCPercent  int
	Goroutines int
}

func Collect(gcPercent int) Snapshot {
	var ms runtime.MemStats
	runtime.ReadMemStats(&ms)
	return Snapshot{
		Mem:        ms,
		Captured:   time.Now(),
		GCPercent:  gcPercent,
		Goroutines: runtime.NumGoroutine(),
	}
}

// RenderPrometheus возвращает метрики в текстовом формате Prometheus
func RenderPrometheus(s Snapshot) []byte {
	ms := s.Mem
	var buf bytes.Buffer

	helpType(&buf, "runtime_memory_alloc_bytes", "Current bytes allocated and still in use (MemStats.Alloc).", "gauge")
	gauge(&buf, "runtime_memory_alloc_bytes", float64(ms.Alloc))

	helpType(&buf, "runtime_heap_alloc_bytes", "Bytes of allocated heap objects (MemStats.HeapAlloc).", "gauge")
	gauge(&buf, "runtime_heap_alloc_bytes", float64(ms.HeapAlloc))

	helpType(&buf, "runtime_memory_sys_bytes", "Total bytes of memory obtained from the OS (MemStats.Sys).", "gauge")
	gauge(&buf, "runtime_memory_sys_bytes", float64(ms.Sys))

	helpType(&buf, "runtime_mallocs_total", "Cumulative count of heap objects allocated (MemStats.Mallocs).", "counter")
	counter(&buf, "runtime_mallocs_total", float64(ms.Mallocs))

	helpType(&buf, "runtime_frees_total", "Cumulative count of heap objects freed (MemStats.Frees).", "counter")
	counter(&buf, "runtime_frees_total", float64(ms.Frees))

	helpType(&buf, "runtime_gc_cycles_total", "Number of completed GC cycles (MemStats.NumGC).", "counter")
	counter(&buf, "runtime_gc_cycles_total", float64(ms.NumGC))

	helpType(&buf, "runtime_last_gc_time_seconds", "Time of last GC since Unix epoch in seconds (MemStats.LastGC). 0 if none.", "gauge")
	lastGC := 0.0
	if ms.LastGC != 0 {
		lastGC = float64(ms.LastGC) / 1e9
	}
	gauge(&buf, "runtime_last_gc_time_seconds", lastGC)

	helpType(&buf, "runtime_gc_pause_seconds_total", "Total GC pause time in seconds (MemStats.PauseTotalNs).", "counter")
	counter(&buf, "runtime_gc_pause_seconds_total", float64(ms.PauseTotalNs)/1e9)

	helpType(&buf, "runtime_gc_cpu_fraction", "Fraction of CPU time used by GC (MemStats.GCCPUFraction).", "gauge")
	gauge(&buf, "runtime_gc_cpu_fraction", ms.GCCPUFraction)

	helpType(&buf, "runtime_memstats_captured_time_seconds", "Time when MemStats was captured (Unix seconds).", "gauge")
	gauge(&buf, "runtime_memstats_captured_time_seconds", float64(s.Captured.UnixNano())/1e9)

	helpType(&buf, "runtime_gc_percent", "Current GCPercent setting (debug.SetGCPercent).", "gauge")
	gauge(&buf, "runtime_gc_percent", float64(s.GCPercent))

	helpType(&buf, "runtime_gc_next_gc_target_bytes", "Target heap size of the next GC cycle (MemStats.NextGC).", "gauge")
	gauge(&buf, "runtime_gc_next_gc_target_bytes", float64(ms.NextGC))

	helpType(&buf, "runtime_gc_pause_seconds_last", "Duration of the last GC pause in seconds (MemStats.PauseNs ring). 0 if none.", "gauge")
	gauge(&buf, "runtime_gc_pause_seconds_last", float64(lastPauseNs(ms))/1e9)

	helpType(&buf, "runtime_gc_pause_seconds_max_last256", "Max GC pause in seconds over the last 256 cycles (MemStats.PauseNs).", "gauge")
	gauge(&buf, "runtime_gc_pause_seconds_max_last256", float64(maxPauseNs(ms))/1e9)

	helpType(&buf, "runtime_goroutines", "Number of goroutines (runtime.NumGoroutine).", "gauge")
	gauge(&buf, "runtime_goroutines", float64(s.Goroutines))

	return buf.Bytes()
}

func helpType(buf *bytes.Buffer, name, help, typ string) {
	fmt.Fprintf(buf, "# HELP %s %s\n", name, help)
	fmt.Fprintf(buf, "# TYPE %s %s\n", name, typ)
}

func gauge(buf *bytes.Buffer, name string, v float64) {
	fmt.Fprintf(buf, "%s %g\n", name, v)
}

func counter(buf *bytes.Buffer, name string, v float64) {
	fmt.Fprintf(buf, "%s %g\n", name, v)
}

func lastPauseNs(ms runtime.MemStats) uint64 {
	if ms.NumGC == 0 {
		return 0
	}
	idx := (ms.NumGC - 1) % uint32(len(ms.PauseNs))
	return ms.PauseNs[idx]
}

func maxPauseNs(ms runtime.MemStats) uint64 {
	var max uint64
	for _, v := range ms.PauseNs {
		if v > max {
			max = v
		}
	}
	return max
}
