package mysql

import (
	"context"
	"fmt"
	"math"
	"strings"
	"time"

	"friends-records/api/response"
	"friends-records/internal/apperror"
)

// LedgerOptions 列表只读分类，打开录入框时再加载资金账户和部门。
func (s *Store) LedgerOptions(ctx context.Context, forEntry bool) (map[string][]MiniOption, error) {
	queries := map[string]string{
		"categories": `SELECT id,name,direction,0,'','' FROM ledger_categories WHERE enabled=1 ORDER BY direction='expense',sort_order,id`,
	}
	if forEntry {
		queries["accounts"] = `SELECT id,name,'',0,account_type,COALESCE(remark,'') FROM ledger_accounts WHERE enabled=1 ORDER BY id`
		queries["departments"] = departmentOptionsQuery
	}
	return s.readOptions(ctx, queries)
}

// LedgerClosingBalance 期末结存包含账户期初和往期流水，不参与当月结余计算。
func (s *Store) LedgerClosingBalance(ctx context.Context, end string) (string, error) {
	if err := s.ready(); err != nil {
		return "", err
	}
	var amount float64
	err := s.DB.QueryRowContext(ctx, `SELECT COALESCE((SELECT SUM(opening_balance) FROM ledger_accounts),0)
		+ COALESCE(SUM(IF(direction='income',amount,-amount)),0)
		FROM ledger_entries WHERE active=1 AND occurred_on<DATE_ADD(?,INTERVAL 1 DAY)`, end).Scan(&amount)
	if err != nil {
		return "", apperror.Wrap(err, "读取期末结存失败")
	}
	return Money(amount), nil
}

func (s *Store) Ledger(ctx context.Context, month string) ([]response.LedgerRecord, error) {
	month = NormalizeMonth(month)
	start, end := MonthDateRange(month)
	return s.LedgerRange(ctx, start, end)
}

// LedgerRange 查询指定日期区间内的启用台账，结束日期按自然日包含。
func (s *Store) LedgerRange(ctx context.Context, start, end string) ([]response.LedgerRecord, error) {
	return s.LedgerRangeFiltered(ctx, start, end, 0)
}

// LedgerRangeFiltered 查询日期区间内的启用台账，可按收支分类筛选。
func (s *Store) LedgerRangeFiltered(ctx context.Context, start, end string, categoryID uint64) ([]response.LedgerRecord, error) {
	records, _, err := s.LedgerStatement(ctx, start, end, categoryID)
	return records, err
}

type LedgerTotals struct {
	Income, Expense, Net, Conrad string
	IncomeCount, ExpenseCount    int
}

// LedgerStatement 按分累计正在展示的流水，逐行余额、页头和表尾使用同一批数据。
func (s *Store) LedgerStatement(ctx context.Context, start, end string, categoryID uint64) ([]response.LedgerRecord, LedgerTotals, error) {
	if err := s.ready(); err != nil {
		return nil, LedgerTotals{}, err
	}
	// 台账流水、列表合计和结存采用同一口径，康莱德抽点作为实际支出一并纳入。
	query := `SELECT l.id,DATE_FORMAT(l.occurred_on,'%Y-%m-%d'),COALESCE(d.name,''),l.summary,l.counterparty,DATE_FORMAT(l.occurred_on,'%c月'),a.name,COALESCE(c.name,''),l.direction,l.amount,COALESCE(l.remark,''),l.voucher_no,COALESCE(pb.id,COALESCE((SELECT pi.payroll_batch_id FROM payroll_items pi WHERE pi.ledger_entry_id=l.id LIMIT 1),0)),COALESCE((SELECT pse.payroll_type FROM payroll_settlement_entries pse WHERE pse.ledger_entry_id=l.id LIMIT 1),'') FROM ledger_entries l JOIN ledger_accounts a ON a.id=l.account_id LEFT JOIN departments d ON d.id=l.department_id LEFT JOIN ledger_categories c ON c.id=l.category_id LEFT JOIN payroll_batches pb ON pb.ledger_entry_id=l.id WHERE l.active=1 AND l.occurred_on>=? AND l.occurred_on<DATE_ADD(?,INTERVAL 1 DAY)`
	args := []any{start, end}
	if categoryID != 0 {
		query += ` AND l.category_id=?`
		args = append(args, categoryID)
	}
	// 同一筛选范围内先展示流入，再展示流出；同类流水仍按日期和入账顺序排列。
	query += ` ORDER BY CASE WHEN l.direction='income' THEN 0 ELSE 1 END,l.occurred_on,l.id`
	rows, err := s.DB.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, LedgerTotals{}, apperror.Wrap(err, "查询台账流水失败")
	}
	defer rows.Close()
	result := make([]response.LedgerRecord, 0)
	var totals LedgerTotals
	var income, expense, conrad int64
	for rows.Next() {
		var v response.LedgerRecord
		var direction string
		var amount float64
		if err := rows.Scan(&v.ID, &v.Date, &v.Department, &v.Summary, &v.Counterparty, &v.Month, &v.Account, &v.Category, &direction, &amount, &v.Remark, &v.VoucherNo, &v.PayrollBatchID, &v.PayrollType); err != nil {
			return nil, LedgerTotals{}, apperror.Wrap(err, "读取台账流水失败")
		}
		// 兼容已确认入账的旧摘要，展示口径与新入账保持一致。
		v.Summary = strings.ReplaceAll(v.Summary, "卡机扣康莱德后营业收入", "学校卡机营业收入")
		v.No = len(result) + 1
		cents := int64(math.Round(amount * 100))
		if direction == "income" {
			v.Income, v.Expense = Money(amount), "—"
			income += cents
			totals.IncomeCount++
		} else {
			v.Income, v.Expense = "—", Money(amount)
			expense += cents
			totals.ExpenseCount++
			if strings.Contains(v.Category, "康莱德") || strings.Contains(v.Summary, "康莱德") {
				conrad += cents
			}
		}
		v.Balance = Money(float64(income-expense) / 100)
		result = append(result, v)
	}
	if err := rows.Err(); err != nil {
		return nil, LedgerTotals{}, apperror.Wrap(err, "遍历台账流水失败")
	}
	totals.Income, totals.Expense = Money(float64(income)/100), Money(float64(expense)/100)
	totals.Net, totals.Conrad = Money(float64(income-expense)/100), Money(float64(conrad)/100)
	return result, totals, nil
}

