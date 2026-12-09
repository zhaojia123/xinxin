package mysql

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"strings"

	"friends-records/api/request"
	"friends-records/api/response"
	"friends-records/internal/apperror"
)

type monthlyExpenseRow struct {
	water, electricity, socialInsurance, disinfection, privatePurchase float64
	waterLedger, electricityLedger                                     sql.NullInt64
	socialInsuranceLedger, disinfectionLedger, privatePurchaseLedger   sql.NullInt64
	conradLedger, cardIncomeLedger, huilaimiIncomeLedger               sql.NullInt64
}

func (s *Store) payrollAmount(ctx context.Context, queryer interface {
	QueryRowContext(context.Context, string, ...any) *sql.Row
}, month string) (float64, error) {
	var amount float64
	// 月度核算需要反映当前已保存的实发工资，不能等到汇总入账后才更新。
	// net_salary 已包含手动实发覆盖；特殊员工工资尚未入账时同样要计入当月人工成本。
	err := queryer.QueryRowContext(ctx, `SELECT
		COALESCE((SELECT SUM(i.net_salary) FROM payroll_items i JOIN payroll_batches b ON b.id=i.payroll_batch_id WHERE b.payroll_month=? AND b.status<>'cancelled'),0)
		+ COALESCE((SELECT SUM(s.amount) FROM special_payroll_records s WHERE s.payroll_month=?),0)`, month+"-01", month+"-01").Scan(&amount)
	if err != nil {
		return 0, apperror.Wrap(err, "统计当月工资失败")
	}
	return amount, nil
}

func (s *Store) MonthlyOperatingExpense(ctx context.Context, month string) (response.StallMonthlyExpense, error) {
	if err := s.ready(); err != nil {
		return response.StallMonthlyExpense{}, err
	}
	month = NormalizeMonth(month)
	automatic, err := s.payrollAmount(ctx, s.DB, month)
	if err != nil {
		return response.StallMonthlyExpense{}, err
	}
	v := response.StallMonthlyExpense{Month: month, WaterAmount: "0.00", ElectricityAmount: "0.00", SocialInsuranceAmount: "0.00", DisinfectionAmount: "0.00", PrivatePurchaseAmount: "0.00", AutomaticPayrollAmount: Decimal(automatic)}
	var row monthlyExpenseRow
	err = s.DB.QueryRowContext(ctx, `SELECT water_amount,electricity_amount,social_insurance_amount,disinfection_amount,private_purchase_amount,water_ledger_entry_id,electricity_ledger_entry_id,social_insurance_ledger_entry_id,disinfection_ledger_entry_id,private_purchase_ledger_entry_id,conrad_ledger_entry_id,card_income_ledger_entry_id,huilaimi_income_ledger_entry_id FROM stall_monthly_expenses WHERE expense_month=?`, month+"-01").Scan(&row.water, &row.electricity, &row.socialInsurance, &row.disinfection, &row.privatePurchase, &row.waterLedger, &row.electricityLedger, &row.socialInsuranceLedger, &row.disinfectionLedger, &row.privatePurchaseLedger, &row.conradLedger, &row.cardIncomeLedger, &row.huilaimiIncomeLedger)
	if errors.Is(err, sql.ErrNoRows) {
		v.PayrollAmount, v.TotalAmount = Decimal(automatic), Decimal(automatic)
		return v, nil
	}
	if err != nil {
		return response.StallMonthlyExpense{}, apperror.Wrap(err, "读取当月经营支出失败")
	}
	if err := s.DB.QueryRowContext(ctx, `SELECT COALESCE(special_expenses_json,'') FROM stall_monthly_expenses WHERE expense_month=?`, month+"-01").Scan(&v.SpecialExpensesJSON); err != nil {
		return v, err
	}
	v.WaterAmount, v.ElectricityAmount = Decimal(row.water), Decimal(row.electricity)
	if err := s.DB.QueryRowContext(ctx, `SELECT COALESCE(special_receipts_json,'') FROM stall_monthly_expenses WHERE expense_month=?`, month+"-01").Scan(&v.SpecialReceiptsJSON); err != nil {
		return v, err
	}
	v.SocialInsuranceAmount, v.DisinfectionAmount, v.PrivatePurchaseAmount = Decimal(row.socialInsurance), Decimal(row.disinfection), Decimal(row.privatePurchase)
	// 人工成本始终取工资明细的实发合计，避免旧版月度手工覆盖掩盖临时工工资。
	v.PayrollAmount = Decimal(automatic)
	if err := s.DB.QueryRowContext(ctx, `SELECT special_subsidy_amount,special_subsidy_remark,special_receipt_remark,special_receipt_amount,insurance_amount,school_fine_amount FROM stall_monthly_expenses WHERE expense_month=?`, month+"-01").Scan(&v.SpecialSubsidyAmount, &v.SpecialSubsidyRemark, &v.SpecialReceiptRemark, &v.SpecialReceiptAmount, &v.InsuranceAmount, &v.SchoolFineAmount); err != nil {
		return v, err
	}
	v.TotalAmount = Decimal(row.water + row.electricity + row.socialInsurance + row.disinfection + row.privatePurchase + stallNumber(v.PayrollAmount))
	v.LedgerPosted = row.waterLedger.Valid || row.electricityLedger.Valid || row.socialInsuranceLedger.Valid || row.disinfectionLedger.Valid || row.privatePurchaseLedger.Valid || row.conradLedger.Valid || row.cardIncomeLedger.Valid || row.huilaimiIncomeLedger.Valid
	v.TotalAmount = Decimal(stallNumber(v.TotalAmount) + stallNumber(v.InsuranceAmount) + stallNumber(v.SchoolFineAmount) + stallNumber(v.SpecialSubsidyAmount))
	return v, nil
}

