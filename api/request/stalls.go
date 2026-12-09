package request

import (
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"
)

// StallInput 是档口基础资料；负责人直接存档口记录，不单独建人员表。
type StallInput struct {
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
}

// StallTurnoverInput 是档口每月卡机、汇来米、成本和保底基数的录入数据。
type StallTurnoverInput struct {
	StallID          uint64 `json:"stall_id"`
	Month            string `json:"month"`
	SchoolAmount     string `json:"school_amount"`
	CardAmount       string `json:"card_amount"`
	HuilaimiAmount   string `json:"huilaimi_amount"`
	CostAmount       string `json:"cost_amount"`
	GuaranteedAmount string `json:"guaranteed_amount"`
	// ManualOwnCommission 留空时按档口规则计算；填写后仅覆盖当前档口当月的我方抽成。
	ManualOwnCommission string `json:"manual_own_commission"`
	Remark              string `json:"remark"`
}

// StallSettingsInput 是指定月份的康莱德公司抽成设置。
type StallSettingsInput struct {
	Month       string `json:"month"`
	CanteenName string `json:"canteen_name"`
	ConradRate  string `json:"conrad_rate"`
	Remark      string `json:"remark"`
}

type ProfitShareInput struct {
	ID   uint64 `json:"id"`
	Name string `json:"name"`
	Rate string `json:"rate"`
}

// ProfitShareParticipantsInput 保存公共或当月覆盖的利润分成参与方；比例合计必须刚好为100%。
type ProfitShareParticipantsInput struct {
	Month        string             `json:"month"`
	Scope        string             `json:"scope"`
	Participants []ProfitShareInput `json:"participants"`
}

func (v *ProfitShareParticipantsInput) Validate() error {
	if _, err := time.Parse("2006-01", strings.TrimSpace(v.Month)); err != nil {
		return fmt.Errorf("月份格式不正确")
	}
	v.Month = strings.TrimSpace(v.Month)
	v.Scope = strings.TrimSpace(v.Scope)
	if v.Scope == "" {
		v.Scope = "monthly"
	}
	if v.Scope != "global" && v.Scope != "monthly" {
		return fmt.Errorf("分成设置范围不正确")
	}
	if len(v.Participants) < 2 {
		return fmt.Errorf("至少保留两位分成参与方")
	}
	if len(v.Participants) > 20 {
		return fmt.Errorf("分成参与方最多20位")
	}
	total := 0.0
	names := map[string]bool{}
	for index := range v.Participants {
		item := &v.Participants[index]
		item.Name = strings.TrimSpace(item.Name)
		if item.Name == "" || len([]rune(item.Name)) > 64 {
			return fmt.Errorf("第%d位参与方姓名不能为空且不超过64字", index+1)
		}
		if names[item.Name] {
			return fmt.Errorf("分成参与方名称不能重复")
		}
		names[item.Name] = true
		if err := normalizePercentage(&item.Rate, "分成比例"); err != nil {
			return fmt.Errorf("第%d位参与方：%w", index+1, err)
		}
		rate, _ := strconv.ParseFloat(item.Rate, 64)
		if rate <= 0 {
			return fmt.Errorf("第%d位参与方比例必须大于0", index+1)
		}
		total += rate
	}
	if total > 1.000001 {
		return fmt.Errorf("分成比例合计不能超过100%%，当前为%.2f%%", total*100)
	}
	if total < 0.999999 {
		return fmt.Errorf("分成比例合计必须等于100%%，当前为%.2f%%", total*100)
	}
	return nil
}

// StallMonthlyRuleInput 是指定档口指定月份的规则覆盖，不会修改档口长期资料。
type StallMonthlyRuleInput struct {
	StallID                 uint64 `json:"stall_id"`
	Month                   string `json:"month"`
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
}

