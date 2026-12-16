package handler

import (
	"net/http"
	"strconv"
	"strings"

	"friends-records/api/response"
	"friends-records/internal/httpx"
	"friends-records/internal/models/mysql"
	"friends-records/internal/token"

	"github.com/xuri/excelize/v2"
)

// AdminDataExport 为后台已有列表提供统一的标准 XLSX 导出。
func (h *Handler) AdminDataExport(tokens *token.Manager, kind string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if _, ok := adminActor(w, r, tokens); !ok {
			return
		}
		if r.Method != http.MethodGet {
			httpx.MethodNotAllowed(w, http.MethodGet)
			return
		}
		var filename, title, sheet string
		var headers []string
		var records [][]exportCell
		var widths []int
		switch kind {
		case "employees":
			items, err := h.Store.Employees(r.Context())
			if err != nil {
				fail(w, err, "员工表导出失败")
				return
			}
			filename, title, sheet, headers, widths = "员工档案.xlsx", "员工档案表", "员工档案", []string{"序号", "工号", "姓名", "部门", "岗位", "状态", "入职日期", "联系电话", "薪资"}, []int{48, 110, 90, 100, 100, 80, 95, 110, 90}
			for i, item := range items {
				records = append(records, []exportCell{exportInteger(itoa(i + 1)), exportText(item.EmployeeNo), exportText(item.Name), exportText(item.Department), exportText(item.Position), exportText(item.Status), exportText(item.JoinedOn), exportText(item.Mobile), exportNumber(item.SalaryValue)})
			}
		case "changes":
			items, err := h.Store.EmploymentChanges(r.Context())
			if err != nil {
				fail(w, err, "异动记录导出失败")
				return
			}
			items = filterChanges(items, r.URL.Query().Get("month"), r.URL.Query().Get("change_type"), r.URL.Query().Get("q"))
			filename, title, sheet, headers, widths = "人事异动记录.xlsx", "人事异动记录", "人事异动", []string{"序号", "工号", "姓名", "异动类型", "变更前", "变更后", "生效日期", "原因", "操作人"}, []int{48, 100, 90, 90, 120, 120, 95, 180, 90}
			for i, item := range items {
				records = append(records, []exportCell{exportInteger(itoa(i + 1)), exportText(item.EmployeeNo), exportText(item.Name), exportText(item.Type), exportText(item.Before), exportText(item.After), exportText(item.EffectiveOn), exportText(item.Reason), exportText(item.Operator)})
			}
		case "salary":
			items, err := h.Store.SalaryAdjustments(r.Context())
			if err != nil {
				fail(w, err, "调薪记录导出失败")
				return
			}
			items = filterSalary(items, r.URL.Query().Get("month"), r.URL.Query().Get("q"))
			filename, title, sheet, headers, widths = "调薪记录.xlsx", "调薪记录", "调薪记录", []string{"序号", "工号", "姓名", "调整前", "调整后", "调整金额", "生效日期", "原因", "操作人"}, []int{48, 100, 90, 90, 90, 90, 95, 180, 90}
			for i, item := range items {
				records = append(records, []exportCell{exportInteger(itoa(i + 1)), exportText(item.EmployeeNo), exportText(item.Name), exportNumber(item.Before), exportNumber(item.After), exportNumber(item.Increase), exportText(item.EffectiveOn), exportText(item.Reason), exportText(item.Operator)})
			}
		case "audit":
			items, err := h.Store.AuditLogs(r.Context())
			if err != nil {
				fail(w, err, "操作日志导出失败")
				return
			}
			filename, title, sheet, headers, widths = "操作日志.xlsx", "操作日志", "操作日志", []string{"序号", "时间", "操作人", "模块", "动作", "对象", "明细", "IP", "结果"}, []int{48, 145, 90, 100, 90, 150, 200, 120, 75}
			for i, item := range items {
				records = append(records, []exportCell{exportInteger(itoa(i + 1)), exportText(item.Time), exportText(item.Operator), exportText(item.Module), exportText(item.Action), exportText(item.Target), exportText(item.Detail), exportText(item.IP), exportText(item.Result)})
			}
		case "ledger":
			start, end, err := ledgerDateRange(r)
			if err != nil {
				httpx.Error(w, http.StatusBadRequest, err.Error())
				return
			}
			categoryID, err := ledgerCategoryID(r)
			if err != nil {
				httpx.Error(w, http.StatusBadRequest, err.Error())
				return
			}
			items, err := h.Store.LedgerRangeFiltered(r.Context(), start, end, categoryID)
			if err != nil {
				fail(w, err, "台账导出失败")
				return
			}
			filename = ledgerExportFilename(start, end)
			title, sheet, headers, widths = "台账流水", "台账流水", []string{"序号", "日期", "部门", "摘要", "对方单位/账户", "分类", "账户", "流入", "流出", "结存", "备注"}, []int{48, 95, 100, 180, 150, 100, 100, 90, 90, 90, 300}
			var cash exportCashFlow
			records, cash = ledgerExportRecords(items)
			if !ledgerAllHistory(start, end) {
				month := mysql.NormalizeMonth(start[:7])
				summary, err := h.monthlyProfitSummary(r.Context(), month)
				if err != nil {
					fail(w, err, "台账导出盈亏分配读取失败")
					return
				}
				if err := writeExcelXLSXWithExtraSheet(w, filename, title, sheet, headers, records, widths, func(file *excelize.File) error {
					if err := writeCashFlowRow(file, sheet, len(records)+4, cash, true); err != nil {
						return err
					}
					return appendLedgerProfitShareSheet(file, month, summary)
				}); err != nil {
					fail(w, err, title+"导出失败")
				}
				return
			}
		default:
			http.NotFound(w, r)
			return
		}
		if err := writeExcelXLSX(w, filename, title, sheet, headers, records, widths); err != nil {
			fail(w, err, title+"导出失败")
		}
	}
}

