package response

type Employee struct {
	Seq                            int                  `json:"seq,omitempty"`
	ID                             uint64               `json:"id"`
	DepartmentID                   uint64               `json:"department_id"`
	PositionID                     uint64               `json:"position_id"`
	EmployeeNo                     string               `json:"employee_no"`
	Name                           string               `json:"name"`
	Gender                         string               `json:"gender"`
	IDCard                         string               `json:"id_card"`
	Mobile                         string               `json:"mobile"`
	Department                     string               `json:"department"`
	Position                       string               `json:"position"`
	Status                         string               `json:"status"`
	StatusClass                    string               `json:"status_class"`
	JoinedOn                       string               `json:"joined_on"`
	RegularizedOn                  string               `json:"regularized_on"`
	LeftOn                         string               `json:"left_on"`
	EmploymentType                 string               `json:"employment_type"`
	PayBasis                       string               `json:"pay_basis"`
	MonthlyRestDays                int                  `json:"monthly_rest_days"`
	EntrySalary                    string               `json:"entry_salary"`
	Salary                         string               `json:"salary"`
	SalaryValue                    string               `json:"salary_value"`
	Education                      string               `json:"education"`
	Hometown                       string               `json:"hometown"`
	HealthCertificateID            uint64               `json:"health_certificate_id"`
	HealthCertificateURL           string               `json:"health_certificate_url"`
	HealthCertificateIssuedOn      string               `json:"health_certificate_issued_on"`
	HealthCertificateExpiresOn     string               `json:"health_certificate_expires_on"`
	HealthCertificateStatus        string               `json:"health_certificate_status"`
	HealthCertificateStatusClass   string               `json:"health_certificate_status_class"`
	HealthCertificateDaysRemaining int                  `json:"health_certificate_days_remaining"`
	Attachments                    []EmployeeAttachment `json:"attachments"`
}
type EmployeeAttachment struct {
	ID             uint64 `json:"id"`
	EmployeeID     uint64 `json:"employee_id"`
	AttachmentType string `json:"attachment_type"`
	Title          string `json:"title"`
	FileURL        string `json:"file_url"`
	OriginalName   string `json:"original_name"`
	MIMEType       string `json:"mime_type"`
	FileSize       int64  `json:"file_size"`
}

type WorkLog struct {
	ID            uint64 `json:"id"`
	EmployeeID    uint64 `json:"employee_id"`
	EmployeeNo    string `json:"employee_no"`
	Name          string `json:"name"`
	WorkDate      string `json:"work_date"`
	Hours         string `json:"hours"`
	HoursValue    string `json:"hours_value"`
	PayBasis      string `json:"pay_basis"`
	PayBasisLabel string `json:"pay_basis_label"`
	PayRate       string `json:"pay_rate"`
	WorkLabel     string `json:"work_label"`
	Amount        string `json:"amount"`
	AmountValue   string `json:"amount_value"`
	Remark        string `json:"remark"`
}
type HealthCertificateReminder struct {
	EmployeeID    uint64 `json:"employee_id"`
	EmployeeNo    string `json:"employee_no"`
	Name          string `json:"name"`
	ExpiresOn     string `json:"expires_on"`
	DaysRemaining int    `json:"days_remaining"`
	Status        string `json:"status"`
	StatusClass   string `json:"status_class"`
}
type EmployeeSummary struct {
	// Total 仅统计在职或试用期的正式工和临时工；离职、实习等其他人员不计入员工总数。
	Total    int `json:"total"`
	FullTime int `json:"full_time"`
	PartTime int `json:"part_time"`
}
type EmployeeEvent struct {
	Date   string `json:"date"`
	Title  string `json:"title"`
	Detail string `json:"detail"`
	Color  string `json:"color"`
}

