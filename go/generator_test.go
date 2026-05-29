package crongenerator

import (
	"reflect"
	"testing"
)

func TestGenerateZeroRuns(t *testing.T) {
	crons, err := Generate(Config{
		ExistingCrons:   []string{},
		RunsPerDay:      0,
		MaxRunsPerSlot:  1,
		SlotSizeMinutes: 60,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(crons) != 0 {
		t.Fatalf("expected empty result, got %v", crons)
	}
}

func TestPickSlotsSpread(t *testing.T) {
	slotRuns := make([]int, 24)
	slots, err := pickSlots(slotRuns, 4, 1)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	expected := []int{0, 6, 12, 18}
	if !reflect.DeepEqual(slots, expected) {
		t.Fatalf("expected %v, got %v", expected, slots)
	}
}

func TestGenerateHourlySpread(t *testing.T) {
	crons, err := Generate(Config{
		ExistingCrons:   []string{},
		RunsPerDay:      4,
		MaxRunsPerSlot:  1,
		SlotSizeMinutes: 60,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(crons) != 4 {
		t.Fatalf("expected 4 crons, got %d: %v", len(crons), crons)
	}

	expected := []string{"0 0 * * *", "0 6 * * *", "0 12 * * *", "0 18 * * *"}
	if !reflect.DeepEqual(crons, expected) {
		t.Fatalf("expected %v, got %v", expected, crons)
	}
}

func TestGenerateRespectsExistingCrons(t *testing.T) {
	crons, err := Generate(Config{
		ExistingCrons:   []string{"0 0 * * *"},
		RunsPerDay:      2,
		MaxRunsPerSlot:  1,
		SlotSizeMinutes: 60,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(crons) != 2 {
		t.Fatalf("expected 2 crons, got %d: %v", len(crons), crons)
	}
	for _, cron := range crons {
		if cron == "0 0 * * *" {
			t.Fatalf("generated cron conflicts with existing midnight slot: %v", crons)
		}
	}
}

func TestGenerateMaxRunsPerSlot(t *testing.T) {
	_, err := Generate(Config{
		ExistingCrons:   []string{},
		RunsPerDay:      25,
		MaxRunsPerSlot:  1,
		SlotSizeMinutes: 60,
	})
	if err == nil {
		t.Fatal("expected error when runs exceed slot capacity")
	}
}

func TestGenerateAllowsMultiplePerSlot(t *testing.T) {
	crons, err := Generate(Config{
		ExistingCrons:   []string{},
		RunsPerDay:      4,
		MaxRunsPerSlot:  2,
		SlotSizeMinutes: 60,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(crons) != 4 {
		t.Fatalf("expected 4 crons, got %d", len(crons))
	}
}

func TestGenerateInvalidSlotSize(t *testing.T) {
	_, err := Generate(Config{
		RunsPerDay:      1,
		MaxRunsPerSlot:  1,
		SlotSizeMinutes: 7,
	})
	if err == nil {
		t.Fatal("expected error for slot size that does not divide day")
	}
}

func TestGetCron(t *testing.T) {
	tests := []struct {
		name            string
		existingCrons   []string
		runsPerDay      int
		maxRunsPerSlot  int
		slotSizeMinutes int
		wantErr         bool
		wantCron        string
	}{
		{
			name:            "Invalid - zero runs per day",
			existingCrons:   []string{},
			runsPerDay:      0,
			maxRunsPerSlot:  1,
			slotSizeMinutes: 60,
			wantErr:         true,
			wantCron:        "",
		},
		{
			name:            "Valid input with existing cron",
			existingCrons:   []string{"0 * * * *"},
			runsPerDay:      24,
			maxRunsPerSlot:  2,
			slotSizeMinutes: 60,
			wantErr:         false,
			wantCron:        "0 * * * *",
		},
		{
			name:            "Three existing hourly crons with one new run",
			existingCrons:   []string{"0 * * * *", "0 * * * *", "5 * * * *", "5 * * * *"},
			runsPerDay:      1,
			maxRunsPerSlot:  2,
			slotSizeMinutes: 15,
			wantErr:         false,
			wantCron:        "30 0 * * *",
		},
		{
			name:            "15-minute intervals",
			existingCrons:   []string{"0 */2 * * *"},
			runsPerDay:      12,
			maxRunsPerSlot:  2,
			slotSizeMinutes: 15,
			wantErr:         false,
			wantCron:        "0 */2 * * *",
		},
		{
			name:            "30-minute intervals",
			existingCrons:   []string{"0 * * * *"},
			runsPerDay:      48,
			maxRunsPerSlot:  2,
			slotSizeMinutes: 30,
			wantErr:         false,
			wantCron:        "0,30 * * * *",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := GetCron(tt.existingCrons, tt.runsPerDay, tt.maxRunsPerSlot, tt.slotSizeMinutes)
			if (err != nil) != tt.wantErr {
				t.Errorf("GetCron() error = %v, wantErr %v", err, tt.wantErr)
			}
			if !tt.wantErr && tt.wantCron != "" && got != tt.wantCron {
				t.Errorf("GetCron() = %v, want %v", got, tt.wantCron)
			}
		})
	}
}

func TestDailyRunMinutes(t *testing.T) {
	times, err := dailyRunMinutes("15,45 8,20 * * *")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	expected := []int{8*60 + 15, 8*60 + 45, 20*60 + 15, 20*60 + 45}
	if !reflect.DeepEqual(times, expected) {
		t.Fatalf("expected %v, got %v", expected, times)
	}
}
