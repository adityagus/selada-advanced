package incentive

import (
	"fmt"
	"math"
	"strings"
)

// Grade represents a sales grade tier for incentive calculation.
type Grade string

const (
	GradeTrainee Grade = "TRAINEE"
	GradeJunior  Grade = "JUNIOR"
	GradeSenior  Grade = "SENIOR"
)

// GradeRule defines thresholds and rates for a sales grade (OCP: table-driven).
type GradeRule struct {
	ProjectedRate float64
	Q1Target      float64
	Q1Rate        float64
	Q2Target      float64
	Q2Rate        float64
}

var gradeRules = map[Grade]GradeRule{
	GradeTrainee: {ProjectedRate: 0.20, Q1Target: 20.0, Q1Rate: 0.20},
	GradeJunior:  {ProjectedRate: 0.25, Q1Target: 25.0, Q1Rate: 0.25, Q2Target: 41.0, Q2Rate: 0.40},
	GradeSenior:  {ProjectedRate: 0.35, Q1Target: 35.0, Q1Rate: 0.30, Q2Target: 46.0, Q2Rate: 0.45},
}

// GramasiTier defines a gold gramasi bonus tier.
type GramasiTier struct {
	Threshold float64
	Bonus     float64
	Label     string
}

// GramasiTiers is ordered descending by threshold for uniform matching.
var GramasiTiers = []GramasiTier{
	{Threshold: 1000.1, Bonus: 3500000.0, Label: "1000.1g+"},
	{Threshold: 500.1, Bonus: 2000000.0, Label: "500.1g+"},
	{Threshold: 300.1, Bonus: 1000000.0, Label: "300.1g+"},
}

const (
	EmasPointDivisor       = 15000000.0
	NonEmasPointDivisor    = 2000000.0
	AdminAllocationRatio   = 0.45
	NonEmasBonusThreshold  = 50000000.0
	NonEmasBonusAmount     = 500000.0
)

// SummaryInput holds raw metrics required to compute sales incentives.
type SummaryInput struct {
	IDJabatan         int
	NmJabatan         string
	TotalEmas         float64
	TotalNonEmas      float64
	GramasiEmas       float64
	BiayaAdminEmas    float64
	BiayaAdminNonEmas float64
}

// SummaryResult holds computed incentive, target, and bonus metrics.
type SummaryResult struct {
	Grade               Grade
	EmasPoints          float64
	NonEmasPoints       float64
	PoinTotal           float64
	PoinTotalFormatted  float64
	TotalAdminAlokasi   float64
	ProjectedRate       float64
	AppliedRate         float64
	RateForIncentive    float64
	IsQualified         bool
	BonusGramasi        float64
	BonusElektronik     float64
	MainIncentiveAmount float64
	TotalTakeHome       float64
	EstIncentive        float64
	TargetGoalPoints    float64
	DailyTargetProgress float64
	TargetDescription   string
	MotivationText      string
	TargetEmasG         float64
	PctEmas             float64
	BonusEmasTitle      string
	SubEmasText         string
	IsEmasBonusDone     bool
	PctNonEmas          float64
	IsNonEmasBonusDone  bool
	GapNonEmas          float64
}

// ResolveGrade maps POS jabatan ID/name to a normalized Grade.
func ResolveGrade(idJabatan int, nmJabatan string) Grade {
	nmUpper := strings.ToUpper(strings.TrimSpace(nmJabatan))
	if strings.Contains(nmUpper, "TRAINEE") || strings.Contains(nmUpper, " TRN") || strings.HasSuffix(nmUpper, "TRN") {
		return GradeTrainee
	}
	if strings.Contains(nmUpper, "SENIOR") || strings.Contains(nmUpper, " SEN") || strings.HasSuffix(nmUpper, "SEN") || idJabatan == 29 {
		return GradeSenior
	}
	return GradeJunior
}