func (s *Store) SaveMonthlyOperatingExpense(ctx context.Context, actor uint64, input request.StallMonthlyExpenseInput) error {
	if err := s.ready(); err != nil {
		return err
	}
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return apperror.Wrap(err, "开始保存经营支出事务失败")
	}
	defer tx.Rollback()
	// 防御性处理：即使调用方遗漏校验，空水电也按0写入 DECIMAL 列。
	if strings.TrimSpace(input.WaterAmount) == "" {
		input.WaterAmount = "0"
	}
	if strings.TrimSpace(input.ElectricityAmount) == "" {
		input.ElectricityAmount = "0"
	}
	if strings.TrimSpace(input.SocialInsuranceAmount) == "" {
		input.SocialInsuranceAmount = "0"
	}
	if strings.TrimSpace(input.DisinfectionAmount) == "" {
		input.DisinfectionAmount = "0"
	}
	if strings.TrimSpace(input.PrivatePurchaseAmount) == "" {
		input.PrivatePurchaseAmount = "0"
	}
	var row monthlyExpenseRow
	err = tx.QueryRowContext(ctx, `SELECT water_amount,electricity_amount,social_insurance_amount,disinfection_amount,private_purchase_amount,water_ledger_entry_id,electricity_ledger_entry_id,social_insurance_ledger_entry_id,disinfection_ledger_entry_id,private_purchase_ledger_entry_id,conrad_ledger_entry_id,card_income_ledger_entry_id,huilaimi_income_ledger_entry_id FROM stall_monthly_expenses WHERE expense_month=? FOR UPDATE`, input.Month+"-01").Scan(&row.water, &row.electricity, &row.socialInsurance, &row.disinfection, &row.privatePurchase, &row.waterLedger, &row.electricityLedger, &row.socialInsuranceLedger, &row.disinfectionLedger, &row.privatePurchaseLedger, &row.conradLedger, &row.cardIncomeLedger, &row.huilaimiIncomeLedger)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return apperror.Wrap(err, "锁定经营支出失败")
	}
	if (row.waterLedger.Valid && stallNumber(input.WaterAmount) != row.water) || (row.electricityLedger.Valid && stallNumber(input.ElectricityAmount) != row.electricity) || (row.socialInsuranceLedger.Valid && stallNumber(input.SocialInsuranceAmount) != row.socialInsurance) || (row.disinfectionLedger.Valid && stallNumber(input.DisinfectionAmount) != row.disinfection) || (row.privatePurchaseLedger.Valid && stallNumber(input.PrivatePurchaseAmount) != row.privatePurchase) {
		return MiniInputError{"已入账的经营支出不能修改；人工成本按工资表实发金额自动汇总"}
	}
	// 保留字段兼容旧数据，但保存水电时清除旧版工资覆盖值。
	if strings.TrimSpace(input.SpecialSubsidyAmount) == "" {
		input.SpecialSubsidyAmount = "0"
	}
	if strings.TrimSpace(input.SpecialReceiptAmount) == "" {
		input.SpecialReceiptAmount = "0"
	}

	if row.waterLedger.Valid || row.electricityLedger.Valid || row.cardIncomeLedger.Valid || row.huilaimiIncomeLedger.Valid {
		return MiniInputError{"已入账，请先撤销入账后修改"}
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO stall_monthly_expenses(expense_month,water_amount,electricity_amount,social_insurance_amount,disinfection_amount,private_purchase_amount,manual_payroll_amount) VALUES(?,?,?,?,?,?,NULL) ON DUPLICATE KEY UPDATE water_amount=VALUES(water_amount),electricity_amount=VALUES(electricity_amount),social_insurance_amount=VALUES(social_insurance_amount),disinfection_amount=VALUES(disinfection_amount),private_purchase_amount=VALUES(private_purchase_amount),manual_payroll_amount=NULL`, input.Month+"-01", input.WaterAmount, input.ElectricityAmount, input.SocialInsuranceAmount, input.DisinfectionAmount, input.PrivatePurchaseAmount); err != nil {
		return apperror.Wrap(err, "保存经营支出失败")
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO audit_logs(admin_user_id,module,action,target_type,target_text,detail) VALUES(?,?,?,?,?,?)`, actor, "stalls", "保存经营支出", "stall_monthly_expenses", input.Month, "水电、社保、消杀、私下采购与工资核算"); err != nil {
		return err
	}
	if strings.TrimSpace(input.InsuranceAmount) == "" {
		input.InsuranceAmount = "0"
	}
	if strings.TrimSpace(input.SchoolFineAmount) == "" {
		input.SchoolFineAmount = "0"
	}
	if _, err := tx.ExecContext(ctx, `UPDATE stall_monthly_expenses SET special_subsidy_amount=?,special_subsidy_remark=?,special_receipt_remark=?,special_receipt_amount=?,insurance_amount=?,school_fine_amount=? WHERE expense_month=?`, input.SpecialSubsidyAmount, input.SpecialSubsidyRemark, input.SpecialReceiptRemark, input.SpecialReceiptAmount, input.InsuranceAmount, input.SchoolFineAmount, input.Month+"-01"); err != nil {
		return err
	}
	if input.SpecialExpenses != nil {
		data, err := json.Marshal(input.SpecialExpenses)
		if err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `UPDATE stall_monthly_expenses SET special_expenses_json=? WHERE expense_month=?`, string(data), input.Month+"-01"); err != nil {
			return err
		}
	}
	if input.SpecialReceipts != nil {
		data, err := json.Marshal(input.SpecialReceipts)
		if err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `UPDATE stall_monthly_expenses SET special_receipts_json=? WHERE expense_month=?`, string(data), input.Month+"-01"); err != nil {
			return err
		}
	}
	return tx.Commit()
}

