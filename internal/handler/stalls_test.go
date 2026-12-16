package handler

import (
	"bytes"
	"strings"
	"testing"

	"friends-records/api/response"
	"friends-records/webassets"
)

func TestBuildSupplierCostMatrixCalculatesRowAndColumnTotals(t *testing.T) {
	stalls := []response.Stall{{ID: 1, Name: "档口A"}, {ID: 2, Name: "档口B"}}
	suppliers := []response.Supplier{{Name: "供应商甲"}, {Name: "供应商乙"}}
	items := []response.StallCostEntry{
		{ID: 1, StallID: 1, SupplierName: "供应商甲", IngredientAmount: "1.00", RiceOilAmount: "2.00"},
		{ID: 2, StallID: 2, SupplierName: "供应商甲", IngredientAmount: "4.00", RiceOilAmount: "0.00"},
		{ID: 3, StallID: 1, SupplierName: "供应商乙", IngredientAmount: "5.00", RiceOilAmount: "0.00"},
	}

	columns, rows, entryCount, grandTotal := buildSupplierCostMatrix(stalls, suppliers, items)

	if entryCount != 3 || grandTotal != "12.00" {
		t.Fatalf("明细数或总计错误，明细=%d，总计=%s", entryCount, grandTotal)
	}
	if columns[0].TotalAmount != "8.00" || columns[1].TotalAmount != "4.00" {
		t.Fatalf("档口列汇总错误，A=%s，B=%s", columns[0].TotalAmount, columns[1].TotalAmount)
	}
	if rows[0].TotalAmount != "7.00" || rows[1].TotalAmount != "5.00" {
		t.Fatalf("供货商行汇总错误，甲=%s，乙=%s", rows[0].TotalAmount, rows[1].TotalAmount)
	}
	if rows[0].Cells[0].TotalAmount != "3.00" || rows[0].Cells[0].RiceOilAmount != "2.00" {
		t.Fatalf("交叉格成本拆分错误，合计=%s，米油=%s", rows[0].Cells[0].TotalAmount, rows[0].Cells[0].RiceOilAmount)
	}
}

func TestBuildSupplierCostMatrixExcludesRiceOilReferenceFromTotals(t *testing.T) {
	stalls := []response.Stall{{ID: 1, Name: "档口A"}, {ID: 2, Name: "档口B"}}
	suppliers := []response.Supplier{{Name: "供应商甲"}, {Name: "米油"}}
	items := []response.StallCostEntry{
		{ID: 1, StallID: 1, SupplierName: "供应商甲", IngredientAmount: "10.00"},
		{ID: 2, StallID: 1, SupplierName: "米油", RiceOilAmount: "2.00"},
		{ID: 3, StallID: 2, SupplierName: "米油", RiceOilAmount: "3.00"},
	}

	columns, rows, _, grandTotal := buildSupplierCostMatrix(stalls, suppliers, items)

	if grandTotal != "10.00" || columns[0].TotalAmount != "10.00" || columns[1].TotalAmount != "0.00" {
		t.Fatalf("米油领用不应进入合计，档口A=%s，档口B=%s，总计=%s", columns[0].TotalAmount, columns[1].TotalAmount, grandTotal)
	}
	if !rows[1].ReferenceOnly || rows[1].Cells[0].TotalAmount != "2.00" || rows[1].Cells[1].TotalAmount != "3.00" {
		t.Fatalf("米油领用明细应保留展示：%+v", rows[1])
	}
}

func TestSettlementResultsTemplate(t *testing.T) {
	tpl, err := webassets.Templates()
	if err != nil {
		t.Fatal(err)
	}
	data := StallMonthlyPageData{Month: "2026-11", Keyword: "S15", ActiveMenu: "stall-monthly",
		Summary: response.StallSummary{DistributableBalance: "12345.67", TableTotals: response.StallTableTotals{Remaining: "-48.40"}},
		Stalls:  []response.Stall{{ID: 15, StallNo: "S15", Remaining: "-48.40"}},
	}
	var out bytes.Buffer
	if err := tpl.ExecuteTemplate(&out, "settlement-results", data); err != nil {
		t.Fatal(err)
	}
	result := out.String()
	if !strings.Contains(result, "¥12,345.67") || !strings.Contains(result, "筛选小计") || strings.Count(result, "-48.40") != 2 || strings.Contains(result, "<form") {
		t.Error("局部刷新应只包含整月汇总与筛选明细，并保留负交付金额")
	}
	for _, posted := range []bool{false, true} {
		out.Reset()
		data.Expenses.LedgerPosted = posted
		if err := tpl.ExecuteTemplate(&out, "stall_settlement.html", data); err != nil {
			t.Fatal(err)
		}
		page := out.String()
		if strings.Contains(page, "立即保存") || strings.Contains(page, "data-post-monthly-expenses") == posted || strings.Contains(page, "data-revoke-monthly-expenses") != posted {
			t.Errorf("经营收支操作与入账状态不符，已入账=%t", posted)
		}
	}
}
