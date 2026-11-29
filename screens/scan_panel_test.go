package screens

import (
	"testing"

	"go-zero/internal/sdr"
	"go-zero/simpleui"
)

func TestScanFindPeakAndDCExclusion(t *testing.T) {
	screen := &MainScreen{centerFrequencyHz: 100_000_000, spanHz: 1_000_000, stats: sdr.Stats{SampleRate: 1_000_000}}
	panel := &ScanPanel{screen: screen}
	spectrum := make([]float32, 100)
	for i := range spectrum {
		spectrum[i] = -100
	}
	spectrum[50], spectrum[60] = -5, -20
	peak := panel.findPeak(spectrum, 99_500_000, 100_500_000, 1, 0)
	if peak == nil || peak.frequencyHz != 100_100_000 {
		t.Fatalf("peak = %#v, want off-center signal", peak)
	}
}

func TestScanNarrowCarrierUsesVisiblePeakLevel(t *testing.T) {
	screen := &MainScreen{centerFrequencyHz: 100_000_000, spanHz: 1_000_000, stats: sdr.Stats{SampleRate: 1_000_000}}
	panel := &ScanPanel{screen: screen}
	spectrum := make([]float32, 100)
	for index := range spectrum {
		spectrum[index] = -100
	}
	// A one-bin carrier is drawn at -20 dB. Its quiet neighbours must not
	// dilute the scanner's comparison with the squelch threshold.
	spectrum[60] = -20
	peak := panel.findPeak(spectrum, 99_500_000, 100_500_000, 1, 0)
	if peak == nil || peak.frequencyHz != 100_100_000 || peak.levelDB != -20 {
		t.Fatalf("peak = %#v, want visible one-bin peak at 100.1 MHz / -20 dB", peak)
	}
}

func TestScannerMemoryRecallLeavesOpenBandSelectorUntouched(t *testing.T) {
	selector := NewBandSelector("HAM", "20 m", nil)
	selector.Open()
	screen := &MainScreen{
		bandCategory: "HAM", bandName: "20 m", centerFrequencyHz: 14_200_000,
		spanHz:       1_000_000,
		mode:         simpleui.NewDropdown("scanTestMode", 0, 0, 100, 30, "", []string{"NFM"}, 12),
		bandSelector: selector,
	}
	panel := &MemoryPanel{screen: screen}
	panel.recallForScanner(MemoryEntry{Name: "PMR", FrequencyHz: 446_100_000, Mode: "NFM"})

	if !selector.OverlayOpen() {
		t.Fatal("scanner memory recall closed the band selector")
	}
	if selector.category != "HAM" || selector.selectedCategory != "HAM" || selector.selectedName != "20 m" {
		t.Fatalf("scanner changed modal selection: category=%q selected=%q/%q", selector.category, selector.selectedCategory, selector.selectedName)
	}
	if screen.frequencyHz != 446_100_000 {
		t.Fatalf("scanner did not tune the detected memory: %d", screen.frequencyHz)
	}
	if screen.centerFrequencyHz != 14_200_000 {
		t.Fatalf("scanner recall moved IQ center to %d", screen.centerFrequencyHz)
	}
}

func TestMemoryPassbandsRespectSideband(t *testing.T) {
	usbLow, usbHigh := memoryPassband(MemoryEntry{FrequencyHz: 10_000, FilterBandwidthHz: 2400, Mode: "USB"})
	lsbLow, lsbHigh := memoryPassband(MemoryEntry{FrequencyHz: 10_000, FilterBandwidthHz: 2400, Mode: "LSB"})
	if usbLow != 10_000 || usbHigh != 12_400 || lsbLow != 7_600 || lsbHigh != 10_000 {
		t.Fatalf("USB %d..%d LSB %d..%d", usbLow, usbHigh, lsbLow, lsbHigh)
	}
}

func TestCenterToMemoryChoosesNearestOverlappingMemory(t *testing.T) {
	screen := &MainScreen{}
	screen.memoryPanel = &MemoryPanel{memories: []MemoryEntry{
		{Name: "A", FrequencyHz: 100_000, FilterBandwidthHz: 20_000, ScanEnabled: true},
		{Name: "B", FrequencyHz: 106_000, FilterBandwidthHz: 20_000, ScanEnabled: true},
	}}
	panel := &ScanPanel{screen: screen, centerToMemory: true}
	if got := panel.matchingMemory(104_000); got != 1 {
		t.Fatalf("matchingMemory() = %d, want nearest memory 1", got)
	}
}