func (s *Store) LedgerSummary(ctx context.Context, month string) (response.LedgerSummary, error) {
	month = NormalizeMonth(month)
	start, end := MonthDateRange(month)
	return s.LedgerSummaryRange(ctx, start, end)
}

// LedgerSummaryRange 统计日期区间，同时保留所选起始年份的年度指标。
func (s *Store) LedgerSummaryRange(ctx context.Context, start, end string) (response.LedgerSummary, error) {
	return s.LedgerSummaryRangeFiltered(ctx, start, end, 0)
}

// LedgerSummaryRangeFiltered 统计日期区间和年度指标，可按收支分类筛选。
func (s *Store) LedgerSummaryRangeFiltered(ctx context.Context, start, end string, categoryID uint64) (response.LedgerSummary, error) {
	if err := s.ready(); err != nil {
		return response.LedgerSummary{}, err
	}
	year := start[:4]
	allHistory := start == "1000-01-01" && end == "9998-12-31"
	if allHistory {
		year = time.Now().Format("2006")
	}
	var v response.LedgerSummary
	var mi, me, balance, conrad, yi, ye, maxi, maxe float64
	// 兼容旧流水按摘要入账的情况，分类或摘要标注康莱德的支出既纳入总额，也保留单独统计。
	query := `SELECT
		COALESCE(SUM(CASE WHEN l.occurred_on>=? AND l.occurred_on<DATE_ADD(?,INTERVAL 1 DAY) AND l.direction='income' THEN l.amount ELSE 0 END),0),
		COALESCE(SUM(CASE WHEN l.occurred_on>=? AND l.occurred_on<DATE_ADD(?,INTERVAL 1 DAY) AND l.direction='expense' THEN l.amount ELSE 0 END),0),
		COALESCE((SELECT SUM(opening_balance) FROM ledger_accounts),0)+COALESCE(SUM(CASE WHEN l.occurred_on<DATE_ADD(?,INTERVAL 1 DAY) THEN IF(l.direction='income',l.amount,-l.amount) ELSE 0 END),0),
		COALESCE(SUM(CASE WHEN l.occurred_on<DATE_ADD(?,INTERVAL 1 DAY) AND l.direction='expense' AND (COALESCE(c.name,'') LIKE '%康莱德%' OR l.summary LIKE '%康莱德%') THEN l.amount ELSE 0 END),0),
		COALESCE(SUM(CASE WHEN YEAR(l.occurred_on)=? AND l.direction='income' THEN l.amount ELSE 0 END),0),
		COALESCE(SUM(CASE WHEN YEAR(l.occurred_on)=? AND l.direction='expense' THEN l.amount ELSE 0 END),0),
		COALESCE(MAX(CASE WHEN YEAR(l.occurred_on)=? AND l.direction='income' THEN l.amount END),0),
		COALESCE(MAX(CASE WHEN YEAR(l.occurred_on)=? AND l.direction='expense' THEN l.amount END),0),
		COALESCE(SUM(YEAR(l.occurred_on)=?),0)
		FROM ledger_entries l LEFT JOIN ledger_categories c ON c.id=l.category_id WHERE l.active=1`
	args := []any{start, end, start, end, end, end, year, year, year, year, year}
	if categoryID != 0 {
		query += ` AND l.category_id=?`
		args = append(args, categoryID)
	}
	err := s.DB.QueryRowContext(ctx, query, args...).Scan(&mi, &me, &balance, &conrad, &yi, &ye, &maxi, &maxe, &v.EntryCount)
	if err != nil {
		return response.LedgerSummary{}, apperror.Wrap(err, "统计台账数据失败")
	}
	v.Month = start[:7]
	v.Period = start + " 至 " + end
	if allHistory {
		v.Month = "全部"
		v.Period = "全部历史记录"
	}
	v.MonthIncome, v.MonthExpense, v.MonthNet, v.CurrentBalance = Money(mi), Money(me), Money(mi-me), Money(balance)
	v.ListIncome, v.ListExpense, v.ListNet = v.MonthIncome, v.MonthExpense, v.MonthNet
	v.ConradExpense = Money(conrad)
	v.YearIncome, v.YearExpense, v.YearNet, v.MaxIncome, v.MaxExpense = Money(yi), Money(ye), Money(yi-ye), Money(maxi), Money(maxe)
	return v, nil
}