func (v *StallMonthlyRuleInput) Validate() error {
	if v.StallID == 0 {
		return fmt.Errorf("档口不能为空")
	}
	if _, err := time.Parse("2006-01", strings.TrimSpace(v.Month)); err != nil {
		return fmt.Errorf("月份格式不正确")
	}
	v.Month = strings.TrimSpace(v.Month)
	if v.AllocationMode == "" {
		v.AllocationMode = "custom"
	}
	if v.AllocationMode != "custom" && v.AllocationMode != "profit_share" && v.AllocationMode != "none" {
		return fmt.Errorf("抽成模式不正确")
	}
	// 甲乙分成是全局固定口径，不由单个档口或当月规则配置。
	v.ProfitJiaRate, v.ProfitYiRate = "90", "10"
	if len([]rune(v.Remark)) > 500 {
		return fmt.Errorf("备注不能超过500字")
	}
	for _, item := range []struct {
		value, label string
	}{{v.MonthlyRent, "月租"}, {v.FixedCommissionAmount, "固定抽成金额"}, {v.DefaultGuaranteedAmount, "保底金额"}} {
		if err := validateDecimal(item.value, item.label, 100000000); err != nil {
			return err
		}
	}
	// 月度规则中的金额列为非空 DECIMAL，留空代表未设置，按0保存。
	if strings.TrimSpace(v.MonthlyRent) == "" {
		v.MonthlyRent = "0"
	}
	if strings.TrimSpace(v.FixedCommissionAmount) == "" {
		v.FixedCommissionAmount = "0"
	}
	if strings.TrimSpace(v.DefaultGuaranteedAmount) == "" {
		v.DefaultGuaranteedAmount = "0"
	}
	for _, item := range []*struct {
		value *string
		label string
	}{{&v.ProfitJiaRate, "甲分成比例"}, {&v.ProfitYiRate, "乙分成比例"}, {&v.GuaranteedRate, "保底抽成比例"}, {&v.BaseAmountRate, "营业额第一层比例"}, {&v.BaseAmountFactor, "营业额第二层比例"}, {&v.TotalAmountRate, "总营业额比例"}} {
		if err := normalizePercentage(item.value, item.label); err != nil {
			return err
		}
	}
	return nil
}

// StallMonthlyExpenseInput 保存指定月份的经营支出；人工成本始终从工资明细实发金额汇总。
type SpecialReceiptItem struct {
	Amount string `json:"amount"`
	Remark string `json:"remark"`
}

type StallMonthlyExpenseInput struct {
	SpecialReceipts       []SpecialReceiptItem `json:"special_receipts"`
	SpecialExpenses       []SpecialReceiptItem `json:"special_expenses"`
	Month                 string               `json:"month"`
	WaterAmount           string               `json:"water_amount"`
	ElectricityAmount     string               `json:"electricity_amount"`
	SocialInsuranceAmount string               `json:"social_insurance_amount"`
	DisinfectionAmount    string               `json:"disinfection_amount"`
	PrivatePurchaseAmount string               `json:"private_purchase_amount"`
	SpecialReceiptAmount  string               `json:"special_receipt_amount"`
	SpecialReceiptRemark  string               `json:"special_receipt_remark"`
	SpecialSubsidyAmount  string               `json:"special_subsidy_amount"`
	SpecialSubsidyRemark  string               `json:"special_subsidy_remark"`
	InsuranceAmount       string               `json:"insurance_amount"`
	SchoolFineAmount      string               `json:"school_fine_amount"`
}

// StallMonthlyExpenseLedgerInput 确认月度核算产生的水电、康莱德及营业收支流水。
type StallMonthlyExpenseLedgerInput struct {
	Month      string `json:"month"`
	AccountID  uint64 `json:"account_id"`
	OccurredOn string `json:"occurred_on"`
}

// StallMonthlyExpenseLedgerRevokeInput 撤销指定月份由月度核算自动生成的流水。
type StallMonthlyExpenseLedgerRevokeInput struct {
	Month string `json:"month"`
}

// StallMonthlyExtraCostInput 保存档口当月的待核算费用；暂不参与现有成本和抽成计算。
type StallMonthlyExtraCostInput struct {
	StallID uint64 `json:"stall_id"`
	Month   string `json:"month"`
	Field   string `json:"field"`
	Amount  string `json:"amount"`
}