type AttendanceRecord struct {
	Seq          int    `json:"seq,omitempty"`
	ID           uint64 `json:"id"`
	EmployeeNo   string `json:"employee_no"`
	Name         string `json:"name"`
	Category     string `json:"category"`
	Type         string `json:"type"`
	Date         string `json:"date"`
	Time         string `json:"time"`
	Duration     string `json:"duration"`
	Reason       string `json:"reason"`
	Status       string `json:"status"`
	StatusClass  string `json:"status_class"`
	Source       string `json:"source"`
	SalaryEffect string `json:"salary_effect"`
	Subsidy      string `json:"subsidy"`
}
type EmployeeMetric struct {
	EmployeeNo string `json:"employee_no"`
	Name       string `json:"name"`
	Value      string `json:"value"`
	Detail     string `json:"detail"`
	Percent    int    `json:"percent"`
}
type BestEmployee struct {
	Rank  string `json:"rank"`
	Name  string `json:"name"`
	Value string `json:"value"`
}
type BestCategory struct {
	Title       string         `json:"title"`
	Icon        string         `json:"icon"`
	Description string         `json:"description"`
	Employees   []BestEmployee `json:"employees"`
}
type AttendanceStatistics struct {
	Period       string           `json:"period"`
	Label        string           `json:"label"`
	Leave        []EmployeeMetric `json:"leave"`
	Late         []EmployeeMetric `json:"late"`
	Early        []EmployeeMetric `json:"early"`
	Best         []BestCategory   `json:"best"`
	PendingCount int              `json:"pending_count"`
}

type EmploymentChange struct {
	Seq         int    `json:"seq,omitempty"`
	ID          uint64 `json:"id"`
	EmployeeNo  string `json:"employee_no"`
	Name        string `json:"name"`
	Type        string `json:"type"`
	Before      string `json:"before"`
	After       string `json:"after"`
	EffectiveOn string `json:"effective_on"`
	Reason      string `json:"reason"`
	Operator    string `json:"operator"`
}
type ChangeSummary struct {
	JoinedThisMonth      int `json:"joined_this_month"`
	RegularizedThisMonth int `json:"regularized_this_month"`
	PromotedThisYear     int `json:"promoted_this_year"`
	LeftThisMonth        int `json:"left_this_month"`
}

type SalaryAdjustment struct {
	Seq         int    `json:"seq,omitempty"`
	ID          uint64 `json:"id"`
	EmployeeNo  string `json:"employee_no"`
	Name        string `json:"name"`
	Before      string `json:"before"`
	After       string `json:"after"`
	Increase    string `json:"increase"`
	EffectiveOn string `json:"effective_on"`
	Reason      string `json:"reason"`
	Operator    string `json:"operator"`
}
type SalarySummary struct {
	AdjustedEmployees int    `json:"adjusted_employees"`
	AverageAdjustment string `json:"average_adjustment"`
	AveragePercent    string `json:"average_percent"`
	CurrentSalary     string `json:"current_salary"`
	PendingCount      int    `json:"pending_count"`
}

type PayrollRecord struct {
	Seq                      int    `json:"seq,omitempty"`
	ID                       uint64 `json:"id"`
	BatchID                  uint64 `json:"batch_id"`
	Month                    string `json:"month"`
	EmployeeNo               string `json:"employee_no"`
	Name                     string `json:"name"`
	Position                 string `json:"position"`
	EmploymentType           string `json:"employment_type"`
	JoinedOn                 string `json:"joined_on"`
	LeftOn                   string `json:"left_on"`
	RequiredAttendanceDays   int    `json:"required_attendance_days"`
	LeaveDays                string `json:"leave_days"`
	PublicRestDays           string `json:"public_rest_days"`
	PayBasis                 string `json:"pay_basis"`
	WorkHours                string `json:"work_hours"`
	EntrySalary              string `json:"entry_salary"`
	BaseSalary               string `json:"base_salary"`
	Bonus                    string `json:"bonus"`
	AttendanceDeduction      string `json:"attendance_deduction"`
	OtherDeduction           string `json:"other_deduction"`
	Deduction                string `json:"deduction"`
	SocialSecurity           string `json:"social_security"`
	Tax                      string `json:"tax"`
	NetSalary                string `json:"net_salary"`
	ManualNetSalary          string `json:"manual_net_salary"`
	Status                   string `json:"status"`
	StatusClass              string `json:"status_class"`
	BaseSalaryValue          string `json:"base_salary_value"`
	WorkHoursValue           string `json:"work_hours_value"`
	BonusValue               string `json:"bonus_value"`
	AttendanceDeductionValue string `json:"attendance_deduction_value"`
	OtherDeductionValue      string `json:"other_deduction_value"`
	SocialSecurityValue      string `json:"social_security_value"`
	TaxValue                 string `json:"tax_value"`
	ManualNetSalaryValue     string `json:"manual_net_salary_value"`
}
type PayrollSummary struct {
	BatchID         uint64 `json:"batch_id"`
	BatchStatus     string `json:"batch_status"`
	Month           string `json:"month"`
	GrossAmount     string `json:"gross_amount"`
	DeductionAmount string `json:"deduction_amount"`
	NetAmount       string `json:"net_amount"`
	EmployeeCount   int    `json:"employee_count"`
	PaidCount       int    `json:"paid_count"`
}

