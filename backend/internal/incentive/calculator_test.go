package incentive

import "testing"

func TestResolveGradeAndRate(t *testing.T) {
	tests := []struct {
		idJabatan int
		nmJabatan string
		wantGrade Grade
		wantRate  float64
	}{
		{6, "SALES OFFICER TRAINEE", GradeTrainee, 0.20},
		{17, "SALES OFFICER JUNIOR", GradeJunior, 0.25},
		{29, "SALES OFFICER SENIOR", GradeSenior, 0.35},
		{0, "SO SEN", GradeSenior, 0.35},
		{0, "SO TRN", GradeTrainee, 0.20},
	}

	for _, tc := range tests {
		if got := ResolveGrade(tc.idJabatan, tc.nmJabatan); got != tc.wantGrade {
			t.Errorf("ResolveGrade(%d, %q) = %s, want %s", tc.idJabatan, tc.nmJabatan, got, tc.wantGrade)
		}
		if got := ResolveProjectedRate(tc.idJabatan, tc.nmJabatan); got != tc.wantRate {
			t.Errorf("ResolveProjectedRate(%d, %q) = %.2f, want %.2f", tc.idJabatan, tc.nmJabatan, got, tc.wantRate)
		}
	}
}

func TestComputeGramasiBonusThresholds(t *testing.T) {
	tests := []struct {
		gramasi float64
		want    float64
	}{
		{300.0, 0.0},
		{300.1, 1000000.0},
		{500.0, 1000000.0},
		{500.1, 2000000.0},
		{1000.0, 2000000.0},
		{1000.1, 3500000.0},
	}

	for _, tc := range tests {
		if got := ComputeGramasiBonus(tc.gramasi); got != tc.want {
			t.Errorf("ComputeGramasiBonus(%.1f) = %.0f, want %.0f", tc.gramasi, got, tc.want)
		}
	}
}

func TestCalculateSummary(t *testing.T) {
	res := CalculateSummary(SummaryInput{
		IDJabatan:         6,
		NmJabatan:         "SALES OFFICER TRAINEE",
		TotalEmas:         300000000, // 20 poin
		TotalNonEmas:      50000000,  // 25 poin + 500k bonus
		GramasiEmas:       300.1,     // 1M bonus
		BiayaAdminEmas:    10000000,
		BiayaAdminNonEmas: 0,
	})

	if !res.IsQualified {
		t.Fatalf("expected IsQualified=true, got false")
	}
	if res.AppliedRate != 0.20 {
		t.Fatalf("expected AppliedRate=0.20, got %.2f", res.AppliedRate)
	}
	if res.BonusGramasi != 1000000.0 {
		t.Fatalf("expected BonusGramasi=1000000, got %.0f", res.BonusGramasi)
	}
	if res.BonusElektronik != 500000.0 {
		t.Fatalf("expected BonusElektronik=500000, got %.0f", res.BonusElektronik)
	}
	// TotalAdminAlokasi = 10M * 0.45 = 4.5M; 0.20 * 4.5M = 900k; + 1M + 500k = 2.4M
	if res.TotalTakeHome != 2400000.0 {
		t.Fatalf("expected TotalTakeHome=2400000, got %.0f", res.TotalTakeHome)
	}
}
