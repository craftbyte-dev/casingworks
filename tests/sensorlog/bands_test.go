package sensorlog_test

import (
	"os"
	"testing"
	"time"

	"github.com/craftbyte-dev/casingworks/sensorlog"
)

func TestHoldFindsEachExcursion(t *testing.T) {
	l := read(t, "time,co2\n"+
		"2025-03-21 00:00,1000\n"+
		"2025-03-21 01:00,1600\n"+
		"2025-03-21 02:00,1900\n"+
		"2025-03-21 03:00,1100\n"+
		"2025-03-21 04:00,700\n"+
		"2025-03-21 05:00,1000\n")
	b, err := l.Hold(sensorlog.CO2, 800, 1500)
	if err != nil {
		t.Fatal(err)
	}
	if len(b.Excursions) != 2 {
		t.Fatalf("got %+v", b.Excursions)
	}
	hi, lo := b.Excursions[0], b.Excursions[1]
	if !hi.High || hi.Worst != 1900 || hi.Hours() != 2 {
		t.Errorf("the high excursion: %+v", hi)
	}
	if lo.High || lo.Worst != 700 || lo.Hours() != 1 {
		t.Errorf("the low excursion: %+v", lo)
	}
	near(t, b.Inside, 2.0/5, 1e-12, "share inside")
	near(t, b.Longest(), 2, 0, "longest")
	near(t, b.Read, 5, 0, "hours read")
}

func TestAnExcursionThatSwingsAcrossTheBandIsTwo(t *testing.T) {
	l := read(t, "time,air\n2025-03-21 00:00,19\n2025-03-21 01:00,14\n2025-03-21 02:00,17\n")
	b, _ := l.Hold(sensorlog.Air, 16, 18)
	if len(b.Excursions) != 2 || !b.Excursions[0].High || b.Excursions[1].High {
		t.Errorf("got %+v", b.Excursions)
	}
	if !b.Excursions[0].End.Equal(b.Excursions[1].Start) {
		t.Errorf("the second starts where the first ends: %+v", b.Excursions)
	}
}

func TestAMissingReadingEndsAnExcursionAndAnOpenOneEndsWithTheLog(t *testing.T) {
	l := read(t, "time,humidity\n2025-03-21 00:00,80\n2025-03-21 01:00,\n2025-03-21 02:00,80\n2025-03-21 03:00,80\n")
	b, _ := l.Hold(sensorlog.Humidity, 0.85, 0.9)
	if len(b.Excursions) != 2 {
		t.Fatalf("got %+v", b.Excursions)
	}
	if b.Excursions[0].Hours() != 1 || b.Excursions[1].Hours() != 1 {
		t.Errorf("hours: %v %v", b.Excursions[0].Hours(), b.Excursions[1].Hours())
	}
	near(t, b.Inside, 0, 0, "never inside")
	near(t, b.Read, 2, 0, "the hour after a gap is not read")
}

func TestHoldOnOneReadingAndRefusals(t *testing.T) {
	l := read(t, "time,air\n2025-03-21 00:00,17\n")
	b, err := l.Hold(sensorlog.Air, 16, 18)
	if err != nil || b.Inside != 1 || len(b.Excursions) != 0 {
		t.Errorf("one reading in band: %+v %v", b, err)
	}
	b, _ = l.Hold(sensorlog.Air, 18, 19)
	if b.Inside != 0 || len(b.Excursions) != 1 || b.Excursions[0].Hours() != 0 {
		t.Errorf("one reading out of band: %+v", b)
	}
	if _, err := l.Hold(sensorlog.CO2, 1, 2); err == nil {
		t.Error("a series the log lacks is refused")
	}
	if _, err := l.Hold(sensorlog.Air, 18, 16); err == nil {
		t.Error("an upside down band is refused")
	}
}

func TestTheExampleRoomLog(t *testing.T) {
	f, err := os.Open("../../examples/room4-cropping.csv")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	l, err := sensorlog.Read(f)
	if err != nil {
		t.Fatal(err)
	}
	if len(l.Times) != 432 || l.Span() != 72*time.Hour-10*time.Minute {
		t.Fatalf("%d rows over %v", len(l.Times), l.Span())
	}
	b, _ := l.Hold(sensorlog.CO2, 0, 1500)
	if len(b.Excursions) != 1 || b.Longest() < 2 || b.Longest() > 3 {
		t.Errorf("the stuck damper: %+v", b.Excursions)
	}
}
