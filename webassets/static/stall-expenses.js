document.addEventListener("DOMContentLoaded", () => {
  const root = document.querySelector("[data-stall-monthly-expenses]");
  if (!root) return;
  const page = root.closest("[data-stalls-page]");
  const form = root.querySelector("[data-stall-monthly-expense-form]");
  const errorBox = root.querySelector("[data-stall-monthly-expense-error]");
  const state = root.querySelector("[data-save-state]");
  const retry = root.querySelector("[data-retry-expenses]");
  const posted = root.dataset.posted === "true";
  const toast = document.querySelector(".demo-toast");
  let timer;
  const showMessage = message => {
    toast.textContent = message;
    toast.classList.add("show");
    clearTimeout(timer);
    timer = setTimeout(() => toast.classList.remove("show"), 2600);
  };
  const requestJSON = async (url, options) => {
    const response = await fetch(url, options);
    const data = await response.json().catch(() => null);
    if (!response.ok || !data) throw new Error(data?.error || "操作失败，请稍后重试");
    return data;
  };

  const toggleBreakdown = (container, open) => {
    container.querySelector("[data-show-breakdown]").setAttribute("aria-expanded", open);
    container.querySelector("#settlement-breakdown").hidden = !open;
  };

  // 汇总、合并行和小计均来自同一次服务端计算。保留正在编辑的格子及滚动位置。
  const refresh = async savedCell => {
    const url = new URL(location.href);
    url.searchParams.set("month", root.dataset.month);
    url.searchParams.set("partial", "results");
    const response = await fetch(url, {cache: "no-store"});
    if (!response.ok) throw new Error("核算结果刷新失败，请重新计算");
    const doc = new DOMParser().parseFromString(await response.text(), "text/html");
    const overview = doc.querySelector("[data-settlement-overview]");
    const table = doc.querySelector(".settlement-table");
    if (!overview || !table?.tFoot) throw new Error("核算结果读取失败，请刷新页面");
    const current = page.querySelector(".settlement-table");
    const rows = Array.from(current.querySelectorAll("[data-stall-row]"));
    const updatedRows = table.querySelectorAll("[data-stall-row]");
    if (rows.length !== updatedRows.length || rows.some((row, i) =>
      row.dataset.id !== updatedRows[i].dataset.id || row.cells.length !== updatedRows[i].cells.length)) {
      throw new Error("档口列表已变化，请刷新页面");
    }
    toggleBreakdown(overview, !page.querySelector("#settlement-breakdown").hidden);
    page.querySelector("[data-settlement-overview]").replaceWith(overview);
    rows.forEach((row, i) => {
      const cells = Array.from(updatedRows[i].cells);
      Array.from(row.cells).forEach((cell, index) => {
        if (cell !== savedCell && cell.dataset.inlineEditing) return;
        if (!cell.isEqualNode(cells[index])) cell.replaceWith(cells[index]);
      });
    });
    current.tFoot.replaceWith(table.tFoot);
  };
  let pending = Promise.resolve();
  const update = (save, cell) => {
    // 串行写入，防止先发出的旧请求覆盖后一次修改。
    pending = pending.catch(() => {}).then(async () => {
      if (save) await save();
      await refresh(cell);
    });
    return pending;
  };

  const amountFormat = new Intl.NumberFormat("zh-CN", {minimumFractionDigits: 2, maximumFractionDigits: 2});
  const groups = [];
  // 回款、支出共用录入和合计逻辑，兼容只有单笔金额与备注的历史月份。
  const initGroup = group => {
    const {kind, label, amount, remark} = group.dataset;
    const rows = group.querySelector(`[data-${kind}-rows]`);
    const raw = group.querySelector("textarea").value;
    const items = (raw && JSON.parse(raw)) || [{amount, remark}];
    const read = () => Array.from(rows.children, row => ({
      amount: row.querySelector('input[type="number"]').value || "0",
      remark: row.querySelector('input[type="text"]').value
    }));
    const total = () => {
      const cents = read().reduce((sum, item) => sum + Math.round(Number(item.amount) * 100), 0);
      group.querySelector("output").textContent = "¥" + amountFormat.format(cents / 100);
    };
    const add = (item = {}) => {
      const row = document.createElement("div");
      row.setAttribute(`data-${kind}-row`, "");
      row.innerHTML = `<input type="number" min="0" step="0.01" data-${kind}-amount aria-label="${label}金额" placeholder="金额">
        <input type="text" maxlength="400" data-${kind}-remark aria-label="${label}备注" placeholder="备注（选填）">`;
      const [money, note] = row.querySelectorAll("input");
      money.value = item.amount || "";
      note.value = item.remark || "";
      if (posted) {
        money.readOnly = note.readOnly = true;
      } else {
        const remove = document.createElement("button");
        remove.type = "button";
        remove.className = "cashflow-remove";
        remove.setAttribute("aria-label", "删除" + label);
        remove.textContent = "×";
        remove.addEventListener("click", () => {
          row.remove();
          total();
          saveExpenses().catch(() => {});
        });
        row.append(remove);
      }
      rows.append(row);
      return money;
    };
    items.forEach(add);
    if (!items.length && !posted) add();
    total();
    group.querySelector(`[data-add-${kind}]`)?.addEventListener("click", () => add().focus());
    rows.addEventListener("input", total);
    groups.push({name: "special_" + kind + "s", read});
  };
  try {
    form.querySelectorAll(".cashflow-group").forEach(initGroup);
  } catch (_) {
    errorBox.textContent = "特殊收支明细读取失败，为避免覆盖原记录，请刷新后再试。";
    form.querySelectorAll("input, button").forEach(control => control.disabled = true);
    return;
  }
  const payload = () => {
    const values = Object.fromEntries(new FormData(form));
    for (const group of groups) values[group.name] = group.read().filter(item => Number(item.amount) || item.remark.trim());
    return JSON.stringify(values);
  };
  let lastSaved = payload();
  let saving;
  const showState = (text, dirty) => {
    if (!state) return;
    state.textContent = text;
    state.toggleAttribute("data-pending", dirty);
  };
  const saveExpenses = async () => {
    if (posted) return;
    if (!form.checkValidity()) {
      showState("未保存", true);
      errorBox.textContent = "请输入非负金额，最多保留两位小数。";
      throw new Error(errorBox.textContent);
    }
    // 只保存离开时的内容，上一笔返回时不能把下一格输入到一半的金额一并提交。
    const body = payload();
    if (saving?.body === body) return saving.promise;
    errorBox.textContent = "";
    if (!saving && body === lastSaved && retry.hidden) {
      showState("已保存", false);
      return;
    }
    retry.hidden = true;
    showState("正在保存…", true);
    const promise = update(async () => {
      if (body === lastSaved) return;
      await requestJSON("/api/admin/stall-monthly-expenses", {
        method: "POST", headers: {"Content-Type":"application/json"}, body
      });
      lastSaved = body;
    });
    saving = {body, promise};
    try {
      await promise;
      if (saving?.promise === promise && payload() === lastSaved) showState("已保存", false);
    } catch (error) {
      if (saving?.promise === promise) {
        showState(body === lastSaved ? "汇总待刷新" : "未保存", true);
        errorBox.textContent = error.message;
        retry.hidden = false;
      }
      throw error;
    } finally {
      if (saving?.promise === promise) saving = null;
    }
  };
  const flush = async () => {
    await saveExpenses();
    await pending;
  };
  page.settlement = {update, flush};
  if (!posted) {
    form.addEventListener("input", event => {
      showState(event.target.closest(".cashflow-group") ? "离开本行后保存" : "离开输入框后保存", true);
    });
    form.addEventListener("focusout", event => {
      if (!event.target.matches("input:read-write, .cashflow-remove")) return;
      const row = event.target.closest("[data-receipt-row], [data-expense-row]");
      if (row?.contains(event.relatedTarget)) return;
      saveExpenses().catch(() => {});
    });
    retry.addEventListener("click", () => saveExpenses().catch(() => {}));
    window.addEventListener("beforeunload", event => {
      if (payload() !== lastSaved || saving || page.querySelector("[data-inline-editing]")) {
        event.preventDefault();
        event.returnValue = "";
      }
    });
  }
  const monthInput = page.querySelector("[data-month-navigate]");
  const navigate = async url => {
    try {
      await flush();
      location.assign(url);
    } catch (error) {
      monthInput.value = root.dataset.month;
      showMessage(error.message);
    }
  };
  monthInput.addEventListener("change", () => {
    if (!monthInput.value) { monthInput.value = root.dataset.month; return; }
    const url = new URL(location.href);
    url.searchParams.set("month", monthInput.value);
    navigate(url);
  });
  page.querySelector(".stall-search").addEventListener("submit", event => {
    event.preventDefault();
    const url = new URL(event.currentTarget.action);
    url.search = new URLSearchParams(new FormData(event.currentTarget));
    navigate(url);
  });
  page.addEventListener("click", async event => {
    const disclosure = event.target.closest("[data-show-breakdown]");
    if (disclosure) toggleBreakdown(page, disclosure.getAttribute("aria-expanded") !== "true");
    const calculate = event.target.closest("[data-stall-calculate], [data-stalls-recalculate-all]");
    if (!calculate) return;
    calculate.disabled = true;
    try {
      await saveExpenses();
      await update();
      showMessage("已更新当月核算结果");
    } catch (error) { showMessage(error.message); }
    finally { calculate.disabled = false; }
  });

  root.querySelector("[data-post-monthly-expenses]")?.addEventListener("click", async (event) => {
    const button = event.currentTarget;
    errorBox.textContent = "";
    button.disabled = true;
    try {
      await flush();
      const overlay = document.createElement("div");
      overlay.className = "record-prompt";
      overlay.innerHTML = `<form class="record-prompt-card"><h3>确认 ${root.dataset.month} 月核算入账</h3><p>学校卡机、汇来米、自营优惠券、档口应收款及特殊回款计入收入。经营费用、康莱德抽点、未入账食材、档口正向交付及单独结算的汇来米计入支出。工资由工资模块入账。</p><p>请确认核算月份及入账日期。</p><label>入账日期<input name="occurred_on" type="date" required value="${root.dataset.month}-01"></label><div class="form-actions"><button class="ghost-button" type="button" data-close>取消</button><button class="primary-button" type="submit">确认入账</button></div><p class="record-inline-error" role="alert"></p></form>`;
      const close = () => { overlay.remove(); button.disabled = false; };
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
