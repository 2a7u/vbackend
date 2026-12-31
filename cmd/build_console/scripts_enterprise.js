    // =========================================================================
    // TAB 2 SUB-MODALS: SUBSCRIBER 360°, BULK ACTIONS, DEVICE CONTROLS & EXPORT
    // =========================================================================
    async function openSubscriber360(userId) {
      openModal('modal-subscriber-360');
      document.getElementById('sub360-name').innerText = 'جاري التحميل...';
      document.getElementById('sub360-ledger-table').innerHTML = '<tr><td colspan="6" class="py-4 text-center text-slate-400">جاري قراءة السجل...</td></tr>';

      try {
        const res = await apiFetch('/api/admin/subscribers/' + userId + '/360');
        const data = await res.json();
        if (!res.ok) throw new Error(data.error || 'فشل جلب ملف المشترك 360°');

        const u = data.user || {};
        const sub = data.subscription_status || {};
        const inv = data.inventory_summary || {};
        const debts = data.debts_summary || {};
        const prof = data.profits_summary || {};
        const entries = data.recent_ledger_entries || [];

        document.getElementById('sub360-name').innerText = u.store_name || u.full_name || u.email;
        document.getElementById('sub360-email-phone').innerText = u.email + (u.phone ? ' | ' + u.phone : '');
        document.getElementById('sub360-role-badge').innerText = u.role || 'مشترك';
        document.getElementById('sub360-wallet').innerText = formatIQD(u.wallet_balance || 0);
        document.getElementById('sub360-credit-limit').innerText = formatIQD(u.credit_limit || 0);
        document.getElementById('sub360-plan').innerText = sub.plan_name || 'بدون باقة نشطة';
        document.getElementById('sub360-days-left').innerText = (sub.days_left || 0) + ' يوم';

        document.getElementById('sub360-vouchers').innerText = (inv.active_sims || 0) + ' شريحة (' + formatIQD(inv.total_cost_iqd || 0) + ')';
        document.getElementById('sub360-debts').innerText = formatIQD(debts.remaining_debt_iqd || 0);
        document.getElementById('sub360-profits').innerText = formatIQD(prof.total_profit_iqd || 0);

        document.getElementById('sub360-device-id').innerText = u.device_id || 'غير مربوط';
        document.getElementById('sub360-device-model').innerText = u.device_model || 'غير متوفر';
        document.getElementById('sub360-app-version').innerText = u.app_version || 'v1.0.0';

        const lockBadge = document.getElementById('sub360-device-lock-badge');
        lockBadge.innerHTML = u.is_device_locked
          ? '<span class="inline-flex items-center gap-1 px-2 py-0.5 rounded-full text-[10px] font-black bg-rose-50 text-[#EF4444] border border-rose-200">' + lucideIcon('lock', 'w-3 h-3') + 'مقفل على هذا الجهاز</span>'
          : '<span class="px-2 py-0.5 rounded-full text-[10px] font-black bg-slate-100 text-slate-600">غير مقيد</span>';

        const tbody = document.getElementById('sub360-ledger-table');
        tbody.innerHTML = entries.length === 0
          ? '<tr><td colspan="6" class="py-4 text-center text-slate-400">لا توجد حركات سابقة</td></tr>'
          : entries.map(e => `
              <tr class="hover:bg-slate-50">
                <td class="py-2 px-3 font-mono text-[10px]">#${e.id}</td>
                <td class="py-2 px-3">${escapeHtml(e.ref_type)}</td>
                <td class="py-2 px-3 font-black text-rose-600">${e.debit > 0 ? formatIQD(e.debit) : '—'}</td>
                <td class="py-2 px-3 font-black text-[#1FA396]">${e.credit > 0 ? formatIQD(e.credit) : '—'}</td>
                <td class="py-2 px-3 font-black">${formatIQD(e.balance_after)}</td>
                <td class="py-2 px-3 text-slate-400">${formatBaghdad(e.created_at)}</td>
              </tr>
            `).join('');

        document.getElementById('sub360-btn-impersonate').onclick = () => startImpersonation(u.id, u.full_name || u.email);
        document.getElementById('sub360-btn-lock').onclick = () => openDeviceControls(u.id, u.email, u.is_device_locked, u.device_id);
        document.getElementById('sub360-btn-kick').onclick = async () => {
          if (!confirm('هل تريد طرد جميع الجلسات النشطة لهذا المشترك؟')) return;
          try {
            await apiFetch('/api/admin/users/' + u.id + '/kick-sessions', { method: 'POST' });
            showToast('تم طرد كافة جلسات المشترك بنجاح');
          } catch (err) {
            showToast(err.message, 'error');
          }
        };
      } catch (err) {
        showToast(err.message, 'error');
        closeModal('modal-subscriber-360');
      }
    }

    async function startImpersonation(userId, name) {
      if (!confirm('توليد توكن معاينة للقراءة فقط للمشترك (' + name + ')؟')) return;
      try {
        const res = await apiFetch('/api/admin/users/' + userId + '/impersonate', { method: 'POST' });
        const data = await res.json();
        if (!res.ok) throw new Error(data.error || 'فشل توليد التوكن');
        alert('رمز المعاينة للقراءة فقط (ساعة واحدة):\n\n' + data.token);
      } catch (err) {
        showToast(err.message, 'error');
      }
    }

    function openDeviceControls(userId, email, isLocked, deviceId) {
      document.getElementById('devctrl-user-id').value = userId;
      document.getElementById('devctrl-device-id').innerText = deviceId || 'لا يوجد جهاز مقترن';
      document.getElementById('devctrl-lock-status').innerText = 'الحالة: ' + (isLocked ? 'مقفل على الجهاز' : 'غير مقفل');
      document.getElementById('devctrl-toggle-text').innerText = isLocked ? 'إلغاء قفل الجهاز (فك التقييد)' : 'قفل الحساب على هذا الجهاز حصراً';
      document.getElementById('devctrl-btn-toggle-lock').setAttribute('data-locked', isLocked ? 'true' : 'false');
      openModal('modal-device-controls');
    }

    async function submitToggleDeviceLock() {
      const userId = document.getElementById('devctrl-user-id').value;
      const currentlyLocked = document.getElementById('devctrl-btn-toggle-lock').getAttribute('data-locked') === 'true';
      try {
        const res = await apiFetch('/api/admin/users/' + userId + '/lock-device', {
          method: 'POST',
          body: JSON.stringify({ is_locked: !currentlyLocked })
        });
        const data = await res.json();
        if (!res.ok) throw new Error(data.error || 'فشل تحديث حالة القفل');
        closeModal('modal-device-controls');
        showToast('تم تحديث قيد الجهاز بنجاح');
        loadUsers();
      } catch (err) {
        showToast(err.message, 'error');
      }
    }

    async function submitResetDevice() {
      const userId = document.getElementById('devctrl-user-id').value;
      if (!confirm('تصفير بصمة الجهاز الحالي؟ سيتمكن المشترك من الدخول من جهاز جديد.')) return;
      try {
        const res = await apiFetch('/api/admin/users/' + userId + '/reset-device', { method: 'POST' });
        const data = await res.json();
        if (!res.ok) throw new Error(data.error || 'فشل تصفير البصمة');
        closeModal('modal-device-controls');
        showToast('تم تصفير بصمة الجهاز بنجاح');
        loadUsers();
      } catch (err) {
        showToast(err.message, 'error');
      }
    }

    async function submitKickSessions() {
      const userId = document.getElementById('devctrl-user-id').value;
      if (!confirm('طرد جميع الجلسات النشطة للمشترك فوراً؟')) return;
      try {
        const res = await apiFetch('/api/admin/users/' + userId + '/kick-sessions', { method: 'POST' });
        const data = await res.json();
        if (!res.ok) throw new Error(data.error || 'فشل طرد الجلسات');
        closeModal('modal-device-controls');
        showToast('تم طرد جميع الجلسات بنجاح');
      } catch (err) {
        showToast(err.message, 'error');
      }
    }

    function openBulkActionModal() {
      document.getElementById('bulk-preview-box').classList.add('hidden');
      toggleBulkActionFields();
      openModal('modal-bulk-action');
    }

    function toggleBulkActionFields() {
      const act = document.getElementById('bulk-action-type').value;
      document.getElementById('bulk-days-wrap').classList.toggle('hidden', act !== 'add_gift_days');
      document.getElementById('bulk-credit-wrap').classList.toggle('hidden', act !== 'credit_wallet');
    }

    function buildBulkPayload(dryRun) {
      return {
        action_type: document.getElementById('bulk-action-type').value,
        gift_days: parseInt(document.getElementById('bulk-gift-days').value, 10) || 0,
        amount_iqd: parseInt(document.getElementById('bulk-credit-amount').value, 10) || 0,
        message: document.getElementById('bulk-param-msg').value.trim(),
        dry_run: dryRun,
        filter: {
          plan_name: document.getElementById('bulk-filter-plan').value,
          status: document.getElementById('bulk-filter-status').value
        }
      };
    }

    async function runBulkPreview() {
      try {
        const res = await apiFetch('/api/admin/subscribers/bulk/preview', {
          method: 'POST',
          body: JSON.stringify(buildBulkPayload(true))
        });
        const data = await res.json();
        if (!res.ok) throw new Error(data.error || 'فشل المعاينة');
        document.getElementById('bulk-preview-text').innerText = data.summary || ('المستهدفون: ' + (data.subscribers_count || 0) + ' مشترك');
        document.getElementById('bulk-preview-box').classList.remove('hidden');
      } catch (err) {
        showToast(err.message, 'error');
      }
    }

    async function runBulkExecute() {
      if (!confirm('هل أنت متأكد من تنفيذ هذا الإجراء الجماعي على كافة الحسابات المطابقة؟')) return;
      try {
        const res = await apiFetch('/api/admin/subscribers/bulk/execute', {
          method: 'POST',
          body: JSON.stringify(buildBulkPayload(false))
        });
        const data = await res.json();
        if (!res.ok) throw new Error(data.error || 'فشل التنفيذ');
        closeModal('modal-bulk-action');
        showToast(data.summary || 'تم تنفيذ الإجراء الجماعي بنجاح');
        loadUsers();
      } catch (err) {
        showToast(err.message, 'error');
      }
    }

    function exportSubscribersCSV() {
      window.open('/api/admin/export/subscribers?token=' + encodeURIComponent(authToken), '_blank');
    }

    // =========================================================================
    // TAB 6: SUPPORT TICKETS & IN-APP ANNOUNCEMENTS
    // =========================================================================
    async function loadSupportData() {
      const tBody = document.getElementById('tickets-table-body');
      const aBody = document.getElementById('announcements-table-body');

      try {
        const res = await apiFetch('/api/admin/tickets');
        const tickets = await res.json();
        if (res.ok && Array.isArray(tickets)) {
          const openCount = tickets.filter(t => t.status === 'open').length;
          const badge = document.getElementById('badge-open-tickets');
          if (badge) {
            if (openCount > 0) { badge.innerText = openCount; badge.classList.remove('hidden'); }
            else { badge.classList.add('hidden'); }
          }
          tBody.innerHTML = tickets.length === 0
            ? '<tr><td colspan="7" class="py-8 text-center text-slate-400 font-bold">لا توجد تذاكر دعم فني حالياً</td></tr>'
            : tickets.map(t => {
                const stBadge = t.status === 'closed'
                  ? '<span class="px-2 py-0.5 rounded-full text-[10px] font-black bg-slate-100 text-slate-500">مغلقة</span>'
                  : (t.status === 'replied'
                      ? '<span class="px-2 py-0.5 rounded-full text-[10px] font-black bg-[#CBF3F0]/55 text-[#1FA396]">تم الرد</span>'
                      : '<span class="px-2 py-0.5 rounded-full text-[10px] font-black bg-[#FFBF69]/20 text-slate-700">مفتوحة</span>');
                return `
                  <tr class="hover:bg-slate-50 transition">
                    <td class="py-3 px-3 font-mono font-bold text-slate-500">#${t.id}</td>
                    <td class="py-3 px-3">
                      <div class="font-bold text-slate-800">${escapeHtml(t.owner_store_name || t.store_name || t.user_email)}</div>
                      <div class="text-[10px] text-slate-400 font-mono">${escapeHtml(t.contact_phone || t.user_email)}</div>
                    </td>
                    <td class="py-3 px-3 max-w-xs">
                      <div class="font-bold text-slate-800">${escapeHtml(t.subject)}</div>
                      <div class="text-[11px] text-slate-500">${escapeHtml(t.message)}</div>
                    </td>
                    <td class="py-3 px-3">${stBadge}</td>
                    <td class="py-3 px-3 text-[11px] text-[#0F766E] font-bold max-w-xs">${escapeHtml(t.reply || '—')}</td>
                    <td class="py-3 px-3 text-[11px] text-slate-400">${formatBaghdad(t.created_at)}</td>
                    <td class="py-3 px-3 text-center">
                      <button onclick="openReplyTicketModal(${t.id}, '${escapeHtml(t.subject)}', '${escapeHtml(t.owner_store_name || t.store_name || t.user_email)}', '${escapeHtml(t.reply || '')}')" class="px-3 py-1.5 bg-brand/10 hover:bg-brand text-brand hover:text-white rounded-xl text-xs font-bold transition">رد</button>
                    </td>
                  </tr>
                `;
              }).join('');
        }
      } catch (err) {
        if (tBody) tBody.innerHTML = '<tr><td colspan="7" class="py-8 text-center text-rose-500 font-bold">خطأ في تحميل التذاكر</td></tr>';
      }

      try {
        const res = await apiFetch('/api/announcements');
        const list = await res.json();
        if (res.ok && Array.isArray(list)) {
          aBody.innerHTML = list.length === 0
            ? '<tr><td colspan="6" class="py-8 text-center text-slate-400 font-bold">لا توجد إعلانات منشورة</td></tr>'
            : list.map(a => `
                <tr class="hover:bg-slate-50 transition">
                  <td class="py-3 px-3 font-bold text-slate-800">${escapeHtml(a.title)}</td>
                  <td class="py-3 px-3 text-slate-600 max-w-md">${escapeHtml(a.body)}</td>
                  <td class="py-3 px-3 text-[11px] font-bold text-brand">${escapeHtml(a.target_audience || 'all')}</td>
                  <td class="py-3 px-3">${a.is_active ? '<span class="px-2 py-0.5 rounded-full text-[10px] font-black bg-[#CBF3F0]/55 text-[#1FA396]">نشط</span>' : '<span class="px-2 py-0.5 rounded-full text-[10px] font-black bg-slate-100 text-slate-500">معطل</span>'}</td>
                  <td class="py-3 px-3 text-[11px] text-slate-400">${formatBaghdad(a.created_at)}</td>
                  <td class="py-3 px-3 text-center">
                    <button onclick="deleteAnnouncement(${a.id})" title="حذف" class="p-1.5 bg-rose-50 hover:bg-rose-100 text-[#EF4444] rounded-lg transition">${lucideIcon('trash-2', 'w-4 h-4')}</button>
                  </td>
                </tr>
              `).join('');
        }
      } catch (err) {
        if (aBody) aBody.innerHTML = '<tr><td colspan="6" class="py-8 text-center text-rose-500 font-bold">خطأ في تحميل الإعلانات</td></tr>';
      }
    }

    function openReplyTicketModal(id, subject, store, existingReply) {
      document.getElementById('reply-ticket-id').value = id;
      document.getElementById('reply-ticket-meta').innerText = store + ' — ' + subject;
      document.getElementById('reply-ticket-text').value = existingReply || '';
      document.getElementById('reply-ticket-status').value = 'replied';
      openModal('modal-reply-ticket');
    }

    async function handleReplyTicket(e) {
      e.preventDefault();
      const id = document.getElementById('reply-ticket-id').value;
      const reply = document.getElementById('reply-ticket-text').value.trim();
      const status = document.getElementById('reply-ticket-status').value;
      try {
        const res = await apiFetch('/api/admin/tickets/' + id + '/reply', {
          method: 'PUT',
          body: JSON.stringify({ reply, status })
        });
        const data = await res.json();
        if (!res.ok) throw new Error(data.error || 'فشل إرسال الرد');
        closeModal('modal-reply-ticket');
        showToast('تم إرسال الرد وحفظ التذكرة');
        loadSupportData();
      } catch (err) {
        showToast(err.message, 'error');
      }
    }

    function openAddAnnouncementModal() {
      document.getElementById('ann-title').value = '';
      document.getElementById('ann-body').value = '';
      document.getElementById('ann-audience').value = 'all';
      openModal('modal-add-announcement');
    }

    async function handleSaveAnnouncement(e) {
      e.preventDefault();
      try {
        const res = await apiFetch('/api/admin/announcements', {
          method: 'POST',
          body: JSON.stringify({
            title: document.getElementById('ann-title').value.trim(),
            body: document.getElementById('ann-body').value.trim(),
            target_audience: document.getElementById('ann-audience').value,
            is_active: true
          })
        });
        const data = await res.json();
        if (!res.ok) throw new Error(data.error || 'فشل نشر الإعلان');
        closeModal('modal-add-announcement');
        showToast('تم نشر التنبيه لجميع المستخدمين المستهدفين');
        loadSupportData();
      } catch (err) {
        showToast(err.message, 'error');
      }
    }

    async function deleteAnnouncement(id) {
      if (!confirm('حذف هذا الإعلان؟')) return;
      try {
        const res = await apiFetch('/api/admin/announcements/' + id, { method: 'DELETE' });
        if (!res.ok) throw new Error('فشل حذف الإعلان');
        showToast('تم حذف الإعلان');
        loadSupportData();
      } catch (err) {
        showToast(err.message, 'error');
      }
    }

    // =========================================================================
    // TAB 7: PLATFORM SETTINGS, AUDIT TRAIL, LOGIN HISTORY, BACKUP & RESET
    // =========================================================================
    async function loadSettingsTab() {
      await Promise.all([
        loadAppConfigData(),
        loadAuditLogs(),
        loadLoginHistory()
      ]);
    }

    function unwrapConfigObj(v) {
      let cur = v;
      for (let i = 0; i < 3; i++) {
        if (cur && typeof cur === 'object' && !Array.isArray(cur) && cur.value && typeof cur.value === 'object' && Object.keys(cur).length === 1) {
          cur = cur.value;
        } else {
          break;
        }
      }
      return (cur && typeof cur === 'object') ? cur : {};
    }

    function extractConfigText(val) {
      if (val === undefined || val === null) return '';
      if (typeof val === 'string') return val;
      if (typeof val === 'object') {
        return String(val.ar || val.message || val.text || val.value || '');
      }
      return String(val);
    }

    async function loadAppConfigData() {
      try {
        const res = await apiFetch('/api/admin/app-config');
        const data = await res.json();
        if (res.ok && data) {
          if (data.maintenance_mode) {
            const mm = unwrapConfigObj(data.maintenance_mode);
            document.getElementById('cfg-maintenance-toggle').checked = !!mm.enabled;
            document.getElementById('cfg-maintenance-msg').value = extractConfigText(mm.message);
          }
          if (data.force_update) {
            const fu = unwrapConfigObj(data.force_update);
            document.getElementById('cfg-force-update-toggle').checked = !!fu.is_forced;
            document.getElementById('cfg-min-version').value = extractConfigText(fu.min_version) || '1.1.0';
            document.getElementById('cfg-update-url').value = extractConfigText(fu.update_url) || '';
          }
          if (data.feature_flags) {
            const ff = unwrapConfigObj(data.feature_flags);
            document.getElementById('ff-zaincash').checked = !!ff.zaincash_gateway;
            document.getElementById('ff-vouchers').checked = !!ff.voucher_vault;
            document.getElementById('ff-trial').checked = !!ff.free_trial;
            document.getElementById('ff-debts').checked = !!ff.debt_management;
          }
        }
      } catch (e) {
        console.error('App config error:', e);
      }
    }

    async function saveMaintenanceConfig() {
      try {
        const res = await apiFetch('/api/admin/app-config/maintenance_mode', {
          method: 'PUT',
          body: JSON.stringify({
            value: {
              enabled: document.getElementById('cfg-maintenance-toggle').checked,
              message: document.getElementById('cfg-maintenance-msg').value.trim()
            }
          })
        });
        if (!res.ok) throw new Error('فشل الحفظ');
        showToast('تم تحديث وضع الصيانة');
      } catch (err) {
        showToast(err.message, 'error');
      }
    }

    async function saveForceUpdateConfig() {
      try {
        const res = await apiFetch('/api/admin/app-config/force_update', {
          method: 'PUT',
          body: JSON.stringify({
            value: {
              is_forced: document.getElementById('cfg-force-update-toggle').checked,
              min_version: document.getElementById('cfg-min-version').value.trim(),
              update_url: document.getElementById('cfg-update-url').value.trim()
            }
          })
        });
        if (!res.ok) throw new Error('فشل الحفظ');
        showToast('تم حفظ إعدادات التحديث الإجباري');
      } catch (err) {
        showToast(err.message, 'error');
      }
    }

    async function saveFeatureFlagsConfig() {
      try {
        const res = await apiFetch('/api/admin/app-config/feature_flags', {
          method: 'PUT',
          body: JSON.stringify({
            value: {
              zaincash_gateway: document.getElementById('ff-zaincash').checked,
              voucher_vault: document.getElementById('ff-vouchers').checked,
              free_trial: document.getElementById('ff-trial').checked,
              debt_management: document.getElementById('ff-debts').checked
            }
          })
        });
        if (!res.ok) throw new Error('فشل الحفظ');
        showToast('تم تحديث إعدادات الخدمات');
      } catch (err) {
        showToast(err.message, 'error');
      }
    }

    async function loadAuditLogs() {
      const tbody = document.getElementById('audit-table-body');
      if (!tbody) return;
      try {
        const res = await apiFetch('/api/admin/audit-logs');
        const data = await res.json();
        if (res.ok && Array.isArray(data)) {
          if (data.length === 0) {
            tbody.innerHTML = '<tr><td colspan="7" class="py-6 text-center text-slate-400 font-bold">سجل العمليات فارغ حالياً</td></tr>';
            return;
          }
          tbody.innerHTML = data.map(log => `
            <tr class="hover:bg-slate-50 transition">
              <td class="py-2.5 px-3 font-mono font-bold text-slate-500">#${log.id}</td>
              <td class="py-2.5 px-3 font-bold text-slate-800">${escapeHtml(log.user_email || log.user_name || 'النظام')}</td>
              <td class="py-2.5 px-3 font-mono font-black text-brand">${escapeHtml(log.action)}</td>
              <td class="py-2.5 px-3 text-slate-600">${escapeHtml(log.entity)}:${escapeHtml(log.entity_id)}</td>
              <td class="py-2.5 px-3 text-slate-500 text-[11px] max-w-xs truncate">${escapeHtml(log.details || '')}</td>
              <td class="py-2.5 px-3 text-slate-400 text-[11px]">${formatBaghdad(log.created_at)}</td>
              <td class="py-2.5 px-3 text-center">
                <button onclick="rollbackAudit(${log.id})" class="px-2 py-1 bg-rose-50 hover:bg-rose-100 text-rose-600 rounded-lg text-xs font-bold transition">عكس</button>
              </td>
            </tr>
          `).join('');
        }
      } catch (err) {
        tbody.innerHTML = '<tr><td colspan="7" class="py-6 text-center text-rose-500 font-bold">خطأ في تحميل سجل التدقيق</td></tr>';
      }
    }

    async function loadLoginHistory() {
      const tbody = document.getElementById('login-history-table-body');
      if (!tbody) return;
      try {
        const res = await apiFetch('/api/admin/login-history');
        const data = await res.json();
        if (res.ok && Array.isArray(data)) {
          if (data.length === 0) {
            tbody.innerHTML = '<tr><td colspan="5" class="py-6 text-center text-slate-400 font-bold">لا توجد سجلات دخول مسجلة</td></tr>';
            return;
          }
          tbody.innerHTML = data.map(row => `
            <tr class="hover:bg-slate-50 transition">
              <td class="py-2.5 px-3 font-mono text-slate-500">#${row.id}</td>
              <td class="py-2.5 px-3 font-mono font-bold text-slate-800">${escapeHtml(row.email)}</td>
              <td class="py-2.5 px-3">${row.success ? '<span class="px-2 py-0.5 rounded-full text-[10px] font-black bg-[#CBF3F0]/55 text-[#1FA396]">ناجح</span>' : '<span class="px-2 py-0.5 rounded-full text-[10px] font-black bg-rose-50 text-rose-600">فاشل</span>'}</td>
              <td class="py-2.5 px-3 font-mono text-[11px] text-slate-500">${escapeHtml(row.ip_address || '—')}</td>
              <td class="py-2.5 px-3 text-[11px] text-slate-400">${formatBaghdad(row.created_at)}</td>
            </tr>
          `).join('');
        }
      } catch (err) {
        tbody.innerHTML = '<tr><td colspan="5" class="py-6 text-center text-rose-500 font-bold">خطأ في تحميل سجل الدخول</td></tr>';
      }
    }

    async function rollbackAudit(auditId) {
      if (!confirm('تحذير: هل أنت متأكد من إجراء عكس لهذه العملية المالية في دفتر الأستاذ؟')) return;
      try {
        const res = await apiFetch('/api/admin/security/rollback', {
          method: 'POST',
          body: JSON.stringify({ audit_id: auditId })
        });
        const data = await res.json();
        if (!res.ok) throw new Error(data.error || 'فشل التراجع المالي');
        showToast('تم تنفيذ عكس العملية بنجاح');
        loadAuditLogs();
      } catch (err) {
        showToast(err.message, 'error');
      }
    }

    function downloadSecureBackup() {
      window.open('/api/admin/bi/backup?token=' + encodeURIComponent(authToken), '_blank');
    }

    async function triggerFactoryReset() {
      const ok = confirm('تحذير هام: هل أنت متأكد من تصفير جميع بيانات المشتركين والسجلات المالية والبطاقات والعودة إلى الصفر؟ (سيتم الاحتفاظ بحساب المدير العام والباقات الافتراضية فقط)');
      if (!ok) return;
      try {
        const res = await apiFetch('/api/admin/system/factory-reset', { method: 'POST', body: '{}' });
        const data = await res.json();
        if (!res.ok) throw new Error(data.error || 'فشل إعادة ضبط المصنع');
        showToast(data.message || 'تمت إعادة ضبط المصنع وتصفير البيانات بنجاح');
        loadStats();
        loadUsers();
      } catch (err) {
        showToast(err.message, 'error');
      }
    }

    // =========================================================================
    // BADGES & REAL-TIME WEBSOCKET
    // =========================================================================
    async function refreshGlobalBadges() {
      try {
        const [vRes, tRes] = await Promise.all([
          apiFetch('/api/admin/vouchers'),
          apiFetch('/api/admin/tickets')
        ]);
        if (vRes.ok) {
          const vData = await vRes.json();
          const low = vData && vData.stock ? Object.values(vData.stock).filter(c => c < 5).length : 0;
          const badge = document.getElementById('badge-radar-low');
          if (badge) {
            if (low > 0) { badge.innerText = low; badge.classList.remove('hidden'); }
            else badge.classList.add('hidden');
          }
        }
        if (tRes.ok) {
          const tickets = await tRes.json();
          const openCount = Array.isArray(tickets) ? tickets.filter(t => t.status === 'open').length : 0;
          const tBadge = document.getElementById('badge-open-tickets');
          if (tBadge) {
            if (openCount > 0) { tBadge.innerText = openCount; tBadge.classList.remove('hidden'); }
            else tBadge.classList.add('hidden');
          }
        }
      } catch (e) {
        console.warn('Global badges warning:', e);
      }
    }

    function initConsoleWebSocket() {
      if (!authToken) return;
      const protocol = window.location.protocol === 'https:' ? 'wss:' : 'ws:';
      const wsUrl = protocol + '//' + window.location.host + '/ws?token=' + encodeURIComponent(authToken);
      try {
        const socket = new WebSocket(wsUrl);
        socket.onmessage = (event) => {
          try {
            const data = JSON.parse(event.data);
            if (data.event === 'fraud_alert') {
              showToast('تنبيه أمني: ' + (data.payload?.reason || 'نشاط مريب'), 'error');
            }
            if (data.event === 'integrity_alert') {
              showToast('تحذير: عدم تطابق في سلاسل السجل المالي!', 'error');
              if (currentTab === 'wallet') loadIntegritySummary();
            }
            if (data.event === 'inventory_low') {
              refreshGlobalBadges();
              if (currentTab === 'stats') loadStats();
              if (currentTab === 'cards') loadDigitalCards();
            }
            if (data.event === 'wallet_updated' || data.event === 'payment_success') {
              if (currentTab === 'wallet') loadWalletTab();
              if (currentTab === 'stats') loadStats();
            }
          } catch (e) {}
        };
        socket.onclose = () => setTimeout(initConsoleWebSocket, 5000);
      } catch (err) {}
    }