func (v *StallMonthlyExtraCostInput) Validate() error {
	if v.StallID == 0 {
		return fmt.Errorf("档口不能为空")
	}
	v.Month = strings.TrimSpace(v.Month)
	if _, err := time.Parse("2006-01", v.Month); err != nil {
		return fmt.Errorf("月份格式不正确")
	}
	v.Field = strings.TrimSpace(v.Field)
	switch v.Field {
	case "advertising_amount", "uniform_amount", "coupon_amount":
	default:
		return fmt.Errorf("费用字段不正确")
	}
	if strings.TrimSpace(v.Amount) == "" {
		v.Amount = "0"
	}
	return validateDecimal(v.Amount, "费用金额", 100000000)
}

// StallCostInput 是档口月度成本；非自营成本仅记录和入账，不参与甲乙分配。
type StallCostInput struct {
	StallID  uint64 `json:"stall_id"`
	Month    string `json:"month"`
	CostType string `json:"cost_type"`
	// Amount 保留兼容旧客户端，等同于食材费用。
	Amount           string `json:"amount"`
	IngredientAmount string `json:"ingredient_amount"`
	RiceOilAmount    string `json:"rice_oil_amount"`
	SupplierName     string `json:"supplier_name"`
	Remark           string `json:"remark"`
	AllSelfOperated  bool   `json:"all_self_operated"`
}

// StallCostSpecialAdjustmentInput 用于在档口成本汇总表内直接维护特殊调整总额。
// 该金额不进入供货商对账，服务端会以一个汇总调整记录保存。
type StallCostSpecialAdjustmentInput struct {
	StallID uint64 `json:"stall_id"`
	Month   string `json:"month"`
	Amount  string `json:"amount"`
}

// SupplierMatrixCostInput 是供货商-档口对账矩阵中单元格的成本输入。
type SupplierMatrixCostInput struct {
	StallID          uint64 `json:"stall_id"`
	Month            string `json:"month"`
	SupplierName     string `json:"supplier_name"`
	IngredientAmount string `json:"ingredient_amount"`
	RiceOilAmount    string `json:"rice_oil_amount"`
}

func (v *SupplierMatrixCostInput) Validate() error {
	if v.StallID == 0 {
		return fmt.Errorf("档口不能为空")
	}
	if _, err := time.Parse("2006-01", strings.TrimSpace(v.Month)); err != nil {
		return fmt.Errorf("成本月份格式必须是YYYY-MM")
	}
	v.Month = strings.TrimSpace(v.Month)
	v.SupplierName = normalizeSupplierName(v.SupplierName)
	if v.SupplierName == "" || !textLength(v.SupplierName, 64) {
		return fmt.Errorf("供货商名称必填且不能超过64字")
	}
	v.IngredientAmount = strings.TrimSpace(v.IngredientAmount)
	v.RiceOilAmount = strings.TrimSpace(v.RiceOilAmount)
	if v.IngredientAmount == "" {
		v.IngredientAmount = "0"
	}
	if v.RiceOilAmount == "" {
		v.RiceOilAmount = "0"
	}
	if err := validateDecimal(v.IngredientAmount, "食材费用", 100000000); err != nil {
		return err
	}
	return validateDecimal(v.RiceOilAmount, "米油费用", 100000000)
}

// SupplierInput 是供货商基础资料，供月度档口对账选择使用。
type SupplierInput struct {
	Name    string `json:"name"`
	Contact string `json:"contact"`
	Mobile  string `json:"mobile"`
	Remark  string `json:"remark"`
}

// AdminPasswordInput 用于后台管理员修改自己的登录密码。
type AdminPasswordInput struct {
	CurrentPassword string `json:"current_password"`
	NewPassword     string `json:"new_password"`
	ConfirmPassword string `json:"confirm_password"`
}