// ResolveProjectedRate returns the baseline projected incentive rate for a position.
func ResolveProjectedRate(idJabatan int, nmJabatan string) float64 {
	return gradeRules[ResolveGrade(idJabatan, nmJabatan)].ProjectedRate
}

// ComputeGramasiBonus returns the achieved gold gramasi bonus amount.
func ComputeGramasiBonus(gramasiEmas float64) float64 {
	for _, tier := range GramasiTiers {
		if gramasiEmas >= tier.Threshold {
			return tier.Bonus
		}
	}
	return 0.0
}

// ComputeNonEmasBonus returns the achieved non-emas bonus amount.
func ComputeNonEmasBonus(nonEmasOmzet float64) float64 {
	if nonEmasOmzet >= NonEmasBonusThreshold {
		return NonEmasBonusAmount
	}
	return 0.0
}

// CalculateSummary computes all incentive metrics, targets, and bonus progress from raw sales totals.
func CalculateSummary(in SummaryInput) SummaryResult {
	grade := ResolveGrade(in.IDJabatan, in.NmJabatan)
	rule := gradeRules[grade]

	emasPoints := in.TotalEmas / EmasPointDivisor
	nonEmasPoints := in.TotalNonEmas / NonEmasPointDivisor
	poinTotal := emasPoints + nonEmasPoints
	poinTotalFormatted := math.Round(poinTotal*10) / 10
	totalAdminAlokasi := (in.BiayaAdminEmas + in.BiayaAdminNonEmas) * AdminAllocationRatio

	appliedRate := 0.0
	isQualified := false
	if rule.Q2Target > 0 && poinTotal >= rule.Q2Target {
		appliedRate = rule.Q2Rate
		isQualified = true
	} else if poinTotal >= rule.Q1Target {
		appliedRate = rule.Q1Rate
		isQualified = true
	}

	bonusGramasi := ComputeGramasiBonus(in.GramasiEmas)
	bonusElektronik := ComputeNonEmasBonus(in.TotalNonEmas)

	rateForIncentive := rule.ProjectedRate
	if isQualified {
		rateForIncentive = appliedRate
	}
	mainIncentiveAmount := (rule.ProjectedRate * totalAdminAlokasi) + bonusGramasi + bonusElektronik
	totalTakeHome := 0.0
	if isQualified {
		totalTakeHome = (appliedRate * totalAdminAlokasi) + bonusGramasi + bonusElektronik
	}
	estIncentive := mainIncentiveAmount
	if isQualified {
		estIncentive = totalTakeHome
	}

	targetGoalPoints, dailyTargetProgress, targetDesc, motivationText := computeTargetProgress(grade, rule, poinTotal)
	targetEmasG, pctEmas, bonusEmasTitle, subEmasText, isEmasBonusDone := computeEmasBonusProgress(in.GramasiEmas)

	pctNonEmas := math.Round(math.Min(100.0, (in.TotalNonEmas/NonEmasBonusThreshold)*100.0)*10) / 10
	isNonEmasBonusDone := in.TotalNonEmas >= NonEmasBonusThreshold
	gapNonEmas := math.Max(0, NonEmasBonusThreshold-in.TotalNonEmas)

	return SummaryResult{
		Grade:               grade,
		EmasPoints:          emasPoints,
		NonEmasPoints:       nonEmasPoints,
		PoinTotal:           poinTotal,
		PoinTotalFormatted:  poinTotalFormatted,
		TotalAdminAlokasi:   totalAdminAlokasi,
		ProjectedRate:       rule.ProjectedRate,
		AppliedRate:         appliedRate,
		RateForIncentive:    rateForIncentive,
		IsQualified:         isQualified,
		BonusGramasi:        bonusGramasi,
		BonusElektronik:     bonusElektronik,
		MainIncentiveAmount: mainIncentiveAmount,
		TotalTakeHome:       totalTakeHome,
		EstIncentive:        estIncentive,
		TargetGoalPoints:    targetGoalPoints,
		DailyTargetProgress: dailyTargetProgress,
		TargetDescription:   targetDesc,
		MotivationText:      motivationText,
		TargetEmasG:         targetEmasG,
		PctEmas:             pctEmas,
		BonusEmasTitle:      bonusEmasTitle,
		SubEmasText:         subEmasText,
		IsEmasBonusDone:     isEmasBonusDone,
		PctNonEmas:          pctNonEmas,
		IsNonEmasBonusDone:  isNonEmasBonusDone,
		GapNonEmas:          gapNonEmas,
	}
}