// SpecialPayrollRecord 是未建档员工的单次工资结算记录。
type SpecialPayrollRecord struct {
	ID       uint64 `json:"id"`
	Month    string `json:"month"`
	Name     string `json:"name"`
	Amount   string `json:"amount"`
	Remark   string `json:"remark"`
	Status   string `json:"status"`
	LedgerID uint64 `json:"ledger_id"`
}

type SpecialPayrollSummary struct {
	Month      string `json:"month"`
	Amount     string `json:"amount"`
	Count      int    `json:"count"`
	PaidCount  int    `json:"paid_count"`
	DraftCount int    `json:"draft_count"`
}

type Department struct {
	Seq           int    `json:"seq,omitempty"`
	ID            uint64 `json:"id"`
	DepartmentNo  string `json:"department_no"`
	Name          string `json:"name"`
	ParentName    string `json:"parent_name"`
	ManagerName   string `json:"manager_name"`
	Status        string `json:"status"`
	StatusClass   string `json:"status_class"`
	Remark        string `json:"remark"`
	PositionCount int    `json:"position_count"`
	EmployeeCount int    `json:"employee_count"`
}
type Position struct {
	Seq           int    `json:"seq,omitempty"`
	ID            uint64 `json:"id"`
	DepartmentID  uint64 `json:"department_id"`
	PositionNo    string `json:"position_no"`
	Name          string `json:"name"`
	Department    string `json:"department"`
	LevelName     string `json:"level_name"`
	SalaryRange   string `json:"salary_range"`
	Status        string `json:"status"`
	StatusClass   string `json:"status_class"`
	Remark        string `json:"remark"`
	EmployeeCount int    `json:"employee_count"`
}
type OrganizationSummary struct {
	DepartmentCount     int `json:"department_count"`
	PositionCount       int `json:"position_count"`
	ActiveEmployeeCount int `json:"active_employee_count"`
}

// MenuItem 是菜品菜单记录，保留来源工作表和行号便于核对原始文件。
type MenuItem struct {
	Seq           int    `json:"seq,omitempty"`
	ID            uint64 `json:"id"`
	SourceSheet   string `json:"source_sheet"`
	SourceRow     int    `json:"source_row"`
	SourceNo      string `json:"source_no"`
	Restaurant    string `json:"restaurant"`
	WindowName    string `json:"window_name"`
	Name          string `json:"name"`
	Specification string `json:"specification"`
	Price         string `json:"price"`
	PriceText     string `json:"price_text"`
	SalesPeriod   string `json:"sales_period"`
	PriceRange    string `json:"price_range"`
	PriceCategory string `json:"price_category"`
	ItemCategory  string `json:"item_category"`
	Remark        string `json:"remark"`
}

type MenuPage struct {
	Items           []MenuItem      `json:"items"`
	Page            int             `json:"page"`
	PageSize        int             `json:"page_size"`
	Total           int             `json:"total"`
	TotalPages      int             `json:"total_pages"`
	Sort            string          `json:"sort"`
	PriceStats      []MenuPriceStat `json:"price_stats"`
	PriceCategories []string        `json:"price_categories"`
	ItemCategories  []string        `json:"item_categories"`
}

type MenuPriceStat struct {
	Price     string `json:"price"`
	PriceText string `json:"price_text"`
	Count     int    `json:"count"`
}

