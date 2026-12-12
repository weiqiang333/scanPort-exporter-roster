package source

import (
	"reflect"
	"testing"

	"scanroster/internal/model"
	"scanroster/internal/roster"
)

func TestApplyRowFilter(t *testing.T) {
	tables := []table{{
		header: []string{"公网 IP", "账号 / 地域 / 资源", "用途"},
		rows: [][]string{
			{"1.1.1.1", "阿里云 ALB / 账号C / cn-hk / alb-x", "alb-x"},
			{"2.2.2.2", "ECS / 账号C / cn-hk / nginx", "nginx"},
			{"3.3.3.3", "AWS EC2 / AWS账号C / ap-east-1 / box", "box"},
			{"4.4.4.4", "NAT / 账号A / cn-hk / gw", "gw"},
			{"5.5.5.5", "owlproxy", "owlproxy"},
		},
	}}
	f := roster.RowFilter{Column: "账号.*", ContainsAny: []string{"阿里云", "ECS /", "AWS "}}
	got, err := applyRowFilter(tables, f)
	if err != nil {
		t.Fatalf("applyRowFilter: %v", err)
	}
	want := [][]string{
		{"1.1.1.1", "阿里云 ALB / 账号C / cn-hk / alb-x", "alb-x"},
		{"2.2.2.2", "ECS / 账号C / cn-hk / nginx", "nginx"},
		{"3.3.3.3", "AWS EC2 / AWS账号C / ap-east-1 / box", "box"},
	}
	if !reflect.DeepEqual(got[0].rows, want) {
		t.Errorf("rows = %v, want %v", got[0].rows, want)
	}
}

func TestApplyRowFilterDisabled(t *testing.T) {
	tables := []table{{header: []string{"ip"}, rows: [][]string{{"1.1.1.1"}}}}
	got, err := applyRowFilter(tables, roster.RowFilter{})
	if err != nil || !reflect.DeepEqual(got, tables) {
		t.Errorf("empty filter should pass through, got %v err %v", got, err)
	}
}

func TestApplyRowFilterNoMatchingHeader(t *testing.T) {
	tables := []table{{header: []string{"ip", "用途"}, rows: [][]string{{"1.1.1.1", "x"}}}}
	f := roster.RowFilter{Column: "账号.*", ContainsAny: []string{"阿里云"}}
	got, err := applyRowFilter(tables, f)
	if err != nil || !reflect.DeepEqual(got, tables) {
		t.Errorf("table without filter column should pass through, got %v err %v", got, err)
	}
}

func TestApplyRowFilterInvalidRegex(t *testing.T) {
	f := roster.RowFilter{Column: "账号(", ContainsAny: []string{"阿里云"}}
	if _, err := applyRowFilter(nil, f); err == nil {
		t.Error("expected error for invalid regex")
	}
}

func TestTakeWord(t *testing.T) {
	long := "alb-app-v2-sd-waf-prod-0001 / DNS快照：alb-x.cn-hongkong.alb.aliyuncsslbintl.com"
	cases := []struct{ in, mode, want string }{
		{long, "last_word", "DNS快照：alb-x.cn-hongkong.alb.aliyuncsslbintl.com"},
		{long, "first_word", "alb-app-v2-sd-waf-prod-0001"},
		{"NAT 公网网关", "last_word", "公网网关"},
		{"aliyun-hk-nginx", "last_word", "aliyun-hk-nginx"},
		{"", "last_word", ""},
		{"a b c", "", "a b c"},
	}
	for _, c := range cases {
		if got := takeWord(c.in, c.mode); got != c.want {
			t.Errorf("takeWord(%q,%q) = %q, want %q", c.in, c.mode, got, c.want)
		}
	}
}

func TestNodesFromTablesWithRules(t *testing.T) {
	tables := []table{{
		header: []string{"公网 IP", "账号 / 地域 / 资源", "用途"},
		rows: [][]string{
			{"1.1.1.1", "阿里云 ALB / 账号C / cn-hk / alb-x", "alb-x / DNS快照：alb-x.example.com"},
			{"4.4.4.4", "NAT / 账号A / cn-hk / gw", "NAT 公网网关"},
		},
	}}
	cfg := roster.SourceConfig{
		Name:      "wiki",
		Columns:   map[string]roster.Match{"node_ip": {Names: []string{"公网 IP"}}, "hostname": {Names: []string{"用途"}}},
		RowFilter: roster.RowFilter{Column: "账号.*", ContainsAny: []string{"阿里云", "ECS /", "AWS "}},
		Hostname:  roster.HostnameRule{Take: "last_word"},
	}
	got, err := nodesFromTablesWithRules(tables, cfg, roster.Defaults{Ports: "22,80"})
	if err != nil {
		t.Fatalf("nodesFromTablesWithRules: %v", err)
	}
	want := []model.Node{{NodeIP: "1.1.1.1", Hostname: "DNS快照：alb-x.example.com", Ports: "22,80"}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("nodes = %v, want %v", got, want)
	}
}