func (v *AdminPasswordInput) Validate() error {
	if strings.TrimSpace(v.CurrentPassword) == "" {
		return fmt.Errorf("当前密码不能为空")
	}
	if len(v.NewPassword) < 8 || len(v.NewPassword) > 128 {
		return fmt.Errorf("新密码长度应为8至128位")
	}
	if v.NewPassword != v.ConfirmPassword {
		return fmt.Errorf("两次输入的新密码不一致")
	}
	if v.CurrentPassword == v.NewPassword {
		return fmt.Errorf("新密码不能与当前密码相同")
	}
	return nil
}

func (v *SupplierInput) Validate() error {
	v.Name = normalizeSupplierName(v.Name)
	v.Contact = strings.TrimSpace(v.Contact)
	v.Mobile = strings.TrimSpace(v.Mobile)
	v.Remark = strings.TrimSpace(v.Remark)
	if v.Name == "" || !textLength(v.Name, 64) {
		return fmt.Errorf("供货商名称必填且不能超过64字")
	}
	if !textLength(v.Contact, 64) || !textLength(v.Mobile, 32) || !textLength(v.Remark, 255) {
		return fmt.Errorf("供货商资料长度不正确")
	}
	return nil
}

// normalizeSupplierName 统一供货商名称中的括号和多余空格，避免同一供货商被重复建立。
func normalizeSupplierName(value string) string {
	name := strings.TrimSpace(value)
	name = strings.NewReplacer(
		" (", "（",
		" （", "（",
		"(", "（",
		")", "）",
		"（ ", "（",
		" ）", "）",
	).Replace(name)
	return name
}

// StallCostLedgerInput 将一条自营档口成本写入台账支出。
type StallCostLedgerInput struct {
	CostID     uint64 `json:"cost_id"`
	AccountID  uint64 `json:"account_id"`
	OccurredOn string `json:"occurred_on"`
}

func (v *StallCostLedgerInput) Validate() error {
	if v.CostID == 0 || v.AccountID == 0 {
		return fmt.Errorf("成本和账户不能为空")
	}
	if _, err := time.Parse("2006-01-02", strings.TrimSpace(v.OccurredOn)); err != nil {
		return fmt.Errorf("入账日期格式不正确")
	}
	return nil
}

func (v *StallCostInput) Validate() error {
	if v.StallID == 0 && !v.AllSelfOperated {
		return fmt.Errorf("档口不能为空")
	}
	if _, err := time.Parse("2006-01", strings.TrimSpace(v.Month)); err != nil {
		return fmt.Errorf("成本月份格式必须是YYYY-MM")
	}
	v.Month = strings.TrimSpace(v.Month)
	v.CostType = strings.TrimSpace(v.CostType)
	if v.CostType == "" {
		v.CostType = "other"
	}
	switch v.CostType {
	case "ingredient", "rice_oil", "water", "electricity", "labor", "other":
	default:
		return fmt.Errorf("成本类型不正确")
	}
	if v.AllSelfOperated && v.CostType != "water" && v.CostType != "electricity" {
		return fmt.Errorf("全部自营档口仅可登记水费或电费")
	}
	v.IngredientAmount = strings.TrimSpace(v.IngredientAmount)
	v.RiceOilAmount = strings.TrimSpace(v.RiceOilAmount)
	v.SupplierName = strings.TrimSpace(v.SupplierName)
	// 旧接口只传 amount，升级后把它视为食材费用，保证历史调用不丢数。
	if v.IngredientAmount == "" {
		v.IngredientAmount = strings.TrimSpace(v.Amount)
	}
	if v.IngredientAmount == "" {
		v.IngredientAmount = "0"
	}
	if v.RiceOilAmount == "" {
		v.RiceOilAmount = "0"
	}
	if err := validateDecimal(v.IngredientAmount, "食材费用", 100000000); err != nil {
		return err
	}
	if err := validateDecimal(v.RiceOilAmount, "米油费用", 100000000); err != nil {
		return err
	}
	ingredient, _ := strconv.ParseFloat(v.IngredientAmount, 64)
	riceOil, _ := strconv.ParseFloat(v.RiceOilAmount, 64)
	if ingredient+riceOil <= 0 {
		return fmt.Errorf("食材费用和米油费用不能同时为0")
	}
	if !textLength(v.SupplierName, 64) {
		return fmt.Errorf("供货商名称不能超过64字")
	}
	// amount 是历史列，始终存放食材费用。
	v.Amount = v.IngredientAmount
	if len([]rune(v.Remark)) > 255 {
		return fmt.Errorf("备注不能超过255字")
	}
	return nil
}