type Stall struct {
	PreviousName            string `json:"previous_name"`
	Seq                     int    `json:"seq,omitempty"`
	ID                      uint64 `json:"id"`
	StallNo                 string `json:"stall_no"`
	Name                    string `json:"name"`
	ResponsibleName         string `json:"responsible_name"`
	ResponsibleMobile       string `json:"responsible_mobile"`
	MonthlyRent             string `json:"monthly_rent"`
	FixedCommissionAmount   string `json:"fixed_commission_amount"`
	DefaultGuaranteedAmount string `json:"default_guaranteed_amount"`
	AllocationMode          string `json:"allocation_mode"`
	ProfitJiaRate           string `json:"profit_jia_rate"`
	ProfitYiRate            string `json:"profit_yi_rate"`
	GuaranteedRate          string `json:"guaranteed_rate"`
	BaseAmountRate          string `json:"base_amount_rate"`
	BaseAmountFactor        string `json:"base_amount_factor"`
	TotalAmountRate         string `json:"total_amount_rate"`
	Remark                  string `json:"remark"`
	Month                   string `json:"month"`
	SchoolCardAmount        string `json:"school_card_amount"`
	HuilaimiAmount          string `json:"huilaimi_amount"`
	IngredientCostAmount    string `json:"ingredient_cost_amount"`
	RiceOilCostAmount       string `json:"rice_oil_cost_amount"`
	AdvertisingAmount       string `json:"advertising_amount"`
	UniformAmount           string `json:"uniform_amount"`
	CouponAmount            string `json:"coupon_amount"`
	CostAmount              string `json:"cost_amount"`
	GuaranteedAmount        string `json:"guaranteed_amount"`
	CostDeductedTurnover    string `json:"cost_deducted_turnover"`
	NetTurnover             string `json:"net_turnover"`
	TotalTurnover           string `json:"total_turnover"`
	ConradCommission        string `json:"conrad_commission"`
	JiaCommission           string `json:"jia_commission"`
	YiCommission            string `json:"yi_commission"`
	OwnCommission           string `json:"own_commission"`
	ManualOwnCommission     string `json:"manual_own_commission"`
	ManualOwnCommissionSet  bool   `json:"manual_own_commission_set"`
	CanManualOwnCommission  bool   `json:"can_manual_own_commission"`
	AfterCostCommission     bool   `json:"after_cost_commission,omitempty"`
	RentCommission          string `json:"rent_commission"`
	GuaranteedCommission    string `json:"guaranteed_commission"`
	BaseCommission          string `json:"base_commission"`
	TotalRateCommission     string `json:"total_rate_commission"`
	TotalCommission         string `json:"total_commission"`
	Remaining               string `json:"remaining"`
	// PairedWithNext 标记大众快餐与自选餐的合并展示首行，仅用于月度核算页面排版。
	PairedWithNext bool `json:"paired_with_next,omitempty"`
	// PairedWithPrevious 标记大众快餐与自选餐的合并展示次行，仅用于月度核算页面排版。
	PairedWithPrevious   bool   `json:"paired_with_previous,omitempty"`
	PairedTotalTurnover  string `json:"paired_total_turnover,omitempty"`
	PairedTotalRemaining string `json:"paired_total_remaining,omitempty"`
	TurnoverID           uint64 `json:"turnover_id,omitempty"`
}

