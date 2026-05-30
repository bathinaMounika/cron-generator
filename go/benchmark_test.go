package crongenerator

import "testing"

func benchmarkGenerateConfig(existing []string, runsPerDay, maxRunsPerSlot, slotSizeMinutes int) Config {
	return Config{
		ExistingCrons:   existing,
		RunsPerDay:      runsPerDay,
		MaxRunsPerSlot:  maxRunsPerSlot,
		SlotSizeMinutes: slotSizeMinutes,
	}
}

func BenchmarkGenerate(b *testing.B) {
	b.Run("HourlySpread_EmptyExisting", func(b *testing.B) {
		cfg := benchmarkGenerateConfig(nil, 4, 1, 60)
		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			_, err := Generate(cfg)
			if err != nil {
				b.Fatalf("Generate() error = %v", err)
			}
		}
	})

	b.Run("QuarterHour_DenseExisting", func(b *testing.B) {
		existing := []string{
			"*/15 * * * *",
			"5,20,35,50 * * * *",
			"0 */2 * * *",
			"10 */3 * * *",
		}
		cfg := benchmarkGenerateConfig(existing, 24, 3, 15)
		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			_, err := Generate(cfg)
			if err != nil {
				b.Fatalf("Generate() error = %v", err)
			}
		}
	})

	b.Run("MinuteSlots_HighDemand", func(b *testing.B) {
		existing := []string{
			"*/4 * * * *",
			"2-58/4 * * * *",
		}
		cfg := benchmarkGenerateConfig(existing, 200, 3, 1)
		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			_, err := Generate(cfg)
			if err != nil {
				b.Fatalf("Generate() error = %v", err)
			}
		}
	})
}

func BenchmarkGetCron(b *testing.B) {
	b.Run("Hourly24Runs", func(b *testing.B) {
		existing := []string{"0 * * * *"}
		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			_, err := GetCron(existing, 24, 2, 60)
			if err != nil {
				b.Fatalf("GetCron() error = %v", err)
			}
		}
	})

	b.Run("HalfHourly48Runs", func(b *testing.B) {
		existing := []string{"0 * * * *"}
		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			_, err := GetCron(existing, 48, 2, 30)
			if err != nil {
				b.Fatalf("GetCron() error = %v", err)
			}
		}
	})

	b.Run("QuarterHourly96Runs", func(b *testing.B) {
		existing := []string{"0 */2 * * *"}
		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			_, err := GetCron(existing, 96, 3, 15)
			if err != nil {
				b.Fatalf("GetCron() error = %v", err)
			}
		}
	})
}
