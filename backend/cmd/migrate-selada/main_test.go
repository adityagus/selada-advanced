package main

import (
	"database/sql"
	"strings"
	"testing"
)

func TestColumnConversion(t *testing.T) {
	for _, tc := range []struct{ kind, full, want string }{
		{"smallint", "smallint unsigned", "integer"},
		{"int", "int unsigned", "bigint"},
		{"bigint", "bigint unsigned", "numeric(20,0)"},
		{"tinyint", "tinyint(1)", "smallint"},
		{"decimal", "decimal(18,2) unsigned", "decimal(18,2)"},
		{"datetime", "datetime", "timestamp without time zone"},
	} {
		got, err := pgType(column{kind: tc.kind, full: tc.full})
		if err != nil || got != tc.want {
			t.Errorf("%s: got %s, %v; want %s", tc.full, got, err, tc.want)
		}
	}
	if _, err := definition(column{kind: "bigint", full: "bigint unsigned", extra: "auto_increment"}); err == nil {
		t.Fatal("numeric identity must be rejected")
	}
	got, err := definition(column{name: "note", kind: "varchar", full: "varchar(30)", nullable: "NO", def: sql.NullString{String: "O'Brien", Valid: true}})
	if err != nil || !strings.Contains(got, "DEFAULT 'O''Brien'") {
		t.Fatalf("literal default: %s, %v", got, err)
	}
	if _, err := definition(column{kind: "timestamp", full: "timestamp", extra: "on update CURRENT_TIMESTAMP"}); err == nil {
		t.Fatal("unsupported extras must be rejected")
	}
	for _, tc := range []struct {
		src, wantSchema, wantTable string
		hasHslAktiv                bool
	}{
		{"log_daily_incentive", "insentive", "log_daily_incentive", false},
		{"leaderboard", "insentive", "leaderboard", false},
		{"tb_aktivitas", "master", "tb_aktivitas", false},
		{"tb_target", "master", "tb_target", false},
		{"tb_katcust", "master", "tb_katcust", false},
		{"tb_customer", "master", "tb_customer", false},
		{"tb_hslaktiv", "master", "tb_hslaktiv", true},
		{"tb_hslaktivitas", "master", "tb_hslaktiv", false},
		{"tb_hslaktivitas", "master", "tb_hslaktivitas", true},
		{"tb_audittrail", "audit", "tb_audittrail", false},
		{"tb_rencana", "inquiry", "tb_rencana", false},
		{"tb_rencana_det", "inquiry", "tb_rencana_det", false},
		{"tb_img", "inquiry", "tb_img", false},
		{"tb_cronkpi", "inquiry", "tb_cronkpi", false},
		{"report_insentive", "report", "report_insentive", false},
		{"report_performance_sales", "report", "report_performance_sales", false},
		{"tb_sumbercust", "public", "tb_sumbercust", false},
	} {
		s, tbl := targetSchemaAndTable(tc.src, tc.hasHslAktiv)
		if s != tc.wantSchema || tbl != tc.wantTable {
			t.Errorf("targetSchemaAndTable(%q, %v) = (%q, %q), want (%q, %q)", tc.src, tc.hasHslAktiv, s, tbl, tc.wantSchema, tc.wantTable)
		}
	}
}
