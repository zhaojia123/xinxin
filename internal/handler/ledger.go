package handler

import (
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"friends-records/api/response"
	"friends-records/internal/httpx"
	"friends-records/internal/models/mysql"
)

type LedgerPageData struct {
	ActiveMenu              string
	Records                 []response.LedgerRecord
	Totals                  mysql.LedgerTotals
	ClosingBalance          string
	FilterMonth, Start, End string
	AllHistory              bool
	ExportURL               string
	CategoryID              uint64
	Categories              []mysql.MiniOption
}

func ledgerDateRange(r *http.Request) (string, string, error) {
	query := r.URL.Query()
	if query.Get("all") == "1" {
		return "1000-01-01", "9998-12-31", nil
	}
	start, end := query.Get("start_date"), query.Get("end_date")
	if start == "" && end == "" && query.Get("month") != "" {
		start, end = mysql.MonthDateRange(query.Get("month"))
	}
	if start == "" && end == "" {
		start, end = mysql.MonthDateRange(time.Now().Format("2006-01"))
		return start, end, nil
	}
	return mysql.NormalizeDateRange(start, end)
}

func ledgerAllHistory(start, end string) bool {
	return start == "1000-01-01" && end == "9998-12-31"
}

func ledgerCategoryID(r *http.Request) (uint64, error) {
	value := r.URL.Query().Get("category_id")
	if value == "" {
		return 0, nil
	}
	id, err := strconv.ParseUint(value, 10, 64)
	if err != nil {
		return 0, fmt.Errorf("收支分类参数不正确")
	}
	return id, nil
}

func (h *Handler) LedgerPage(w http.ResponseWriter, r *http.Request) {
	if !getOnly(w, r) {
		return
	}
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
	records, totals, err := h.Store.LedgerStatement(r.Context(), start, end, categoryID)
	if err != nil {
		fail(w, err, "台账流水读取失败")
		return
	}
	options, err := h.Store.LedgerOptions(r.Context(), false)
	if err != nil {
		fail(w, err, "台账分类读取失败")
		return
	}
	data := ledgerPageFilters(start, end, categoryID)
	// 仅在当前页面省略重复的自动入账字样，保留每笔备注和原始导出内容。
	for i := range records {
		row := &records[i]
		const auto = "档口月度核算自动入账"
		if row.Remark == auto || strings.HasPrefix(row.Remark, auto+"；") {
			row.Remark = strings.TrimPrefix(strings.TrimPrefix(row.Remark, auto), "；")
			row.Summary = strings.TrimPrefix(row.Summary, data.FilterMonth)
		}
	}
	data.Records, data.Totals, data.Categories = records, totals, options["categories"]
	// 单项分类不代表整个账户，不混入账户期初和其他分类。
	if categoryID == 0 {
		data.ClosingBalance, err = h.Store.LedgerClosingBalance(r.Context(), end)
		if err != nil {
			fail(w, err, "期末结存读取失败")
			return
		}
	}
	h.render(w, "ledger.html", data)
}

// 使用页面实际查询的日期和分类生成导出地址。
func ledgerPageFilters(start, end string, categoryID uint64) LedgerPageData {
	data := LedgerPageData{ActiveMenu: "ledger", CategoryID: categoryID, AllHistory: ledgerAllHistory(start, end)}
	query := url.Values{}
	if categoryID != 0 {
		query.Set("category_id", strconv.FormatUint(categoryID, 10))
	}
	if data.AllHistory {
		query.Set("all", "1")
	} else if first, last := mysql.MonthDateRange(start[:7]); start == first && end == last {
		data.FilterMonth = start[:7]
		query.Set("month", data.FilterMonth)
	} else {
		data.Start, data.End = start, end
		query.Set("start_date", start)
		query.Set("end_date", end)
	}
	data.ExportURL = "/admin/ledger/export?" + query.Encode()
	return data
}

func (h *Handler) LedgerAPI(w http.ResponseWriter, r *http.Request) {
	if !getOnly(w, r) {
		return
	}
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
	records, err := h.Store.LedgerRangeFiltered(r.Context(), start, end, categoryID)
	if err != nil {
		fail(w, err, "台账流水读取失败")
		return
	}
	summary, err := h.Store.LedgerSummaryRangeFiltered(r.Context(), start, end, categoryID)
	if err != nil {
		fail(w, err, "台账统计读取失败")
		return
	}
	year := time.Now().Year()
	if !ledgerAllHistory(start, end) {
		year = mysql.LedgerYear(start[:7])
	}
	trend, err := h.Store.LedgerTrendFiltered(r.Context(), year, categoryID)
	if err != nil {
		fail(w, err, "年度趋势读取失败")
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]any{"records": records, "summary": summary, "trend": trend, "category_id": categoryID})
}