type StallSummary struct {
	StallCount           int    `json:"stall_count"`
	TotalCardTurnover    string `json:"total_card_turnover"`
	TotalCardAfterConrad string `json:"total_card_after_conrad"`
	TotalHuilaimi        string `json:"total_huilaimi"`
	TotalTurnover        string `json:"total_turnover"`
	TotalCost            string `json:"total_cost"`
	// TotalAdvertisingAmount 是当月所有档口广告费用合计，计入月度盈亏。
	TotalAdvertisingAmount     string `json:"total_advertising_amount"`
	TotalCouponAmount          string `json:"total_coupon_amount"`
	SelfOperatedCouponAmount   string `json:"self_operated_coupon_amount"`
	OtherStallReceivableAmount string `json:"other_stall_receivable_amount"`
	// SeparateHuilaimiAmount 是未计入档口交付、需单独支付的汇来米。
	SeparateHuilaimiAmount string `json:"-"`
	// TotalUniformAmount 是当月所有档口工装费用合计，计入月度盈亏。
	TotalUniformAmount    string `json:"total_uniform_amount"`
	ConradCommission      string `json:"conrad_commission"`
	JiaCommission         string `json:"jia_commission"`
	YiCommission          string `json:"yi_commission"`
	OwnCommission         string `json:"own_commission"`
	TotalCommission       string `json:"total_commission"`
	Remaining             string `json:"remaining"`
	BalanceBeforeExpenses string `json:"balance_before_expenses"`
	OperatingExpense      string `json:"operating_expense"`
	DistributableBalance  string `json:"distributable_balance"`
	SpecialProfitPool     string `json:"special_profit_pool"`
	SpecialStallCost      string `json:"special_stall_cost"`
	// SelfOperatedCardNet 是自营档口学校卡机扣除康莱德抽点后的金额。
	SelfOperatedCardNet string `json:"self_operated_card_net"`
	// SelfOperatedHuilaimi 是自营档口汇来米营业额，汇来米不扣康莱德抽点。
	SelfOperatedHuilaimi string `json:"self_operated_huilaimi"`
	// SelfOperatedRevenueAfterConrad 是自营档口扣康莱德后、扣自身成本前的营业额。
	SelfOperatedRevenueAfterConrad string `json:"self_operated_revenue_after_conrad"`
	// OtherStallRevenueAfterConrad 是其他档口扣康莱德后、按抽点规则前的营业额。
	OtherStallRevenueAfterConrad string `json:"other_stall_revenue_after_conrad"`
	// SelfOperatedCommission 是自营档口扣成本、房租等规则后进入甲乙分配的金额。
	SelfOperatedCommission string `json:"self_operated_commission"`
	// SelfOperatedPayableAmount 是自营档口实际需交付档口金额的合计，仅用于核算页面展示。
	SelfOperatedPayableAmount string `json:"self_operated_payable_amount"`
	// OtherStallCommission 是非自营档口按规则或手动填写后的我方抽成。
	OtherStallCommission string `json:"other_stall_commission"`
	// OtherStallRiceOilCost 是已计入自营档口成本的非自营档口米油费用，用于本月盈亏回加。
	OtherStallRiceOilCost string `json:"other_stall_rice_oil_cost"`
	// OtherStallUnallocatedBalance 保留字段名兼容已有接口，值表示非自营档口实际需交付的正向金额。
	OtherStallUnallocatedBalance string `json:"other_stall_unallocated_balance"`
	// CommissionBeforeOperatingExpense 是水电和人工成本扣除前，甲乙可分配的档口抽成合计。
	CommissionBeforeOperatingExpense string `json:"commission_before_operating_expense"`
	// MonthlyLoss 是当月支出超过甲乙可抽成金额时的亏损额度。
	MonthlyLoss    string           `json:"monthly_loss"`
	HasMonthlyLoss bool             `json:"has_monthly_loss"`
	ProfitShares   []ProfitShare    `json:"profit_shares"`
	TableTotals    StallTableTotals `json:"table_totals"`
}

// ProfitShare 是当月参与利润分配的人员及其比例、分成金额或亏损承担金额。
type ProfitShare struct {
	ID         uint64 `json:"id"`
	Name       string `json:"name"`
	Rate       string `json:"rate"`
	Amount     string `json:"amount"`
	LossAmount string `json:"loss_amount"`
	SortOrder  int    `json:"sort_order"`
}

// StallTableTotals 是档口月度明细表底部的金额列汇总，不受月度盈亏分配结果覆盖。
type StallTableTotals struct {
	IngredientCostAmount string `json:"ingredient_cost_amount"`
	RiceOilCostAmount    string `json:"rice_oil_cost_amount"`
	AdvertisingAmount    string `json:"advertising_amount"`
	UniformAmount        string `json:"uniform_amount"`
	CouponAmount         string `json:"coupon_amount"`
	OtherStallCommission string `json:"other_stall_commission"`
	Remaining            string `json:"remaining"`
}

// StallMonthlyExpense 是档口月度核算使用的经营支出。
type StallMonthlyExpense struct {
	SpecialReceiptsJSON    string `json:"special_receipts_json"`
	SpecialExpensesJSON    string `json:"special_expenses_json"`
	Month                  string `json:"month"`
	WaterAmount            string `json:"water_amount"`
	ElectricityAmount      string `json:"electricity_amount"`
	SocialInsuranceAmount  string `json:"social_insurance_amount"`
	DisinfectionAmount     string `json:"disinfection_amount"`
	PrivatePurchaseAmount  string `json:"private_purchase_amount"`
	SpecialReceiptAmount   string `json:"special_receipt_amount"`
	SpecialReceiptRemark   string `json:"special_receipt_remark"`
	SpecialSubsidyAmount   string `json:"special_subsidy_amount"`
	SpecialSubsidyRemark   string `json:"special_subsidy_remark"`
	InsuranceAmount        string `json:"insurance_amount"`
	SchoolFineAmount       string `json:"school_fine_amount"`
	AutomaticPayrollAmount string `json:"automatic_payroll_amount"`
	PayrollAmount          string `json:"payroll_amount"`
	TotalAmount            string `json:"total_amount"`
	ConradAmount           string `json:"conrad_amount"`
	CardIncomeAmount       string `json:"card_income_amount"`
	HuilaimiIncomeAmount   string `json:"huilaimi_income_amount"`
	LedgerPosted           bool   `json:"ledger_posted"`
}

