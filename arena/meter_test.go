package arena

import (
	"math"
	"testing"
	"time"
)

func TestAMeasurementTooSoonAfterTheLastReportsNoCPU(t *testing.T) {
	a := New(Config{})
	burn(10 * time.Millisecond)

	if err := a.Measure(t.Context()); err != nil {
		t.Fatal(err)
	}

	if cpu := a.Stats().CPUPercent; cpu != 0 {
		t.Fatalf("CPU over a %v window = %v%%, want 0 until the window is long enough to mean something", 10*time.Millisecond, cpu)
	}
}

func TestALongEnoughWindowReportsTheCPUUsed(t *testing.T) {
	a := New(Config{})
	burn(minCPUWindow + 50*time.Millisecond)

	if err := a.Measure(t.Context()); err != nil {
		t.Fatal(err)
	}

	if cpu := a.Stats().CPUPercent; math.IsNaN(cpu) || cpu < 10 {
		t.Fatalf("CPU after spinning one goroutine = %v%%, want a real share of a CPU", cpu)
	}
}

// burn keeps one goroutine busy for d.
func burn(d time.Duration) {
	x := 0.0
	for end := time.Now().Add(d); time.Now().Before(end); {
		for i := range 10_000 {
			x += math.Sqrt(float64(i))
		}
	}
	_ = x
}