func computeTargetProgress(grade Grade, rule GradeRule, poinTotal float64) (float64, float64, string, string) {
	var targetGoal float64
	var progress float64
	var desc, motivation string

	if grade == GradeTrainee || rule.Q2Target == 0 {
		targetGoal = rule.Q1Target
		progress = (poinTotal / rule.Q1Target) * 100.0
		if poinTotal >= rule.Q1Target {
			desc = "Target Qualified Tercapai"
			motivation = "Target Qualified telah dicapai."
		} else {
			desc = fmt.Sprintf("Mengejar Qualified (Target: %.0f Poin)", rule.Q1Target)
			motivation = fmt.Sprintf("Kurang %.1f Poin lagi untuk mencapai Qualified.", rule.Q1Target-poinTotal)
		}
	} else if poinTotal < rule.Q1Target {
		targetGoal = rule.Q1Target
		progress = (poinTotal / rule.Q1Target) * 100.0
		desc = fmt.Sprintf("Mengejar Qualified 1 (Target: %.0f Poin)", rule.Q1Target)
		motivation = fmt.Sprintf("Kurang %.1f Poin lagi untuk Qualified 1.", rule.Q1Target-poinTotal)
	} else {
		targetGoal = rule.Q2Target
		span := rule.Q2Target - rule.Q1Target
		progress = ((poinTotal - rule.Q1Target) / span) * 100.0
		if poinTotal >= rule.Q2Target {
			desc = "Target Qualified 2 Tercapai"
			motivation = "Target Qualified 2 telah dicapai."
		} else {
			desc = fmt.Sprintf("Q1 Selesai - Mengejar Qualified 2 (Target: %.0f Poin)", rule.Q2Target)
			motivation = fmt.Sprintf("Kurang %.1f Poin lagi untuk Bonus %.0f%%.", rule.Q2Target-poinTotal, rule.Q2Rate*100)
		}
	}

	progress = math.Min(100.0, math.Max(0.0, progress))
	return targetGoal, progress, desc, motivation
}

func computeEmasBonusProgress(gramasiEmas float64) (targetG, pct float64, title, sub string, done bool) {
	switch {
	case gramasiEmas >= 1000.1:
		return 1000.1, 100.0, "Bonus Rp 3.500.000 Tercapai", "Bonus Gramasi Emas Maksimal (1000g+) telah dicapai", true
	case gramasiEmas >= 500.1:
		return 1000.1, math.Round(math.Min(100.0, (gramasiEmas/1000.1)*100.0)*10) / 10,
			"Bonus Rp 2.000.000 Tercapai",
			fmt.Sprintf("Lanjut kejar 1000.1g untuk Bonus Rp 3.5 Jt (Kurang %.1fg)", 1000.1-gramasiEmas),
			true
	case gramasiEmas >= 300.1:
		return 500.1, math.Round(math.Min(100.0, (gramasiEmas/500.1)*100.0)*10) / 10,
			"Bonus Rp 1.000.000 Tercapai",
			fmt.Sprintf("Lanjut kejar 500.1g untuk Bonus Rp 2 Jt (Kurang %.1fg)", 500.1-gramasiEmas),
			true
	default:
		return 300.1, math.Round(math.Min(100.0, (gramasiEmas/300.1)*100.0)*10) / 10,
			"Bonus Rp 1.000.000 (Target 300.1g)",
			fmt.Sprintf("Butuh %.1fg lagi untuk klaim bonus Rp 1 Jt", math.Max(0, 300.1-gramasiEmas)),
			false
	}
}
