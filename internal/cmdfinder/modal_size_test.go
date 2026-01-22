package cmdfinder

import (
	"testing"
)

// TestModalSizeCalculation tests that modal dialogs are sized according to new requirements:
// - Width: 40% of terminal width, minimum 50 characters
// - Height: Content-adaptive, minimum 10 lines
func TestModalSizeCalculation(t *testing.T) {
	tests := []struct {
		name           string
		terminalWidth  int
		terminalHeight int
		expectedWidth  int
		expectedHeight int
	}{
		{
			name:           "Small terminal with minimum width protection",
			terminalWidth:  80,
			terminalHeight: 24,
			expectedWidth:  50,  // 80 * 0.4 = 32 < 50, so use minimum 50
			expectedHeight: 15,  // default height
		},
		{
			name:           "Medium terminal with proportional sizing",
			terminalWidth:  120,
			terminalHeight: 40,
			expectedWidth:  50,  // 120 * 0.4 = 48 < 50, minimum applies
			expectedHeight: 15,  // default height
		},
		{
			name:           "Large terminal with proportional sizing",
			terminalWidth:  200,
			terminalHeight: 60,
			expectedWidth:  80,  // 200 * 0.4 = 80
			expectedHeight: 15,  // default height
		},
		{
			name:           "Very small terminal with all minimum protections",
			terminalWidth:  40,
			terminalHeight: 10,
			expectedWidth:  50,  // 40 * 0.4 = 16 < 50, so use minimum 50
			expectedHeight: 10,  // very small terminal uses minimum 10
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dims := calculateModalDimensions(tt.terminalWidth, tt.terminalHeight)

			if dims.Width != tt.expectedWidth {
				t.Errorf("modalWidth = %d, want %d (for terminal width %d)",
					dims.Width, tt.expectedWidth, tt.terminalWidth)
			}
			if dims.Height != tt.expectedHeight {
				t.Errorf("modalHeight = %d, want %d (for terminal height %d)",
					dims.Height, tt.expectedHeight, tt.terminalHeight)
			}
		})
	}
}

// TestModalSizeMinimumWidthProtection tests that modal width respects minimum 50 character limit
func TestModalSizeMinimumWidthProtection(t *testing.T) {
	tests := []struct {
		name        string
		terminalW   int
		wantMinW    int
	}{
		{
			name:      "Terminal 80 chars wide",
			terminalW: 80,
			wantMinW:  50,
		},
		{
			name:      "Terminal 100 chars wide",
			terminalW: 100,
			wantMinW:  50,  // 100 * 0.4 = 40 < 50
		},
		{
			name:      "Terminal 150 chars wide",
			terminalW: 150,
			wantMinW:  60,  // 150 * 0.4 = 60
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dims := calculateModalDimensions(tt.terminalW, 50)

			if dims.Width < tt.wantMinW {
				t.Errorf("modalWidth = %d for terminal width %d, want at least %d",
					dims.Width, tt.terminalW, tt.wantMinW)
			}
		})
	}
}

// TestModalSizeMinimumHeightProtection tests that modal height respects minimum 10 line limit
func TestModalSizeMinimumHeightProtection(t *testing.T) {
	tests := []struct {
		name      string
		terminalH int
		wantMinH  int
	}{
		{
			name:      "Terminal 10 lines high",
			terminalH: 10,
			wantMinH:  10,
		},
		{
			name:      "Terminal 20 lines high",
			terminalH: 20,
			wantMinH:  10,
		},
		{
			name:      "Terminal 30 lines high",
			terminalH: 30,
			wantMinH:  10,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dims := calculateModalDimensions(200, tt.terminalH)

			if dims.Height < tt.wantMinH {
				t.Errorf("modalHeight = %d for terminal height %d, want at least %d",
					dims.Height, tt.terminalH, tt.wantMinH)
			}
		})
	}
}

// TestModalSizeProportionalSizing tests that modal uses proportional sizing (40% width)
func TestModalSizeProportionalSizing(t *testing.T) {
	tests := []struct {
		name           string
		terminalWidth  int
		terminalHeight int
		expectedWidth  int
		expectedHeight int
	}{
		{
			name:           "100x50 terminal",
			terminalWidth:  100,
			terminalHeight: 50,
			expectedWidth:  50,  // 100 * 0.4 = 40 < 50, minimum applies
			expectedHeight: 15,  // default height
		},
		{
			name:           "150x40 terminal",
			terminalWidth:  150,
			terminalHeight: 40,
			expectedWidth:  60,  // 150 * 0.4 = 60
			expectedHeight: 15,  // default height
		},
		{
			name:           "200x60 terminal",
			terminalWidth:  200,
			terminalHeight: 60,
			expectedWidth:  80,  // 200 * 0.4 = 80
			expectedHeight: 15,  // default height
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dims := calculateModalDimensions(tt.terminalWidth, tt.terminalHeight)

			if dims.Width != tt.expectedWidth {
				t.Errorf("modalWidth = %d, want %d (40%% of %d)",
					dims.Width, tt.expectedWidth, tt.terminalWidth)
			}
			if dims.Height != tt.expectedHeight {
				t.Errorf("modalHeight = %d, want %d (default height)",
					dims.Height, tt.expectedHeight)
			}
		})
	}
}