func expenseCategory(ctx context.Context, tx *sql.Tx, name string) (uint64, error) {
	result, err := tx.ExecContext(ctx, `INSERT INTO ledger_categories(direction,name,enabled,sort_order) VALUES('expense',?,1,50) ON DUPLICATE KEY UPDATE enabled=1,id=LAST_INSERT_ID(id)`, name)
	if err != nil {
		return 0, err
	}
	id, err := result.LastInsertId()
	return uint64(id), err
}

func incomeCategory(ctx context.Context, tx *sql.Tx, name string) (uint64, error) {
	result, err := tx.ExecContext(ctx, `INSERT INTO ledger_categories(direction,name,enabled,sort_order) VALUES('income',?,1,50) ON DUPLICATE KEY UPDATE enabled=1,id=LAST_INSERT_ID(id)`, name)
	if err != nil {
		return 0, err
	}
	id, err := result.LastInsertId()
	return uint64(id), err
}

// PostMonthlyOperatingExpenseLedger 按月度核算口径写入经营支出、档口成本、康莱德支出及营业收入。
func (s *Store) PostMonthlyOperatingExpenseLedger(ctx context.Context, actor uint64, input request.StallMonthlyExpenseLedgerInput) error {
	if err := s.ready(); err != nil {
		return err
	}
	// 非自营档口扣除成本和我方抽成后的实际需交付金额，是当月需要对外结算的支出。
	stalls, stallSummary, err := s.StallsWithTurnover(ctx, input.Month, "")
	if err != nil {
		return err
	}
	otherUnallocatedBalance := stallNumber(stallSummary.OtherStallUnallocatedBalance)
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return apperror.Wrap(err, "开始经营支出入账事务失败")
	}
	defer tx.Rollback()
	if input.AccountID == 0 {
		input.AccountID, err = ensureSystemLedgerAccount(ctx, tx)
		if err != nil {
			return err
		}
	} else if err := requirePayrollAccount(ctx, tx, input.AccountID); err != nil {
		return err
	}
	// 即使本月未填写经营支出，也允许直接确认营业收入、康莱德抽点和档口成本入账。
	if _, err := tx.ExecContext(ctx, `INSERT IGNORE INTO stall_monthly_expenses(expense_month,water_amount,electricity_amount,social_insurance_amount,disinfection_amount,private_purchase_amount,manual_payroll_amount) VALUES(?,?,?,?,?,?,NULL)`, input.Month+"-01", 0, 0, 0, 0, 0); err != nil {
		return apperror.Wrap(err, "初始化当月经营支出失败")
	}
	var row monthlyExpenseRow
	err = tx.QueryRowContext(ctx, `SELECT water_amount,electricity_amount,social_insurance_amount,disinfection_amount,private_purchase_amount,water_ledger_entry_id,electricity_ledger_entry_id,social_insurance_ledger_entry_id,disinfection_ledger_entry_id,private_purchase_ledger_entry_id,conrad_ledger_entry_id,card_income_ledger_entry_id,huilaimi_income_ledger_entry_id FROM stall_monthly_expenses WHERE expense_month=? FOR UPDATE`, input.Month+"-01").Scan(&row.water, &row.electricity, &row.socialInsurance, &row.disinfection, &row.privatePurchase, &row.waterLedger, &row.electricityLedger, &row.socialInsuranceLedger, &row.disinfectionLedger, &row.privatePurchaseLedger, &row.conradLedger, &row.cardIncomeLedger, &row.huilaimiIncomeLedger)
	if err != nil {
		return apperror.Wrap(err, "读取经营支出失败")
	}
	if row.waterLedger.Valid || row.electricityLedger.Valid || row.socialInsuranceLedger.Valid || row.disinfectionLedger.Valid || row.privatePurchaseLedger.Valid || row.conradLedger.Valid || row.cardIncomeLedger.Valid || row.huilaimiIncomeLedger.Valid {
		return MiniInputError{"本月经营支出已经计入台账，不能重复入账"}
	}
	var cardAmount, huilaimiAmount float64
	if err := tx.QueryRowContext(ctx, `SELECT COALESCE(SUM(card_amount),0),COALESCE(SUM(huilaimi_amount),0) FROM stall_turnovers WHERE turnover_month=? AND active=1`, input.Month+"-01").Scan(&cardAmount, &huilaimiAmount); err != nil {
		return apperror.Wrap(err, "统计档口当月营业额失败")
	}
	var dailyFreshFruitHuilaimi float64
	if err := tx.QueryRowContext(ctx, `SELECT COALESCE(SUM(t.huilaimi_amount),0) FROM stall_turnovers t JOIN stall_accounts s ON s.id=t.stall_id WHERE t.turnover_month=? AND t.active=1 AND s.active=1 AND (s.stall_no='S01' OR s.name='每日鲜果')`, input.Month+"-01").Scan(&dailyFreshFruitHuilaimi); err != nil {
		return apperror.Wrap(err, "统计每日鲜果汇来米营业额失败")
	}
	conradRate, err := conradRateForMonth(ctx, tx, input.Month)
	if err != nil {
		return err
	}
	conradAmount := cardAmount * conradRate
	// 卡机按原始营业额入收入，康莱德抽点以独立支出入账，确保流水可分别核对且不会重复扣减。
	cardIncomeAmount := cardAmount
	post := func(direction, category, summary string, amount float64) (uint64, error) {
		if amount <= 0 {
			return 0, nil
		}
		categoryID, err := expenseCategory(ctx, tx, category)
		if direction == "income" {
			categoryID, err = incomeCategory(ctx, tx, category)
		}
		if err != nil {
			return 0, err
		}
		result, err := tx.ExecContext(ctx, `INSERT INTO ledger_entries(occurred_on,account_id,category_id,direction,amount,summary,counterparty,operator_id,remark) VALUES(?,?,?,?,?,?,?,?,?)`, input.OccurredOn, input.AccountID, categoryID, direction, amount, input.Month+summary, "", actor, "档口月度核算自动入账")
		if err != nil {
			return 0, err
		}
		id, err := result.LastInsertId()
		return uint64(id), err
	}
	waterID, err := post("expense", "水费", "水费", row.water)
	if err != nil {
		return apperror.Wrap(err, "写入水费台账失败")
	}
	electricityID, err := post("expense", "电费", "电费", row.electricity)
	if err != nil {
		return apperror.Wrap(err, "写入电费台账失败")
	}
	socialInsuranceID, err := post("expense", "社保", "社保", row.socialInsurance)
	if err != nil {
		return apperror.Wrap(err, "写入社保台账失败")
	}
	disinfectionID, err := post("expense", "消杀费用", "消杀费用", row.disinfection)
	if err != nil {
		return apperror.Wrap(err, "写入消杀费用台账失败")
	}
	privatePurchaseID, err := post("expense", "私下采购费用", "私下采购费用", row.privatePurchase)
	if err != nil {
		return apperror.Wrap(err, "写入私下采购费用台账失败")
	}
	var subsidy float64
	var subsidyRemark string
	if err := tx.QueryRowContext(ctx, `SELECT special_subsidy_amount,special_subsidy_remark FROM stall_monthly_expenses WHERE expense_month=?`, input.Month+"-01").Scan(&subsidy, &subsidyRemark); err != nil {
		return err
	}
	var expenseJSON string
	if err := tx.QueryRowContext(ctx, `SELECT COALESCE(special_expenses_json,'') FROM stall_monthly_expenses WHERE expense_month=?`, input.Month+"-01").Scan(&expenseJSON); err != nil {
		return err
	}
	expenses := []request.SpecialReceiptItem{{Amount: Decimal(subsidy), Remark: subsidyRemark}}
	if expenseJSON != "" {
		if err := json.Unmarshal([]byte(expenseJSON), &expenses); err != nil {
			return err
		}
	}
	var subsidyID uint64
	for _, item := range expenses {
		id, err := post("expense", "特殊支出", "特殊支出", stallNumber(item.Amount))
		if err != nil {
			return err
		}
		if id != 0 {
			subsidyID = id
			if _, err := tx.ExecContext(ctx, `UPDATE ledger_entries SET remark=? WHERE id=?`, "档口月度核算自动入账；"+item.Remark, id); err != nil {
				return err
			}
		}
	}
	var specialReceipt float64
	selfCouponID, err := post("income", "自营档口优惠券收入", "自营档口优惠券收入", stallNumber(stallSummary.SelfOperatedCouponAmount))
	if err != nil {
		return apperror.Wrap(err, "写入自营优惠券收入失败")
	}
	var specialReceiptRemark string
	if err := tx.QueryRowContext(ctx, `SELECT special_receipt_amount,special_receipt_remark FROM stall_monthly_expenses WHERE expense_month=?`, input.Month+"-01").Scan(&specialReceipt, &specialReceiptRemark); err != nil {
		return err
	}
	var receiptJSON string
	if err := tx.QueryRowContext(ctx, `SELECT COALESCE(special_receipts_json,'') FROM stall_monthly_expenses WHERE expense_month=?`, input.Month+"-01").Scan(&receiptJSON); err != nil {
		return err
	}
	receipts := []request.SpecialReceiptItem{{Amount: Decimal(specialReceipt), Remark: specialReceiptRemark}}
	if receiptJSON != "" {
		if err := json.Unmarshal([]byte(receiptJSON), &receipts); err != nil {
			return err
		}
	}
	var specialReceiptID uint64
	for _, receipt := range receipts {
		id, err := post("income", "特殊回款", "特殊回款", stallNumber(receipt.Amount))
		if err != nil {
			return err
		}
		if id != 0 {
			specialReceiptID = id
			if _, err := tx.ExecContext(ctx, `UPDATE ledger_entries SET remark=? WHERE id=?`, "档口月度核算自动入账；"+receipt.Remark, id); err != nil {
				return err
			}
		}
	}
	var insurance, schoolFine float64
	if err := tx.QueryRowContext(ctx, `SELECT insurance_amount,school_fine_amount FROM stall_monthly_expenses WHERE expense_month=?`, input.Month+"-01").Scan(&insurance, &schoolFine); err != nil {
		return err
	}
	insuranceID, err := post("expense", "保险", "保险", insurance)
	if err != nil {
		return apperror.Wrap(err, "写入保险支出失败")
	}
	schoolFineID, err := post("expense", "学校罚款", "学校罚款", schoolFine)
	if err != nil {
		return apperror.Wrap(err, "写入学校罚款支出失败")
	}

	conradID, err := post("expense", "康莱德抽点", "康莱德卡机抽点", conradAmount)
	if err != nil {
		return apperror.Wrap(err, "写入康莱德抽点台账失败")
	}
	cardIncomeID, err := post("income", "卡机营业收入", "学校卡机营业收入", cardIncomeAmount)
	if err != nil {
		return apperror.Wrap(err, "写入卡机营业收入台账失败")
	}
	huilaimiIncomeID, err := post("income", "汇来米营业收入", "汇来米营业收入", huilaimiAmount)
	if err != nil {
		return apperror.Wrap(err, "写入汇来米营业收入台账失败")
	}
	// 每日鲜果的汇来米不参与实际需交付档口金额，需以独立支出完整结算。
	// 汉堡从2026年10月起同样将汇来米作为独立交付支出。
	if input.Month >= "2026-10" {
		var burgerHuilaimi float64
		if err := tx.QueryRowContext(ctx, `SELECT COALESCE(SUM(t.huilaimi_amount),0) FROM stall_turnovers t JOIN stall_accounts s ON s.id=t.stall_id WHERE t.turnover_month=? AND t.active=1 AND s.active=1 AND (s.stall_no='S08' OR s.name='豪乐士汉堡')`, input.Month+"-01").Scan(&burgerHuilaimi); err != nil {
			return apperror.Wrap(err, "统计汉堡汇来米失败")
		}
		if _, err := post("expense", "汉堡汇来米交付", "汉堡汇来米交付", burgerHuilaimi); err != nil {
			return apperror.Wrap(err, "写入汉堡汇来米交付失败")
		}
	}
	dailyFreshFruitHuilaimiID, err := post("expense", "每日鲜果汇来米交付", "每日鲜果汇来米交付", dailyFreshFruitHuilaimi)
	if err != nil {
		return apperror.Wrap(err, "写入每日鲜果汇来米交付台账失败")
	}
	var stallCostAmount float64
	// 自营档口的米油已包含在食材费用中，统一入账时仅统计食材，避免重复支出。
	if err := tx.QueryRowContext(ctx, `SELECT COALESCE(SUM(c.amount),0) FROM stall_cost_entries c WHERE c.cost_month=? AND c.active=1 AND c.ledger_entry_id IS NULL`, input.Month+"-01").Scan(&stallCostAmount); err != nil {
		return apperror.Wrap(err, "统计未入账档口成本失败")
	}
	stallCostID, err := post("expense", "档口成本", "全部档口成本", stallCostAmount)
	if err != nil {
		return apperror.Wrap(err, "写入档口成本台账失败")
	}
	if stallCostID != 0 {
		// 月度统一入账后，将每条成本关联至同一笔支出，避免成本页再次重复入账。
		if _, err := tx.ExecContext(ctx, `UPDATE stall_cost_entries SET ledger_entry_id=? WHERE cost_month=? AND active=1 AND ledger_entry_id IS NULL`, stallCostID, input.Month+"-01"); err != nil {
			return apperror.Wrap(err, "关联档口成本台账失败")
		}
	}
	deliveryID, err := post("expense", "实际需交付档口金额", "实际需交付档口金额", otherUnallocatedBalance)
	if err != nil {
		return apperror.Wrap(err, "写入实际需交付档口金额台账失败")
	}
	// 负交付表示档口应交回公账，单独记为收入，避免只累计正向支出。
	receivableID, err := post("income", "档口应收回款", "档口应收回款", stallNumber(stallSummary.OtherStallReceivableAmount))
	if err != nil {
		return apperror.Wrap(err, "写入档口应收回款失败")
	}
	if receivableID != 0 {
		var details []string
		for _, stall := range stalls {
			if amount := stallNumber(stall.Remaining); stall.AllocationMode != "profit_share" && amount < 0 {
				details = append(details, stall.Name+"：亏损（负交付）"+Decimal(-amount)+"元")
			}
		}
		if _, err := tx.ExecContext(ctx, `UPDATE ledger_entries SET remark=? WHERE id=?`, "档口月度核算自动入账；"+strings.Join(details, "；"), receivableID); err != nil {
			return err
		}
	}
	if selfCouponID == 0 && subsidyID == 0 && specialReceiptID == 0 && insuranceID == 0 && schoolFineID == 0 && waterID == 0 && electricityID == 0 && socialInsuranceID == 0 && disinfectionID == 0 && privatePurchaseID == 0 && conradID == 0 && cardIncomeID == 0 && huilaimiIncomeID == 0 && dailyFreshFruitHuilaimiID == 0 && stallCostID == 0 && deliveryID == 0 {
		return MiniInputError{"本月没有可确认入账的经营支出、康莱德抽点、档口成本、实际需交付档口金额、每日鲜果汇来米或营业收入"}
	}
	if _, err := tx.ExecContext(ctx, `UPDATE stall_monthly_expenses SET water_ledger_entry_id=NULLIF(?,0),electricity_ledger_entry_id=NULLIF(?,0),social_insurance_ledger_entry_id=NULLIF(?,0),disinfection_ledger_entry_id=NULLIF(?,0),private_purchase_ledger_entry_id=NULLIF(?,0),conrad_ledger_entry_id=NULLIF(?,0),card_income_ledger_entry_id=NULLIF(?,0),huilaimi_income_ledger_entry_id=NULLIF(?,0) WHERE expense_month=?`, waterID, electricityID, socialInsuranceID, disinfectionID, privatePurchaseID, conradID, cardIncomeID, huilaimiIncomeID, input.Month+"-01"); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO audit_logs(admin_user_id,module,action,target_type,target_text,detail) VALUES(?,?,?,?,?,?)`, actor, "stalls", "月度核算确认入账", "stall_monthly_expenses", input.Month, "水电、社保、消杀、私下采购、档口成本、实际需交付档口金额、每日鲜果汇来米交付、康莱德支出及卡机、汇来米收入确认入账；工资由工资模块发放时入账"); err != nil {
		return err
	}
	return tx.Commit()
}

// RevokeMonthlyOperatingExpenseLedger 作废指定月份的自动流水，并恢复成本记录的未入账状态。
func (s *Store) RevokeMonthlyOperatingExpenseLedger(ctx context.Context, actor uint64, month string) error {
	if err := s.ready(); err != nil {
		return err
	}
	month = NormalizeMonth(month)
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return apperror.Wrap(err, "开始撤销月度核算事务失败")
	}
	defer tx.Rollback()
	var row monthlyExpenseRow
	err = tx.QueryRowContext(ctx, `SELECT water_amount,electricity_amount,social_insurance_amount,disinfection_amount,private_purchase_amount,water_ledger_entry_id,electricity_ledger_entry_id,social_insurance_ledger_entry_id,disinfection_ledger_entry_id,private_purchase_ledger_entry_id,conrad_ledger_entry_id,card_income_ledger_entry_id,huilaimi_income_ledger_entry_id FROM stall_monthly_expenses WHERE expense_month=? FOR UPDATE`, month+"-01").Scan(&row.water, &row.electricity, &row.socialInsurance, &row.disinfection, &row.privatePurchase, &row.waterLedger, &row.electricityLedger, &row.socialInsuranceLedger, &row.disinfectionLedger, &row.privatePurchaseLedger, &row.conradLedger, &row.cardIncomeLedger, &row.huilaimiIncomeLedger)
	if errors.Is(err, sql.ErrNoRows) {
		return MiniInputError{"本月尚未确认月度核算入账"}
	}
	if err != nil {
		return apperror.Wrap(err, "读取月度核算入账状态失败")
	}
	ids := make([]int64, 0, 8)
	activityRows, err := tx.QueryContext(ctx, `SELECT id FROM ledger_entries WHERE summary IN (?,?,?,?,?,?,?,?,?) AND remark LIKE '档口月度核算自动入账%' AND active=1 FOR UPDATE`, month+"承包学校活动", month+"保险", month+"学校罚款", month+"学校财务订餐", month+"档口应收回款", month+"特殊回款", month+"特殊补贴", month+"自营档口优惠券收入", month+"特殊支出")
	if err != nil {
		return err
	}
	for activityRows.Next() {
		var id int64
		if err := activityRows.Scan(&id); err != nil {
			activityRows.Close()
			return err
		}
		ids = append(ids, id)
	}
	if err := activityRows.Err(); err != nil {
		activityRows.Close()
		return err
	}
	activityRows.Close()
	for _, id := range []sql.NullInt64{row.waterLedger, row.electricityLedger, row.socialInsuranceLedger, row.disinfectionLedger, row.privatePurchaseLedger, row.conradLedger, row.cardIncomeLedger, row.huilaimiIncomeLedger} {
		if id.Valid && id.Int64 > 0 {
			ids = append(ids, id.Int64)
		}
	}
	// 档口成本和档口交付支出没有单独存入月度表，通过自动流水标识反查，兼容旧名称。
	costRows, err := tx.QueryContext(ctx, `SELECT l.id FROM ledger_entries l WHERE l.occurred_on>=? AND l.occurred_on<DATE_ADD(?,INTERVAL 1 MONTH) AND l.summary IN (?,?,?,?,?) AND l.remark LIKE '档口月度核算自动入账%' FOR UPDATE`, month+"-01", month+"-01", month+"全部档口成本", month+"实际需交付档口金额", month+"每日鲜果汇来米交付", month+"非自营档口未分配余额", month+"汉堡汇来米交付")
	if err != nil {
		return apperror.Wrap(err, "读取月度核算档口成本流水失败")
	}
	for costRows.Next() {
		var costLedgerID int64
		if err = costRows.Scan(&costLedgerID); err != nil {
			costRows.Close()
			return apperror.Wrap(err, "读取月度核算档口成本流水失败")
		}
		ids = append(ids, costLedgerID)
	}
	if err = costRows.Err(); err != nil {
		costRows.Close()
		return apperror.Wrap(err, "遍历月度核算档口成本流水失败")
	}
	costRows.Close()
	ids = uniqueInt64s(ids)
	if len(ids) == 0 {
		return MiniInputError{"本月尚未确认月度核算入账"}
	}
	placeholders := strings.TrimRight(strings.Repeat("?,", len(ids)), ",")
	args := make([]any, 0, len(ids)+1)
	args = append(args, actor)
	for _, id := range ids {
		args = append(args, id)
	}
	if _, err = tx.ExecContext(ctx, `UPDATE ledger_entries SET active=0,deleted_at=NOW(),deleted_by=? WHERE id IN (`+placeholders+`) AND active=1`, args...); err != nil {
		return apperror.Wrap(err, "作废月度核算流水失败")
	}
	if _, err = tx.ExecContext(ctx, `UPDATE stall_cost_entries SET ledger_entry_id=NULL WHERE cost_month=? AND ledger_entry_id IN (`+placeholders+`)`, append([]any{month + "-01"}, int64SliceToAny(ids)...)...); err != nil {
		return apperror.Wrap(err, "恢复档口成本入账状态失败")
	}
	if _, err = tx.ExecContext(ctx, `UPDATE stall_monthly_expenses SET water_ledger_entry_id=NULL,electricity_ledger_entry_id=NULL,social_insurance_ledger_entry_id=NULL,disinfection_ledger_entry_id=NULL,private_purchase_ledger_entry_id=NULL,conrad_ledger_entry_id=NULL,card_income_ledger_entry_id=NULL,huilaimi_income_ledger_entry_id=NULL WHERE expense_month=?`, month+"-01"); err != nil {
		return apperror.Wrap(err, "恢复月度核算状态失败")
	}
	if _, err = tx.ExecContext(ctx, `INSERT INTO audit_logs(admin_user_id,module,action,target_type,target_text,detail) VALUES(?,?,?,?,?,?)`, actor, "stalls", "撤销月度核算入账", "stall_monthly_expenses", month, "自动流水已作废，档口成本恢复未入账"); err != nil {
		return apperror.Wrap(err, "写入撤销月度核算日志失败")
	}
	return tx.Commit()
}

func int64SliceToAny(values []int64) []any {
	result := make([]any, len(values))
	for index, value := range values {
		result[index] = value
	}
	return result
}

func uniqueInt64s(values []int64) []int64 {
	seen := make(map[int64]struct{}, len(values))
	result := make([]int64, 0, len(values))
	for _, value := range values {
		if value > 0 {
			if _, exists := seen[value]; !exists {
				seen[value] = struct{}{}
				result = append(result, value)
			}
		}
	}
	return result
}
