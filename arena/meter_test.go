package arena

import (
	"math"
	"testing"
)

func TestTheFirstMeasurementReportsARealisticCPUShare(t *testing.T) {
	a := New(Config{})
	for i := range 2_000_000 {
		_ = math.Sqrt(float64(i))
	}

	if err := a.Measure(t.Context()); err != nil {
		t.Fatal(err)
	}

	if cpu := a.Stats().CPUPercent; math.IsNaN(cpu) || cpu < 0 || cpu > 100*float64(a.Stats().CPUs) {
		t.Fatalf("first CPU reading = %v%%, want between 0 and %d%%", cpu, 100*a.Stats().CPUs)
	}
}