// StallCostEntry 是自营档口成本页面的一行明细。
type StallCostEntry struct {
	ID            uint64 `json:"id"`
	Seq           int    `json:"seq,omitempty"`
	Month         string `json:"month"`
	StallID       uint64 `json:"stall_id"`
	StallName     string `json:"stall_name"`
	CostType      string `json:"cost_type"`
	CostTypeLabel string `json:"cost_type_label"`
	// Amount 是食材费用的兼容字段；月度核算统一使用 TotalAmount。
	Amount           string `json:"amount"`
	IngredientAmount string `json:"ingredient_amount"`
	RiceOilAmount    string `json:"rice_oil_amount"`
	TotalAmount      string `json:"total_amount"`
	SupplierName     string `json:"supplier_name"`
	Remark           string `json:"remark"`
	LedgerPosted     bool   `json:"ledger_posted"`
	SelfOperated     bool   `json:"self_operated"`
	AllSelfOperated  bool   `json:"all_self_operated"`
}

// Supplier 是可供档口成本对账选择的供货商资料。
type Supplier struct {
	Seq     int    `json:"seq,omitempty"`
	ID      uint64 `json:"id"`
	Name    string `json:"name"`
	Contact string `json:"contact"`
	Mobile  string `json:"mobile"`
	Remark  string `json:"remark"`
}

type StallSettings struct {
	Month       string `json:"month"`
	CanteenName string `json:"canteen_name"`
	ConradRate  string `json:"conrad_rate"`
	Remark      string `json:"remark"`
}

type LedgerRecord struct {
	Remark         string `json:"remark"`
	ID             uint64 `json:"id"`
	No             int    `json:"no"`
	Date           string `json:"date"`
	Department     string `json:"department"`
	Summary        string `json:"summary"`
	Counterparty   string `json:"counterparty"`
	Month          string `json:"month"`
	Account        string `json:"account"`
	Category       string `json:"category"`
	VoucherNo      string `json:"voucher_no"`
	Income         string `json:"income"`
	Expense        string `json:"expense"`
	Balance        string `json:"balance"`
	PayrollBatchID uint64 `json:"payroll_batch_id"`
	PayrollType    string `json:"payroll_type"`
}
type LedgerSummary struct {
	Month          string `json:"month"`
	Period         string `json:"period"`
	MonthIncome    string `json:"month_income"`
	MonthExpense   string `json:"month_expense"`
	MonthNet       string `json:"month_net"`
	ListIncome     string `json:"list_income"`
	ListExpense    string `json:"list_expense"`
	ListNet        string `json:"list_net"`
	CurrentBalance string `json:"current_balance"`
	ConradExpense  string `json:"conrad_expense"`
	YearIncome     string `json:"year_income"`
	YearExpense    string `json:"year_expense"`
	YearNet        string `json:"year_net"`
	MaxIncome      string `json:"max_income"`
	MaxExpense     string `json:"max_expense"`
	EntryCount     int    `json:"entry_count"`
}
type TrendMonth struct {
	Month          string `json:"month"`
	Income         string `json:"income"`
	Expense        string `json:"expense"`
	IncomePercent  int    `json:"income_percent"`
	ExpensePercent int    `json:"expense_percent"`
}
type AuditLog struct {
	Seq         int    `json:"seq,omitempty"`
	ID          uint64 `json:"id"`
	Time        string `json:"time"`
	Operator    string `json:"operator"`
	Module      string `json:"module"`
	Action      string `json:"action"`
	Target      string `json:"target"`
	Detail      string `json:"detail"`
	IP          string `json:"ip"`
	Result      string `json:"result"`
	ResultClass string `json:"result_class"`
}