func (v *StallCostSpecialAdjustmentInput) Validate() error {
	if v.StallID == 0 {
		return fmt.Errorf("档口不能为空")
	}
	if _, err := time.Parse("2006-01", strings.TrimSpace(v.Month)); err != nil {
		return fmt.Errorf("成本月份格式必须是YYYY-MM")
	}
	v.Month = strings.TrimSpace(v.Month)
	v.Amount = strings.TrimSpace(v.Amount)
	if v.Amount == "" {
		v.Amount = "0"
	}
	return validateDecimal(v.Amount, "特殊调整金额", 100000000)
}

func validateDecimal(value, label string, max float64) error {
	value = strings.TrimSpace(value)
	if value == "" {
		return nil
	}
	n, err := strconv.ParseFloat(value, 64)
	if err != nil || n < 0 || n > max {
		return fmt.Errorf("%s格式不正确", label)
	}
	return nil
}

// normalizePercentage 将页面输入的百分数转换为数据库使用的小数比例。
func normalizePercentage(value *string, label string) error {
	text := strings.TrimSpace(*value)
	if text == "" {
		*value = "0"
		return nil
	}
	n, err := strconv.ParseFloat(text, 64)
	if err != nil || n < 0 || n > 100 {
		return fmt.Errorf("%s格式不正确，请填写0到100之间的百分数", label)
	}
	*value = strconv.FormatFloat(n/100, 'f', 8, 64)
	return nil
}

func (v *StallInput) Validate() error {
	v.StallNo = strings.TrimSpace(v.StallNo)
	v.Name = strings.TrimSpace(v.Name)
	v.ResponsibleName = strings.TrimSpace(v.ResponsibleName)
	v.ResponsibleMobile = strings.TrimSpace(v.ResponsibleMobile)
	if v.StallNo == "" || len([]rune(v.StallNo)) > 64 {
		return fmt.Errorf("档口编号不能为空且不能超过64字")
	}
	if v.Name == "" || len([]rune(v.Name)) > 128 {
		return fmt.Errorf("档口名称不能为空且不能超过128字")
	}
	if len([]rune(v.ResponsibleName)) > 64 || len([]rune(v.ResponsibleMobile)) > 32 || len([]rune(v.Remark)) > 500 {
		return fmt.Errorf("档口资料长度不正确")
	}
	if v.AllocationMode == "" {
		v.AllocationMode = "custom"
	}
	if v.AllocationMode != "custom" && v.AllocationMode != "profit_share" && v.AllocationMode != "none" {
		return fmt.Errorf("抽成模式不正确")
	}
	// 甲乙分成是全局固定口径，不由单个档口长期资料配置。
	v.ProfitJiaRate, v.ProfitYiRate = "90", "10"
	for _, item := range []struct {
		value, label string
	}{{v.MonthlyRent, "月租"}, {v.FixedCommissionAmount, "固定抽成金额"}, {v.DefaultGuaranteedAmount, "默认保底金额"}} {
		if err := validateDecimal(item.value, item.label, 100000000); err != nil {
			return err
		}
	}
	// 档口长期规则的金额列同样统一归零，避免浏览器留空时写入空字符串。
	if strings.TrimSpace(v.MonthlyRent) == "" {
		v.MonthlyRent = "0"
	}
	if strings.TrimSpace(v.FixedCommissionAmount) == "" {
		v.FixedCommissionAmount = "0"
	}
	if strings.TrimSpace(v.DefaultGuaranteedAmount) == "" {
		v.DefaultGuaranteedAmount = "0"
	}
	for _, item := range []*struct {
		value *string
		label string
	}{{&v.ProfitJiaRate, "甲分成比例"}, {&v.ProfitYiRate, "乙分成比例"}, {&v.GuaranteedRate, "保底抽成比例"}, {&v.BaseAmountRate, "营业额第一层比例"}, {&v.BaseAmountFactor, "营业额第二层比例"}, {&v.TotalAmountRate, "总营业额比例"}} {
		if err := normalizePercentage(item.value, item.label); err != nil {
			return err
		}
	}
	return nil
}