// 按实际查询月份命名，跨月和全部历史沿用通用文件名。
func ledgerExportFilename(start, end string) string {
	months := [...]string{"一", "二", "三", "四", "五", "六", "七", "八", "九", "十", "十一", "十二"}
	if len(start) >= 7 && strings.HasPrefix(end, start[:7]) {
		if month, err := strconv.Atoi(start[5:7]); err == nil && month >= 1 && month <= len(months) {
			return months[month-1] + "月台账.xlsx"
		}
	}
	return "台账流水.xlsx"
}

// 流水结存、总收支共用筛选后的明细，从零开始，不带入上月余额。
func ledgerExportRecords(items []response.LedgerRecord) ([][]exportCell, exportCashFlow) {
	records := make([][]exportCell, 0, len(items))
	var cash exportCashFlow
	for i, item := range items {
		income := exportCents(item.Income)
		cash.incomeCents += income
		cash.expenseCents += exportCents(item.Expense)
		// 只说明本次筛选内已入账的负交付，沿用入账时保存的档口和金额。
		const autoRemark = "档口月度核算自动入账"
		if income > 0 && strings.HasPrefix(item.Remark, autoRemark) &&
			(item.Category == "档口应收回款" || strings.HasSuffix(item.Summary, "档口应收回款")) {
			cash.receivableCents += income
			detail := strings.TrimPrefix(strings.TrimPrefix(item.Remark, autoRemark), "；")
			if detail != "" {
				cash.receivableDetails = append(cash.receivableDetails, detail)
			}
		}
		records = append(records, []exportCell{
			exportInteger(itoa(i + 1)), exportText(item.Date), exportText(item.Department),
			exportText(item.Summary), exportText(item.Counterparty), exportText(item.Category), exportText(item.Account),
			exportNumber(item.Income), exportNumber(item.Expense), exportNumber(mysql.Decimal(float64(cash.balanceCents()) / 100)),
			exportText(item.Remark),
		})
	}
	return records, cash
}

func itoa(value int) string { return strconv.Itoa(value) }
