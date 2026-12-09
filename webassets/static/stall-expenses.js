document.addEventListener("DOMContentLoaded", () => {
  const root = document.querySelector("[data-stall-monthly-expenses]");
  if (!root) return;

  const form = root.querySelector("[data-stall-monthly-expense-form]");
  const errorBox = root.querySelector("[data-stall-monthly-expense-error]");
  const toast = document.querySelector(".demo-toast");
  let autoSaveTimer;
  let saving = false;
  let timer;
  const showMessage = (message) => {
    if (!toast) return;
    toast.textContent = message;
    toast.classList.add("show");
    clearTimeout(timer);
    timer = setTimeout(() => toast.classList.remove("show"), 2600);
  };
  const requestJSON = async (url, options = {}) => {
    const response = await fetch(url, options);
    const data = await response.json().catch(() => ({}));
    if (!response.ok) throw new Error(data.error || "操作失败，请稍后重试");
    return data;
  };
  const escapeHTML = (value) => String(value ?? "").replace(/[&<>'"]/g, (char) => ({"&":"&amp;","<":"&lt;",">":"&gt;","'":"&#39;",'"':"&quot;"})[char]);

  const receiptRoot = form.querySelector("[data-special-receipts]");
  const receiptRows = receiptRoot?.querySelector("[data-receipt-rows]");
  const posted = receiptRoot?.dataset.posted === "true";
  const addReceipt = (item = {}) => {
    const row = document.createElement("div");
    row.dataset.receiptRow = "";
    row.innerHTML = `<input type="number" min="0" step="0.01" data-receipt-amount aria-label="特殊回款金额" value="${escapeHTML(item.amount || "0.00")}" ${posted ? "readonly" : ""}><input type="text" maxlength="400" data-receipt-remark aria-label="特殊回款备注" placeholder="备注（选填）" value="${escapeHTML(item.remark || "")}" ${posted ? "readonly" : ""}>${posted ? "" : '<button type="button" class="cashflow-remove" data-remove-receipt>删除</button>'}`;
    receiptRows.appendChild(row);
  };
  if (receiptRoot) {
    const raw = receiptRoot.querySelector("[data-receipts-json]").value;
    const items = raw ? JSON.parse(raw) : [{amount:form.elements.special_receipt_amount.value,remark:form.elements.special_receipt_remark.value}];
    items.forEach(addReceipt);
    receiptRoot.querySelector("[data-add-receipt]").hidden = posted;
    receiptRoot.addEventListener("click", event => {
      if (event.target.closest("[data-add-receipt]")) addReceipt();
      if (event.target.closest("[data-remove-receipt]")) { event.target.closest("[data-receipt-row]").remove(); form.requestSubmit(); }
    });
    receiptRows.addEventListener("input", () => { clearTimeout(autoSaveTimer); });
 receiptRows.addEventListener("focusout", () => { clearTimeout(autoSaveTimer); autoSaveTimer=setTimeout(() => { if (!receiptRows.contains(document.activeElement)) form.requestSubmit(); }, 250); });
  }
  const expenseRoot = form.querySelector("[data-special-expenses]");
  const expenseRows = expenseRoot?.querySelector("[data-expense-rows]");
  const expensePosted = expenseRoot?.dataset.posted === "true";
  const addExpense = (item = {}) => {
    const row = document.createElement("div");
    row.dataset.expenseRow = "";
    row.innerHTML = `<input type="number" min="0" step="0.01" data-expense-amount aria-label="特殊支出金额" value="${escapeHTML(item.amount || "0.00")}" ${expensePosted ? "readonly" : ""}><input type="text" maxlength="400" data-expense-remark aria-label="特殊支出备注" placeholder="备注（选填）" value="${escapeHTML(item.remark || "")}" ${expensePosted ? "readonly" : ""}>${expensePosted ? "" : '<button type="button" class="cashflow-remove" data-remove-expense>删除</button>'}`;
    expenseRows.appendChild(row);
  };
  if (expenseRoot) {
    const raw = expenseRoot.querySelector("[data-expenses-json]").value;
    const items = raw ? JSON.parse(raw) : [{amount:form.elements.special_subsidy_amount.value,remark:form.elements.special_subsidy_remark.value}];
    items.forEach(addExpense);
    expenseRoot.querySelector("[data-add-expense]").hidden = expensePosted;
    expenseRoot.addEventListener("click", event => {
      if (event.target.closest("[data-add-expense]")) addExpense();
      if (event.target.closest("[data-remove-expense]")) { event.target.closest("[data-expense-row]").remove(); form.requestSubmit(); }
    });
    expenseRows.addEventListener("input", () => { clearTimeout(autoSaveTimer); });
 expenseRows.addEventListener("focusout", () => { clearTimeout(autoSaveTimer); autoSaveTimer=setTimeout(() => { if (!expenseRows.contains(document.activeElement)) form.requestSubmit(); }, 250); });
  }
  // 金额输入完成或离开输入框后直接保存，避免再额外点击保存按钮。
  form?.querySelectorAll('input[name="water_amount"], input[name="electricity_amount"], input[name="social_insurance_amount"], input[name="disinfection_amount"], input[name="private_purchase_amount"], input[name="special_receipt_amount"], input[name="special_receipt_remark"], input[name="special_subsidy_amount"], input[name="special_subsidy_remark"], input[name="insurance_amount"], input[name="school_fine_amount"]').forEach((input) => {
    const saveWhenReady = () => {
      clearTimeout(autoSaveTimer);
      if (input.value === "") return;
      autoSaveTimer = setTimeout(() => form.requestSubmit(), 800);
    };
    input.addEventListener("input", () => {
      saveWhenReady();
    });
    input.addEventListener("change", () => {
      clearTimeout(autoSaveTimer);
      form.requestSubmit();
    });
  });

  form?.addEventListener("submit", async (event) => {
    event.preventDefault();
    if (saving) return;
    saving = true;
    errorBox.textContent = "";
    const submitButton = form.querySelector('[type="submit"]');
    const values = Object.fromEntries(new FormData(form));
    if (receiptRows) values.special_receipts = Array.from(receiptRows.querySelectorAll("[data-receipt-row]"), row => ({amount:row.querySelector("[data-receipt-amount]").value || "0",remark:row.querySelector("[data-receipt-remark]").value}));
    if (expenseRows) values.special_expenses = Array.from(expenseRows.querySelectorAll("[data-expense-row]"), row => ({amount:row.querySelector("[data-expense-amount]").value || "0",remark:row.querySelector("[data-expense-remark]").value}));
    submitButton.disabled = true;
    try {
      await requestJSON("/api/admin/stall-monthly-expenses", {method: "POST", headers: {"Content-Type": "application/json"}, body: JSON.stringify(values)});
      showMessage("当月经营支出已保存。");
      window.location.reload();
    } catch (error) {
      errorBox.textContent = error.message;
    } finally {
      submitButton.disabled = false;
      saving = false;
    }
  });

  root.querySelector("[data-post-monthly-expenses]")?.addEventListener("click", async (event) => {
    const button = event.currentTarget;
    errorBox.textContent = "";
    button.disabled = true;
    try {
      const overlay = document.createElement("div");
      overlay.className = "record-prompt";
      overlay.innerHTML = `<form class="record-prompt-card"><h3>确认 ${escapeHTML(root.dataset.month)} 月核算入账</h3><p>学校卡机、汇来米分别记为收入；水费、电费、社保、消杀费用、私下采购费用、康莱德卡机抽点、全部未入账档口成本、实际需交付档口金额及每日鲜果汇来米交付分别记为支出。流水会记入当前核算月份，日期可改为该月内任一天；无需填写对方账户。</p><label>入账日期<input name="occurred_on" type="date" required value="${escapeHTML(root.dataset.month)}-01"></label><div class="form-actions"><button class="ghost-button" type="button" data-close>取消</button><button class="primary-button" type="submit">确认入账</button></div><p class="record-inline-error" role="alert"></p></form>`;
      const close = () => overlay.remove();
      overlay.querySelector("[data-close]").addEventListener("click", close);
      overlay.addEventListener("click", (clickEvent) => { if (clickEvent.target === overlay) close(); });
      overlay.querySelector("form").addEventListener("submit", async (submitEvent) => {
        submitEvent.preventDefault();
        const submitButton = submitEvent.currentTarget.querySelector('[type="submit"]');
        const dialogError = submitEvent.currentTarget.querySelector(".record-inline-error");
        submitButton.disabled = true;
        try {
          const values = Object.fromEntries(new FormData(submitEvent.currentTarget));
          values.month = root.dataset.month;
          await requestJSON("/api/admin/stall-monthly-expenses/ledger", {method: "POST", headers: {"Content-Type": "application/json"}, body: JSON.stringify(values)});
          showMessage("月度营业收入和经营支出已计入台账。");
          window.location.reload();
        } catch (error) {
          dialogError.textContent = error.message;
          submitButton.disabled = false;
        }
      });
      document.body.append(overlay);
    } catch (error) {
      errorBox.textContent = error.message;
      button.disabled = false;
    }
  });

  root.querySelector("[data-revoke-monthly-expenses]")?.addEventListener("click", async (event) => {
    const button = event.currentTarget;
    if (!window.confirm(`确定撤销 ${root.dataset.month} 月核算入账吗？自动生成的收入、支出流水会作废保留审计记录，档口成本恢复为未入账，可修改后重新确认。`)) return;
    errorBox.textContent = "";
    button.disabled = true;
    try {
      await requestJSON("/api/admin/stall-monthly-expenses/ledger/revoke", {method: "POST", headers: {"Content-Type": "application/json"}, body: JSON.stringify({month: root.dataset.month})});
      showMessage("本月核算入账已撤销，可修改后重新确认。");
      window.location.reload();
    } catch (error) {
      errorBox.textContent = error.message;
      button.disabled = false;
    }
  });
});