func (v *StallTurnoverInput) Validate() error {
	if v.StallID == 0 {
		return fmt.Errorf("档口不能为空")
	}
	if _, err := time.Parse("2006-01", strings.TrimSpace(v.Month)); err != nil {
		return fmt.Errorf("营业额月份格式必须是YYYY-MM")
	}
	for _, item := range []struct{ value, label string }{{v.CardAmount, "学校卡机营业额"}, {v.HuilaimiAmount, "汇来米营业额"}, {v.CostAmount, "成本"}, {v.GuaranteedAmount, "保底金额"}, {v.ManualOwnCommission, "手动我方抽成"}} {
		if err := validateDecimal(item.value, item.label, 1000000000); err != nil {
			return err
		}
	}
	if strings.TrimSpace(v.SchoolAmount) == "" {
		v.SchoolAmount = "0"
	}
	if strings.TrimSpace(v.CardAmount) == "" {
		v.CardAmount = "0"
	}
	if strings.TrimSpace(v.HuilaimiAmount) == "" {
		v.HuilaimiAmount = "0"
	}
	if strings.TrimSpace(v.CostAmount) == "" {
		v.CostAmount = "0"
	}
	if strings.TrimSpace(v.GuaranteedAmount) == "" {
		v.GuaranteedAmount = "0"
	}
	if len([]rune(v.Remark)) > 500 {
		return fmt.Errorf("备注不能超过500字")
	}
	return nil
}

func (v *StallSettingsInput) Validate() error {
	if _, err := time.Parse("2006-01", strings.TrimSpace(v.Month)); err != nil {
		return fmt.Errorf("抽成月份格式必须是YYYY-MM")
	}
	if v.CanteenName == "" {
		v.CanteenName = "厦门理工知行二食堂"
	}
	if len([]rune(v.CanteenName)) > 128 || len([]rune(v.Remark)) > 500 {
		return fmt.Errorf("食堂设置内容过长")
	}
	if err := normalizePercentage(&v.ConradRate, "康莱德抽成比例"); err != nil {
		return err
	}
	return nil
}

