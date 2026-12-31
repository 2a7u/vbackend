    // =========================================================================
    // TAB 4: WALLET, ZAINCASH, LEDGER & AGENT CREDIT LIMITS
    // =========================================================================
    async function loadWalletTab() {
      if (!allUsers.length) await loadUsers();
      populateStatementUsers();
      await Promise.all([
        loadZainCashTransactions(),
        loadIntegritySummary(),
        loadLedgerEntries(),
        loadAgentDebts()
      ]);
    }

    async function openQuickWalletAdjust() {
      if (!allUsers.length) await loadUsers();
      const wrap = document.getElementById('wallet-adjust-user-select-wrap');
      const sel = document.getElementById('wallet-adjust-user-select');
      if (wrap && sel) {
        sel.innerHTML = allUsers.map(u => `<option value="${u.id}">${escapeHtml(u.store_name || u.full_name || u.email)} (${formatIQD(u.wallet_balance || 0)})</option>`).join('');
        wrap.classList.remove('hidden');
        if (allUsers.length > 0) onWalletSelectUser(allUsers[0].id);
      }
      openModal('modal-wallet-adjust');
    }

    function onWalletSelectUser(uid) {
      const u = allUsers.find(x => String(x.id) === String(uid));
      if (!u) return;
      document.getElementById('wallet-adjust-user-id').value = u.id;
      document.getElementById('wallet-adjust-user-name').innerText = (u.store_name || u.full_name || u.email) + ' (' + u.email + ')';
      document.getElementById('wallet-adjust-current-balance').innerText = 'الرصيد الحالي: ' + formatIQD(u.wallet_balance || 0);
    }

    function openWalletAdjustModal(userId) {
      const wrap = document.getElementById('wallet-adjust-user-select-wrap');
      if (wrap) wrap.classList.add('hidden');
      const u = allUsers.find(x => x.id === userId);
      if (!u) return;
      document.getElementById('wallet-adjust-user-id').value = u.id;
      document.getElementById('wallet-adjust-user-name').innerText = (u.store_name || u.full_name) + ' (' + u.email + ')';
      document.getElementById('wallet-adjust-current-balance').innerText = 'الرصيد الحالي: ' + formatIQD(u.wallet_balance || 0);
      document.getElementById('wallet-adjust-amount').value = '';
      document.getElementById('wallet-adjust-notes').value = '';
      openModal('modal-wallet-adjust');
    }

    async function handleWalletAdjustment(e) {
      e.preventDefault();
      const userId = document.getElementById('wallet-adjust-user-id').value;
      const type = document.getElementById('wallet-adjust-type').value;
      const amount = parseInt(document.getElementById('wallet-adjust-amount').value, 10);
      const notes = document.getElementById('wallet-adjust-notes').value.trim();

      try {
        const res = await apiFetch('/api/admin/users/' + userId + '/wallet', {
          method: 'POST',
          body: JSON.stringify({ type, amount, notes })
        });
        const data = await res.json();
        if (!res.ok) throw new Error(data.error || 'فشل تعديل الرصيد');

        closeModal('modal-wallet-adjust');
        showToast('تم تنفيذ القيد المالي بنجاح');
        await loadUsers();
        if (currentTab === 'wallet') loadWalletTab();
      } catch (err) {
        showToast(err.message, 'error');
      }
    }

    async function loadZainCashTransactions() {
      const tbody = document.getElementById('zaincash-table-body');
      const mobileCards = document.getElementById('zaincash-mobile-cards');
      if (!tbody && !mobileCards) return;
      try {
        const res = await apiFetch('/api/admin/zaincash-transactions');
        const data = await res.json();
        if (res.ok && Array.isArray(data)) {
          if (data.length === 0) {
            if (tbody) tbody.innerHTML = '<tr><td colspan="7" class="py-8 text-center text-slate-400 font-bold">لا توجد حركات زين كاش مسجلة</td></tr>';
            if (mobileCards) mobileCards.innerHTML = '<div class="py-8 text-center text-slate-400 text-xs font-bold">لا توجد حركات زين كاش مسجلة</div>';
            return;
          }
          if (mobileCards) {
            mobileCards.innerHTML = data.map(tx => {
              const purposeBadge = tx.purpose === 'subscription'
                ? '<span class="px-2 py-0.5 rounded-full text-[10px] font-black bg-[#8BB9D9]/25 text-[#0F172A]">تفعيل باقة</span>'
                : '<span class="px-2 py-0.5 rounded-full text-[10px] font-black bg-[#E8F1F8] text-[#0F766E]">شحن محفظة</span>';
              const statusColor = tx.status === 'SUCCESS' ? 'bg-[#E8F1F8]/60 text-[#072B4F]' : 'bg-[#8BB9D9]/25 text-[#B45309]';
              return `
                <div class="p-3.5 rounded-2xl bg-slate-50/70 border border-slate-200/80 space-y-2">
                  <div class="flex items-center justify-between gap-2">
                    <span class="font-black text-xs text-[#0F172A]">${escapeHtml(tx.store_name || tx.email || 'مشترك')}</span>
                    <span class="font-black text-sm text-[#072B4F]">${formatIQD(tx.amount)}</span>
                  </div>
                  <div class="flex items-center justify-between text-[10px]">
                    ${purposeBadge}
                    <span class="px-2 py-0.5 rounded-full font-black ${statusColor}">${escapeHtml(tx.status === 'SUCCESS' ? 'مكتملة' : tx.status)}</span>
                    <span class="text-slate-400">${formatBaghdad(tx.created_at)}</span>
                  </div>
                </div>
              `;
            }).join('');
          }
          if (tbody) {
            tbody.innerHTML = data.map(tx => {
              const purposeBadge = tx.purpose === 'subscription'
                ? '<span class="px-2 py-0.5 rounded-full text-[10px] font-black bg-[#8BB9D9]/25 text-[#0F172A]">تفعيل باقة</span>'
                : '<span class="px-2 py-0.5 rounded-full text-[10px] font-black bg-[#E8F1F8]/70 text-[#0F766E]">شحن محفظة</span>';
              const statusColor = tx.status === 'SUCCESS' ? 'bg-[#E8F1F8]/60 text-[#072B4F]' : 'bg-[#8BB9D9]/25 text-[#B45309]';
              return `
                <tr class="hover:bg-slate-50 transition">
                  <td class="py-3 px-3 font-mono font-bold text-[#475569]">#${tx.id}</td>
                  <td class="py-3 px-3 font-bold text-[#0F172A]">${escapeHtml(tx.store_name || tx.email || 'مشترك')}</td>
                  <td class="py-3 px-3">${purposeBadge}</td>
                  <td class="py-3 px-3 font-black text-[#072B4F]">${formatIQD(tx.amount)}</td>
                  <td class="py-3 px-3"><span class="px-2 py-0.5 rounded-full text-[10px] font-black ${statusColor}">${escapeHtml(tx.status === 'SUCCESS' ? 'مكتملة' : tx.status)}</span></td>
                  <td class="py-3 px-3 font-mono text-[11px] text-[#475569]" dir="ltr" style="text-align:right">${escapeHtml(tx.transaction_id || tx.order_id || '—')}</td>
                  <td class="py-3 px-3 text-[11px] text-slate-400">${formatBaghdad(tx.created_at)}</td>
                </tr>
              `;
            }).join('');
          }
        }
      } catch (err) {
        if (tbody) tbody.innerHTML = '<tr><td colspan="7" class="py-8 text-center text-[#EF4444] font-bold">خطأ في تحميل حركات زين كاش</td></tr>';
      }
    }

    async function loadLedgerEntries() {
      const tbody = document.getElementById('ledger-table-body');
      const mobileCards = document.getElementById('ledger-mobile-cards');
      if (!tbody && !mobileCards) return;
      try {
        const res = await apiFetch('/api/admin/fintech/ledger');
        const data = await res.json();
        const entries = Array.isArray(data) ? data : (data && Array.isArray(data.entries) ? data.entries : null);
        if (res.ok && entries) {
          if (entries.length === 0) {
            if (tbody) tbody.innerHTML = '<tr><td colspan="8" class="py-8 text-center text-slate-400 font-bold">لا توجد حركات في السجل المالي</td></tr>';
            if (mobileCards) mobileCards.innerHTML = '<div class="py-8 text-center text-slate-400 text-xs font-bold">لا توجد حركات في السجل المالي</div>';
            return;
          }
          if (mobileCards) {
            mobileCards.innerHTML = entries.map(entry => `
              <div class="p-3.5 rounded-2xl bg-slate-50/70 border border-slate-200/80 space-y-1.5">
                <div class="flex items-center justify-between">
                  <span class="font-black text-xs text-[#0F172A]">${escapeHtml(entry.account_name || 'حساب #' + entry.account_id)}</span>
                  <span class="px-2 py-0.5 rounded-full text-[10px] font-black bg-[#E8F1F8] text-[#0F766E]">${escapeHtml(entry.ref_type)}</span>
                </div>
                <div class="flex items-center justify-between text-xs font-black">
                  <span class="${entry.credit > 0 ? 'text-[#072B4F]' : 'text-[#EF4444]'}">${entry.credit > 0 ? '+' + formatIQD(entry.credit) : '-' + formatIQD(entry.debit)}</span>
                  <span class="text-[#0F172A]">الرصيد: ${formatIQD(entry.balance_after)}</span>
                </div>
                <div class="text-[10px] text-slate-400">${formatBaghdad(entry.created_at)}</div>
              </div>
            `).join('');
          }
          if (tbody) {
            tbody.innerHTML = entries.map(entry => `
              <tr class="hover:bg-slate-50 transition">
                <td class="py-3 px-3 font-mono font-bold text-[#475569]">#${entry.id}<span class="text-[10px] text-slate-400 block">${escapeHtml(entry.tx_id || '')}</span></td>
                <td class="py-3 px-3 font-bold text-[#0F172A]">${escapeHtml(entry.account_name || 'حساب #' + entry.account_id)}</td>
                <td class="py-3 px-3 font-black text-[#EF4444]">${entry.debit > 0 ? formatIQD(entry.debit) : '—'}</td>
                <td class="py-3 px-3 font-black text-[#072B4F]">${entry.credit > 0 ? formatIQD(entry.credit) : '—'}</td>
                <td class="py-3 px-3 font-black text-[#0F172A]">${formatIQD(entry.balance_after)}</td>
                <td class="py-3 px-3"><span class="px-2 py-0.5 rounded-full text-[10px] font-black bg-[#E8F1F8]/60 text-[#0F766E]">${escapeHtml(entry.ref_type)}</span></td>
                <td class="py-3 px-3 text-slate-400 text-[11px]">${formatBaghdad(entry.created_at)}</td>
                <td class="py-3 px-3 font-mono text-[10px] text-slate-400 truncate max-w-xs" dir="ltr" title="${escapeHtml(entry.hash || '')}">${entry.hash ? escapeHtml(entry.hash.substring(0, 16)) + '...' : '—'}</td>
              </tr>
            `).join('');
          }
        }
      } catch (err) {
        if (tbody) tbody.innerHTML = '<tr><td colspan="8" class="py-8 text-center text-[#EF4444] font-bold">خطأ في قراءة السجل المالي</td></tr>';
      }
    }

    async function loadIntegritySummary() {
      try {
        const res = await apiFetch('/api/admin/fintech/integrity/alerts');
        const alerts = await res.json();
        const card = document.getElementById('integrity-status-card');
        const title = document.getElementById('integrity-status-title');
        const desc = document.getElementById('integrity-status-desc');
        const checked = document.getElementById('integrity-last-checked');
        if (checked) checked.innerText = new Date().toLocaleTimeString('en-US', { timeZone: 'Asia/Baghdad', hour: '2-digit', minute: '2-digit', hour12: true });
        if (!card || !title || !desc) return;

        if (res.ok && Array.isArray(alerts) && alerts.length > 0) {
          card.className = 'p-4 rounded-3xl bg-rose-50 border border-rose-200 flex flex-col md:flex-row md:items-center justify-between gap-4';
          title.className = 'font-black text-sm text-rose-900';
          title.innerText = 'تنبيه: تم رصد ' + alerts.length + ' عدم تطابق في السجل المالي!';
          desc.className = 'text-xs text-rose-700 mt-0.5';
          desc.innerText = 'يرجى مراجعة القيود وتشغيل المطابقة الفورية.';
        } else {
          card.className = 'p-4 rounded-3xl bg-[#E8F1F8]/50 border border-[#031A31]/40 flex flex-col md:flex-row md:items-center justify-between gap-4';
          title.className = 'font-black text-sm text-slate-900';
          title.innerText = 'سلاسل السجل المالي سليمة 100% ومطابقة محاسبياً';
          desc.className = 'text-xs text-[#0F766E] mt-0.5';
          desc.innerText = 'جميع القيود والأرصدة التراكمية متطابقة.';
        }
      } catch (e) {
        console.error('Integrity check error:', e);
      }
    }

    async function triggerIntegrityCheck() {
      const btn = document.getElementById('btn-verify-integrity');
      if (btn) btn.disabled = true;
      try {
        const res = await apiFetch('/api/admin/fintech/integrity/verify', { method: 'POST' });
        const data = await res.json();
        if (!res.ok) throw new Error(data.error || 'فشل الفحص');
        showToast(data.message || 'اكتمل فحص سلاسل السجل المالي بنجاح');
        loadIntegritySummary();
      } catch (err) {
        showToast(err.message, 'error');
      } finally {
        if (btn) btn.disabled = false;
      }
    }

    async function loadAgentDebts() {
      const tbody = document.getElementById('agent-debts-table-body');
      if (!tbody) return;
      try {
        const res = await apiFetch('/api/admin/fintech/wallets/debts');
        const data = await res.json();
        if (res.ok && Array.isArray(data)) {
          if (data.length === 0) {
            tbody.innerHTML = '<tr><td colspan="6" class="py-6 text-center text-slate-400 font-bold">لا توجد حسابات بسقف ائتمان أو مديونية</td></tr>';
            return;
          }
          tbody.innerHTML = data.map(a => {
            const avail = (a.wallet_balance || 0) + (a.credit_limit || 0);
            const debt = a.wallet_balance < 0 ? Math.abs(a.wallet_balance) : 0;
            return `
              <tr class="hover:bg-slate-50 transition">
                <td class="py-3 px-3">
                  <div class="font-bold text-slate-800">${escapeHtml(a.store_name || a.full_name || a.email)}</div>
                  <div class="text-[10px] text-slate-400 font-mono">${escapeHtml(a.email)}</div>
                </td>
                <td class="py-3 px-3 font-black ${a.wallet_balance < 0 ? 'text-rose-600' : 'text-[#072B4F]'}">${formatIQD(a.wallet_balance)}</td>
                <td class="py-3 px-3 font-black text-[#072B4F]">${formatIQD(a.credit_limit || 0)}</td>
                <td class="py-3 px-3 font-black text-slate-800">${formatIQD(avail)}</td>
                <td class="py-3 px-3 font-black text-rose-600">${formatIQD(debt)}</td>
                <td class="py-3 px-3 text-center">
                  <button onclick="openSetCreditLimitModal(${a.id}, ${a.credit_limit || 0})" class="px-2.5 py-1 bg-slate-100 hover:bg-slate-200 text-slate-700 rounded-lg text-xs font-bold transition">تعديل السقف</button>
                </td>
              </tr>
            `;
          }).join('');
        }
      } catch (err) {
        tbody.innerHTML = '<tr><td colspan="6" class="py-6 text-center text-rose-500 font-bold">خطأ في تحميل سقوف الائتمان</td></tr>';
      }
    }

    function openSetCreditLimitModal(userId, currentLimit) {
      const select = document.getElementById('credit-limit-user-select');
      if (select) {
        select.innerHTML = allUsers.map(u => `
          <option value="${u.id}" ${u.id === userId ? 'selected' : ''}>${escapeHtml(u.store_name || u.email)} (${formatIQD(u.wallet_balance || 0)})</option>
        `).join('');
      }
      document.getElementById('credit-limit-amount').value = currentLimit || 0;
      openModal('modal-set-credit-limit');
    }

    async function handleSaveCreditLimit(e) {
      e.preventDefault();
      const userId = document.getElementById('credit-limit-user-select').value;
      const limit = parseInt(document.getElementById('credit-limit-amount').value, 10) || 0;
      try {
        const res = await apiFetch('/api/admin/fintech/wallets/' + userId + '/credit-limit', {
          method: 'POST',
          body: JSON.stringify({ credit_limit: limit })
        });
        const data = await res.json();
        if (!res.ok) throw new Error(data.error || 'فشل تحديث السقف');
        closeModal('modal-set-credit-limit');
        showToast('تم تحديث سقف الائتمان بنجاح');
        loadAgentDebts();
      } catch (err) {
        showToast(err.message, 'error');
      }
    }

    function populateStatementUsers() {
      const sel = document.getElementById('statement-user-select');
      if (!sel) return;
      sel.innerHTML = '<option value="">-- اختر المشترك --</option>' + allUsers.map(u => `
        <option value="${u.id}">${escapeHtml(u.store_name || u.full_name)} (${escapeHtml(u.email)})</option>
      `).join('');
    }

    let lastStatementData = null;
    async function generateAccountStatement() {
      const userId = document.getElementById('statement-user-select').value;
      if (!userId) {
        showToast('يرجى اختيار المشترك المطلوب', 'error');
        return;
      }
      try {
        const res = await apiFetch('/api/admin/fintech/statements/' + userId);
        const data = await res.json();
        if (!res.ok) throw new Error(data.error || 'فشل توليد كشف الحساب');
        lastStatementData = data;
        const u = data.user || data;
        const stmtName = u.store_name || u.full_name || data.user_name || u.email || data.email || 'مشترك';
        const stmtBal = u.current_balance !== undefined ? u.current_balance : (data.current_balance || 0);

        document.getElementById('statement-header-info').innerText = 'المشترك: ' + stmtName + ' | الرصيد: ' + formatIQD(stmtBal);
        const body = document.getElementById('statement-content-body');
        const entries = Array.isArray(data.entries) ? data.entries : [];
        body.innerHTML = `
          <div class="p-4 bg-slate-50 rounded-2xl border border-slate-200 grid grid-cols-3 gap-2 text-center">
            <div><span class="text-slate-400 block text-[10px]">الرصيد الحالي</span><span class="font-black text-slate-800">${formatIQD(stmtBal)}</span></div>
            <div><span class="text-slate-400 block text-[10px]">مجموع الإيداعات</span><span class="font-black text-[#072B4F]">${formatIQD(data.total_credits || 0)}</span></div>
            <div><span class="text-slate-400 block text-[10px]">مجموع السحوبات</span><span class="font-black text-rose-600">${formatIQD(data.total_debits || 0)}</span></div>
          </div>
          <table class="w-full text-right border-collapse text-[11px] mt-2">
            <thead>
              <tr class="bg-slate-100 border-b border-slate-200 text-slate-600 font-bold">
                <th class="p-2">#</th><th class="p-2">المدين</th><th class="p-2">الدائن</th><th class="p-2">الرصيد</th><th class="p-2">المرجع</th><th class="p-2">التوقيت</th>
              </tr>
            </thead>
            <tbody>
              ${entries.map(e => `
                <tr class="border-b border-slate-100">
                  <td class="p-2 font-mono">#${e.id}</td>
                  <td class="p-2 font-bold text-rose-600">${e.debit > 0 ? formatIQD(e.debit) : '—'}</td>
                  <td class="p-2 font-bold text-[#072B4F]">${e.credit > 0 ? formatIQD(e.credit) : '—'}</td>
                  <td class="p-2 font-black text-slate-800">${formatIQD(e.balance_after)}</td>
                  <td class="p-2">${escapeHtml(e.ref_type)}</td>
                  <td class="p-2 text-slate-500">${formatBaghdad(e.created_at)}</td>
                </tr>
              `).join('')}
            </tbody>
          </table>
        `;
        openModal('modal-statement');
      } catch (err) {
        showToast(err.message, 'error');
      }
    }

    function shareStatementWhatsApp() {
      if (!lastStatementData) return;
      const u = lastStatementData.user || lastStatementData;
      const name = u.store_name || u.full_name || lastStatementData.user_name || u.email || '';
      const bal = u.current_balance !== undefined ? u.current_balance : (lastStatementData.current_balance || 0);
      const text = encodeURIComponent('كشف حساب رسمي من منصة فينوس POS للمشترك ' + name + ' برصيد: ' + formatIQD(bal));
      window.open('https://api.whatsapp.com/send?text=' + text, '_blank');
    }

    // =========================================================================
    // TAB 5: DIGITAL CARDS CATALOG, TIER PRICING & ENCRYPTED VAULT UPLOAD
    // =========================================================================
    let allDigitalCards = [];
    let allPriceTiers = [];

    async function loadDigitalCards() {
      const grid = document.getElementById('cards-grid');
      const vBody = document.getElementById('vouchers-table-body');
      try {
        const [cardsRes, vouchersRes, tiersRes] = await Promise.all([
          apiFetch('/api/admin/cards'),
          apiFetch('/api/admin/vouchers'),
          apiFetch('/api/admin/pricing/tiers')
        ]);

        const cards = await cardsRes.json();
        const vData = await vouchersRes.json();
        const tiers = await tiersRes.json();
        const stockMap = (vData && vData.stock) ? vData.stock : {};

        if (tiersRes.ok && Array.isArray(tiers)) {
          allPriceTiers = tiers;
          renderPriceTiers(tiers);
        }

        if (cardsRes.ok && Array.isArray(cards)) {
          allDigitalCards = cards;
          if (cards.length === 0) {
            grid.innerHTML = '<div class="col-span-full py-12 text-center text-slate-400 font-bold">لا توجد بطاقات مضافة في الكتالوج</div>';
          } else {
            grid.innerHTML = cards.map(c => {
              const slugKey = (c.category || '').toLowerCase() + '_' + Math.round(c.sell_price || 0);
              const availCount = stockMap[String(c.id)] || stockMap[slugKey] || stockMap[c.title] || 0;
              return `
                <div class="bg-white p-5 rounded-3xl border border-slate-200/80 shadow-sm space-y-3">
                  <div class="flex items-center justify-between">
                    <div class="font-black text-sm text-slate-800">${escapeHtml(c.title)}</div>
                    <span class="px-2 py-0.5 rounded-full text-[10px] font-black bg-[#E8F1F8]/60 text-brand">${escapeHtml(c.category || 'عام')}</span>
                  </div>
                  <div class="p-3 bg-slate-50 rounded-2xl flex items-center justify-between text-xs">
                    <div><span class="text-slate-400 block text-[10px]">سعر البيع</span><span class="font-black text-[#072B4F]">${formatIQD(c.sell_price)}</span></div>
                    <div><span class="text-slate-400 block text-[10px]">التكلفة</span><span class="font-black text-slate-600">${formatIQD(c.buy_price)}</span></div>
                    <div><span class="text-slate-400 block text-[10px]">بالمخزن</span><span class="font-black ${availCount < 5 ? 'text-rose-600' : 'text-brand'}">${availCount}</span></div>
                  </div>
                  <div class="flex items-center justify-between gap-2 pt-1">
                    <button onclick="openEditCardModal(${c.id})" class="flex-1 py-1.5 bg-slate-100 hover:bg-slate-200 text-slate-700 rounded-xl text-[11px] font-bold">تعديل</button>
                    <button onclick="openUploadForCard(${c.id})" class="flex-1 py-1.5 bg-[#E8F1F8]/55 hover:bg-[#E8F1F8] text-[#0F766E] rounded-xl text-[11px] font-bold">رفع أكواد</button>
                    <button onclick="deleteDigitalCard(${c.id}, '${escapeHtml(c.title)}')" title="حذف" class="p-1.5 bg-rose-50 hover:bg-rose-100 text-[#EF4444] rounded-xl transition">${lucideIcon('trash-2', 'w-4 h-4')}</button>
                  </div>
                </div>
              `;
            }).join('');
          }
        }

        if (vBody && vData && Array.isArray(vData.items)) {
          if (vData.items.length === 0) {
            vBody.innerHTML = '<tr><td colspan="6" class="py-8 text-center text-slate-400 font-bold">الخزنة المشفرة فارغة حالياً</td></tr>';
          } else {
            vBody.innerHTML = vData.items.map(v => `
              <tr class="hover:bg-slate-50 transition">
                <td class="py-2.5 px-3 font-mono font-bold text-slate-800">${escapeHtml(v.voucher_id)}</td>
                <td class="py-2.5 px-3 text-slate-600">${escapeHtml(v.brand_id)}</td>
                <td class="py-2.5 px-3 font-mono text-[11px] text-slate-500">${escapeHtml(v.serial_number)}</td>
                <td class="py-2.5 px-3 text-[11px] font-bold">${formatIQD(v.cost_price)} / <span class="text-[#072B4F]">${formatIQD(v.selling_price)}</span></td>
                <td class="py-2.5 px-3">${v.is_sold ? '<span class="px-2 py-0.5 rounded-full text-[10px] font-black bg-slate-100 text-slate-500">مباع</span>' : '<span class="px-2 py-0.5 rounded-full text-[10px] font-black bg-[#E8F1F8]/55 text-[#072B4F]">متاح</span>'}</td>
                <td class="py-2.5 px-3 text-[11px] text-slate-400">${formatBaghdad(v.created_at)}</td>
              </tr>
            `).join('');
          }
        }
      } catch (err) {
        grid.innerHTML = '<div class="col-span-full py-12 text-center text-rose-500 font-bold">خطأ في تحميل البطاقات</div>';
      }
    }

    function renderPriceTiers(tiers) {
      const container = document.getElementById('pricing-tiers-grid');
      if (!container) return;
      container.innerHTML = tiers.map(t => `
        <div class="p-4 bg-slate-50 rounded-2xl border border-slate-200 space-y-2">
          <div class="flex items-center justify-between">
            <h4 class="font-black text-xs text-slate-800">${escapeHtml(t.name_ar)}</h4>
            <span class="text-[10px] font-mono text-slate-400 font-bold">${escapeHtml(t.code)}</span>
          </div>
          <p class="text-[11px] text-slate-500">${escapeHtml(t.description || 'فئة تسعير معتمدة')}</p>
          <button onclick="openSetTierPriceModal(${t.id})" class="w-full py-1.5 bg-white border border-slate-200 hover:bg-brand hover:text-white text-slate-700 rounded-xl text-xs font-bold transition">تسعير بطاقة لهذه الفئة</button>
        </div>
      `).join('');
    }

    function openAddCardModal() {
      document.getElementById('card-edit-id').value = '';
      document.getElementById('card-modal-title').innerText = 'إضافة بطاقة رقمية جديدة';
      document.getElementById('card-name').value = '';
      document.getElementById('card-cost').value = '';
      document.getElementById('card-price').value = '';
      document.getElementById('card-category').value = '';
      document.getElementById('card-active').checked = true;
      openModal('modal-add-card');
    }

    function openEditCardModal(id) {
      const c = allDigitalCards.find(x => x.id === id);
      if (!c) return;
      document.getElementById('card-edit-id').value = c.id;
      document.getElementById('card-modal-title').innerText = 'تعديل البطاقة الرقمية';
      document.getElementById('card-name').value = c.title || '';
      document.getElementById('card-cost').value = Math.round(c.buy_price || 0);
      document.getElementById('card-price').value = Math.round(c.sell_price || 0);
      document.getElementById('card-category').value = c.category || '';
      document.getElementById('card-active').checked = c.active !== false;
      openModal('modal-add-card');
    }

    async function handleSaveDigitalCard(e) {
      e.preventDefault();
      const editId = document.getElementById('card-edit-id').value;
      const payload = {
        title: document.getElementById('card-name').value.trim(),
        buy_price: Number(document.getElementById('card-cost').value) || 0,
        sell_price: Number(document.getElementById('card-price').value) || 0,
        category: document.getElementById('card-category').value.trim(),
        active: document.getElementById('card-active').checked
      };
      try {
        const url = editId ? ('/api/admin/cards/' + editId) : '/api/admin/cards';
        const method = editId ? 'PUT' : 'POST';
        const res = await apiFetch(url, { method, body: JSON.stringify(payload) });
        const data = await res.json();
        if (!res.ok) throw new Error(data.error || 'فشل حفظ البطاقة');
        closeModal('modal-add-card');
        showToast(editId ? 'تم تحديث البطاقة بنجاح' : 'تمت إضافة البطاقة بنجاح');
        loadDigitalCards();
      } catch (err) {
        showToast(err.message, 'error');
      }
    }

    async function deleteDigitalCard(id, title) {
      if (!confirm('هل أنت متأكد من حذف البطاقة (' + title + ')؟')) return;
      try {
        const res = await apiFetch('/api/admin/cards/' + id, { method: 'DELETE' });
        if (!res.ok) throw new Error('فشل حذف البطاقة');
        showToast('تم حذف البطاقة بنجاح');
        loadDigitalCards();
      } catch (err) {
        showToast(err.message, 'error');
      }
    }

    function openUploadVouchersModal() {
      const sel = document.getElementById('upload-vouchers-card-select');
      if (sel) {
        sel.innerHTML = '<option value="">-- إدخال يدوي --</option>' + allDigitalCards.map(c => `
          <option value="${c.id}">${escapeHtml(c.title)} (${escapeHtml(c.category)})</option>
        `).join('');
      }
      document.getElementById('upload-vouchers-pins').value = '';
      openModal('modal-upload-vouchers');
    }

    function openUploadForCard(cardId) {
      openUploadVouchersModal();
      const sel = document.getElementById('upload-vouchers-card-select');
      if (sel) sel.value = String(cardId);
      onSelectUploadCard(cardId);
    }

    function onSelectUploadCard(cardId) {
      const c = allDigitalCards.find(x => String(x.id) === String(cardId));
      if (!c) return;
      document.getElementById('upload-vouchers-brand').value = (c.category || 'general').toLowerCase();
      document.getElementById('upload-vouchers-id').value = ((c.category || 'card').toLowerCase() + '_' + Math.round(c.sell_price || 0)).replace(/\s+/g, '_');
      document.getElementById('upload-vouchers-cost').value = Math.round(c.buy_price || 0);
      document.getElementById('upload-vouchers-price').value = Math.round(c.sell_price || 0);
    }

    async function handleUploadVouchers(e) {
      e.preventDefault();
      const rawText = document.getElementById('upload-vouchers-pins').value.trim();
      const rawPins = rawText.split(/\r?\n/).map(line => line.trim()).filter(Boolean).map(line => {
        const parts = line.split(',');
        return { pin: parts[0].trim(), serial: parts[1] ? parts[1].trim() : '' };
      });
      if (!rawPins.length) {
        showToast('أدخل كود واحد على الأقل', 'error');
        return;
      }
      const btn = document.getElementById('btn-upload-vouchers');
      if (btn) btn.disabled = true;
      try {
        const res = await apiFetch('/api/admin/vouchers/upload', {
          method: 'POST',
          body: JSON.stringify({
            brand_id: document.getElementById('upload-vouchers-brand').value.trim(),
            voucher_id: document.getElementById('upload-vouchers-id').value.trim(),
            cost_price: parseInt(document.getElementById('upload-vouchers-cost').value, 10) || 0,
            selling_price: parseInt(document.getElementById('upload-vouchers-price').value, 10) || 0,
            raw_pins: rawPins
          })
        });
        const data = await res.json();
        if (!res.ok) throw new Error(data.error || 'فشل رفع الأكواد');
        closeModal('modal-upload-vouchers');
        showToast('تم تشفير ورفع ' + (data.succeeded || 0) + ' كود (مكرر: ' + (data.duplicates || 0) + ')');
        loadDigitalCards();
      } catch (err) {
        showToast(err.message, 'error');
      } finally {
        if (btn) btn.disabled = false;
      }
    }

    function openSetTierPriceModal(tierId) {
      const sel = document.getElementById('tier-price-tier-select');
      if (sel && allPriceTiers.length) {
        sel.innerHTML = allPriceTiers.map(t => `<option value="${t.id}" ${t.id === tierId ? 'selected' : ''}>${escapeHtml(t.name_ar)} (${escapeHtml(t.code)})</option>`).join('');
      }
      openModal('modal-set-tier-price');
    }

    async function handleSaveTierPrice(e) {
      e.preventDefault();
      const tierId = document.getElementById('tier-price-tier-select').value;
      const productId = document.getElementById('tier-price-product-id').value.trim();
      const price = parseInt(document.getElementById('tier-price-amount').value, 10);
      try {
        const res = await apiFetch('/api/admin/pricing/tiers/' + tierId + '/prices', {
          method: 'POST',
          body: JSON.stringify({ product_id: productId, price: price, custom_price: price })
        });
        const data = await res.json();
        if (!res.ok) throw new Error(data.error || 'فشل حفظ السعر');
        closeModal('modal-set-tier-price');
        showToast('تم اعتماد تسعير الفئة بنجاح');
      } catch (err) {
        showToast(err.message, 'error');
      }
    }