func (s *Store) LedgerTrend(ctx context.Context, year int) ([]response.TrendMonth, error) {
	return s.LedgerTrendFiltered(ctx, year, 0)
}

// LedgerTrendFiltered 查询年度趋势，可按收支分类筛选。
func (s *Store) LedgerTrendFiltered(ctx context.Context, year int, categoryID uint64) ([]response.TrendMonth, error) {
	if err := s.ready(); err != nil {
		return nil, err
	}
	query := `SELECT MONTH(occurred_on),COALESCE(SUM(IF(direction='income',amount,0)),0),COALESCE(SUM(IF(direction='expense',amount,0)),0) FROM ledger_entries WHERE YEAR(occurred_on)=? AND active=1`
	args := []any{year}
	if categoryID != 0 {
		query += ` AND category_id=?`
		args = append(args, categoryID)
	}
	query += ` GROUP BY MONTH(occurred_on)`
	rows, err := s.DB.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, apperror.Wrap(err, "查询年度收支趋势失败")
	}
	defer rows.Close()
	type pair struct{ income, expense float64 }
	values := make(map[int]pair)
	max := 0.0
	for rows.Next() {
		var month int
		var v pair
		if err := rows.Scan(&month, &v.income, &v.expense); err != nil {
			return nil, apperror.Wrap(err, "读取年度收支趋势失败")
		}
		values[month] = v
		if v.income > max {
			max = v.income
		}
		if v.expense > max {
			max = v.expense
		}
	}
	if err := rows.Err(); err != nil {
		return nil, apperror.Wrap(err, "遍历年度收支趋势失败")
	}
	result := make([]response.TrendMonth, 0, 12)
	for month := 1; month <= 12; month++ {
		v := values[month]
		ip, ep := 0, 0
		if max > 0 {
			ip = int(math.Round(v.income / max * 100))
			ep = int(math.Round(v.expense / max * 100))
		}
		result = append(result, response.TrendMonth{Month: fmt.Sprintf("%d月", month), Income: Money(v.income), Expense: Money(v.expense), IncomePercent: ip, ExpensePercent: ep})
	}
	return result, nil
}

func LedgerYear(month string) int {
	value, _ := time.Parse("2006-01", NormalizeMonth(month))
	return value.Year()
}

// MonthDateRange 将月份转换为包含首尾日期的区间。
func MonthDateRange(month string) (string, string) {
	month = NormalizeMonth(month)
	startTime, _ := time.Parse("2006-01", month)
	return startTime.Format("2006-01-02"), startTime.AddDate(0, 1, -1).Format("2006-01-02")
}

// NormalizeDateRange 校验并补全日期区间；只填写一端时按单日查询。
func NormalizeDateRange(start, end string) (string, string, error) {
	if start == "" && end == "" {
		defaultStart, defaultEnd := MonthDateRange(time.Now().Format("2006-01"))
		return defaultStart, defaultEnd, nil
	}
	if start == "" {
		start = end
	}
	if end == "" {
		end = start
	}
	startTime, startErr := time.Parse("2006-01-02", start)
	endTime, endErr := time.Parse("2006-01-02", end)
	if startErr != nil || endErr != nil || startTime.Year() < 1000 || startTime.Year() > 9998 || endTime.Year() < 1000 || endTime.Year() > 9998 {
		return "", "", fmt.Errorf("日期格式应为YYYY-MM-DD")
	}
	if startTime.After(endTime) {
		return "", "", fmt.Errorf("开始日期不能晚于结束日期")
	}
	return start, end, nil
}