func (v *StallMonthlyExpenseInput) Validate() error {
	if v.SpecialExpenses != nil {
		if len(v.SpecialExpenses) > 100 {
			return fmt.Errorf("特殊支出最多100条")
		}
		var cents int64
		for i := range v.SpecialExpenses {
			item := &v.SpecialExpenses[i]
			if err := validateDecimal(item.Amount, "特殊支出", 1000000000); err != nil {
				return err
			}
			item.Remark = strings.TrimSpace(item.Remark)
			if len([]rune(item.Remark)) > 400 {
				return fmt.Errorf("特殊支出备注不能超过400字")
			}
			amount, _ := strconv.ParseFloat(item.Amount, 64)
			cents += int64(math.Round(amount * 100))
		}
		v.SpecialSubsidyAmount = fmt.Sprintf("%.2f", float64(cents)/100)
		v.SpecialSubsidyRemark = ""
	}
	if v.SpecialReceipts != nil {
		if len(v.SpecialReceipts) > 100 {
			return fmt.Errorf("特殊回款最多100条")
		}
		var cents int64
		for i := range v.SpecialReceipts {
			item := &v.SpecialReceipts[i]
			if err := validateDecimal(item.Amount, "特殊回款", 1000000000); err != nil {
				return err
			}
			item.Remark = strings.TrimSpace(item.Remark)
			if len([]rune(item.Remark)) > 400 {
				return fmt.Errorf("特殊回款备注不能超过400字")
			}
			amount, _ := strconv.ParseFloat(item.Amount, 64)
			cents += int64(math.Round(amount * 100))
		}
		v.SpecialReceiptAmount = fmt.Sprintf("%.2f", float64(cents)/100)
		v.SpecialReceiptRemark = ""
	}
	v.SpecialSubsidyRemark = strings.TrimSpace(v.SpecialSubsidyRemark)
	if len([]rune(v.SpecialSubsidyRemark)) > 400 {
		return fmt.Errorf("特殊补贴备注不能超过400字")
	}
	if err := validateDecimal(v.SpecialSubsidyAmount, "特殊补贴", 1000000000); err != nil {
		return err
	}
	v.SpecialReceiptRemark = strings.TrimSpace(v.SpecialReceiptRemark)
	if len([]rune(v.SpecialReceiptRemark)) > 400 {
		return fmt.Errorf("特殊回款备注不能超过400字")
	}
	if err := validateDecimal(v.SpecialReceiptAmount, "特殊回款", 1000000000); err != nil {
		return err
	}
	for _, item := range []struct{ value, label string }{{v.InsuranceAmount, "保险"}, {v.SchoolFineAmount, "学校罚款"}} {
		if err := validateDecimal(item.value, item.label, 1000000000); err != nil {
			return err
		}
	}
	if _, err := time.Parse("2006-01", strings.TrimSpace(v.Month)); err != nil {
		return fmt.Errorf("经营支出月份格式必须是YYYY-MM")
	}
	v.Month = strings.TrimSpace(v.Month)
	for _, item := range []struct{ value, label string }{{v.WaterAmount, "水费"}, {v.ElectricityAmount, "电费"}, {v.SocialInsuranceAmount, "社保"}, {v.DisinfectionAmount, "消杀费用"}, {v.PrivatePurchaseAmount, "私下采购费用"}} {
		if err := validateDecimal(item.value, item.label, 1000000000); err != nil {
			return err
		}
	}
	// 水费和电费是非空金额列；页面留空代表本月未发生，统一写入0。
	if strings.TrimSpace(v.WaterAmount) == "" {
		v.WaterAmount = "0"
	}
	if strings.TrimSpace(v.ElectricityAmount) == "" {
		v.ElectricityAmount = "0"
	}
	if strings.TrimSpace(v.SocialInsuranceAmount) == "" {
		v.SocialInsuranceAmount = "0"
	}
	if strings.TrimSpace(v.DisinfectionAmount) == "" {
		v.DisinfectionAmount = "0"
	}
	if strings.TrimSpace(v.PrivatePurchaseAmount) == "" {
		v.PrivatePurchaseAmount = "0"
	}
	return nil
}

func (v *StallMonthlyExpenseLedgerInput) Validate() error {
	if _, err := time.Parse("2006-01", strings.TrimSpace(v.Month)); err != nil {
		return fmt.Errorf("经营支出月份格式必须是YYYY-MM")
	}
	v.Month = strings.TrimSpace(v.Month)
	if v.OccurredOn == "" {
		v.OccurredOn = v.Month + "-01"
	}
	occurredOn, err := time.Parse("2006-01-02", v.OccurredOn)
	if err != nil {
		return fmt.Errorf("入账日期格式必须是YYYY-MM-DD")
	}
	// 月度核算只能写入所选月份，避免确认历史月份时误把流水记到其他月份。
	if occurredOn.Format("2006-01") != v.Month {
		return fmt.Errorf("入账日期必须属于核算月份%s", v.Month)
	}
	return nil
}

func (v *StallMonthlyExpenseLedgerRevokeInput) Validate() error {
	v.Month = strings.TrimSpace(v.Month)
	if _, err := time.Parse("2006-01", v.Month); err != nil {
		return fmt.Errorf("经营支出月份格式必须是YYYY-MM")
	}
	return nil
}