func TestScannerThresholdAlwaysFollowsSquelch(t *testing.T) {
	screen := &MainScreen{squelchThreshold: -47}
	panel := &ScanPanel{screen: screen}
	if got := panel.thresholdDB(); got != -47 {
		t.Fatalf("thresholdDB() = %v, want -47", got)
	}
	screen.squelchThreshold = -31
	if got := panel.thresholdDB(); got != -31 {
		t.Fatalf("thresholdDB() after SQL change = %v, want -31", got)
	}
}

func TestMemoryViewStateControlsMarkerVisibility(t *testing.T) {
	screen := &MainScreen{}
	panel := &MemoryPanel{screen: screen, markersVisible: true}
	screen.memoryPanel = panel
	screen.setMemoryView(false)
	if panel.markersVisible || screen.memoryViewEnabled {
		t.Fatal("MEM VIEW off did not hide FFT memory markers")
	}
	screen.setMemoryView(true)
	if !panel.markersVisible || !screen.memoryViewEnabled {
		t.Fatal("MEM VIEW on did not restore FFT memory markers")
	}
}

func TestScannerKeepsValidSegmentOutsideVisibleFFT(t *testing.T) {
	screen := &MainScreen{centerFrequencyHz: 434_000_000, spanHz: 100_000}
	panel := &ScanPanel{screen: screen, minimumHz: 433_800_000, maximumHz: 434_200_000}
	panel.Enter()
	if panel.minimumHz != 433_800_000 || panel.maximumHz != 434_200_000 {
		t.Fatalf("Enter changed valid off-screen segment to %d..%d", panel.minimumHz, panel.maximumHz)
	}
}

func TestScannerReplacesSegmentFromAnotherBand(t *testing.T) {
	panel := &ScanPanel{minimumHz: 156_369_117, maximumHz: 156_855_724, running: true, listening: true}
	panel.FitToBand(446_006_250, 500_000)
	if panel.minimumHz != 445_806_250 || panel.maximumHz != 446_206_250 {
		t.Fatalf("PMR scan segment = %d..%d", panel.minimumHz, panel.maximumHz)
	}
	if panel.running || panel.listening {
		t.Fatal("band change left the previous scan running")
	}
}

func TestScannerPreservesSegmentThatOverlapsSelectedBand(t *testing.T) {
	panel := &ScanPanel{minimumHz: 446_000_000, maximumHz: 446_200_000}
	panel.FitToBand(446_006_250, 500_000)
	if panel.minimumHz != 446_000_000 || panel.maximumHz != 446_200_000 {
		t.Fatalf("custom PMR segment changed to %d..%d", panel.minimumHz, panel.maximumHz)
	}
}

func TestScanLimitSide(t *testing.T) {
	const low, high = int64(433_950_000), int64(434_050_000)
	for _, test := range []struct {
		hz   int64
		want int
	}{{433_900_000, scanLimitLeft}, {low, scanLimitInside}, {434_000_000, scanLimitInside}, {high, scanLimitInside}, {434_100_000, scanLimitRight}} {
		if got := scanLimitSide(test.hz, low, high); got != test.want {
			t.Errorf("scanLimitSide(%d) = %d, want %d", test.hz, got, test.want)
		}
	}
}

func TestScanFitSpanUsesSmallestSupportedSpanWithMargin(t *testing.T) {
	for _, test := range []struct {
		minimum, maximum int64
		want             int64
	}{{0, 40_000, 50_000}, {0, 80_000, 100_000}, {0, 200_000, 250_000}, {0, 400_000, 500_000}, {0, 800_000, 1_000_000}, {0, 1_500_000, 2_000_000}, {0, 3_000_000, 2_000_000}} {
		if got := scanFitSpan(test.minimum, test.maximum); got != test.want {
			t.Errorf("scanFitSpan(%d, %d) = %d, want %d", test.minimum, test.maximum, got, test.want)
		}
	}
}

func TestScanFitButtonUsesCompactTopLeftBounds(t *testing.T) {
	bounds := scanFitButtonBounds(320, 205, 900)
	if bounds.X != 328 || bounds.Y != 213 || bounds.Width != 142 || bounds.Height != 24 {
		t.Fatalf("scan fit button bounds = %#v", bounds)
	}

	narrow := scanFitButtonBounds(10, 20, 100)
	if narrow.X != 18 || narrow.Width != 84 || narrow.X+narrow.Width > 110 {
		t.Fatalf("narrow scan fit button bounds = %#v", narrow)
	}
}
