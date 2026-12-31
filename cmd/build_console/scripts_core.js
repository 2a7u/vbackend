    // =========================================================================
    // GLOBAL STATE & UTILITIES
    // =========================================================================
    let authToken = localStorage.getItem('venus_admin_token') || '';
    let currentUser = JSON.parse(localStorage.getItem('venus_admin_user') || 'null');
    let allUsers = [];
    let allPlans = [];
    let allCodes = [];
    let lastGeneratedCodes = [];
    let currentFilter = 'all';
    let currentTab = 'stats';

    function formatIQD(amount) {
      if (amount === undefined || amount === null || isNaN(amount)) return '0 د.ع';
      return Math.round(Number(amount)).toLocaleString('en-US') + ' د.ع';
    }

    function formatBaghdad(dateStr) {
      if (!dateStr) return '—';
      try {
        const d = new Date(dateStr);
        if (isNaN(d.getTime())) return String(dateStr);
        const datePart = d.toLocaleDateString('en-CA', { timeZone: 'Asia/Baghdad' }).replace(/-/g, '/');
        const timePart = d.toLocaleTimeString('en-US', { timeZone: 'Asia/Baghdad', hour: '2-digit', minute: '2-digit', hour12: true });
        return datePart + ' ' + timePart;
      } catch (e) {
        return dateStr;
      }
    }

    function formatDate(dateStr) {
      if (!dateStr) return '—';
      try {
        const d = new Date(dateStr);
        if (isNaN(d.getTime())) return String(dateStr);
        return d.toLocaleDateString('en-CA', { timeZone: 'Asia/Baghdad' }).replace(/-/g, '/');
      } catch (e) {
        return dateStr;
      }
    }

    function escapeHtml(str) {
      if (!str && str !== 0) return '';
      return String(str)
        .replace(/&/g, '&amp;')
        .replace(/</g, '&lt;')
        .replace(/>/g, '&gt;')
        .replace(/"/g, '&quot;')
        .replace(/'/g, '&#39;');
    }

    function showToast(message, type = 'success') {
      const toast = document.getElementById('toast');
      const text = document.getElementById('toast-text');
      const icon = document.getElementById('toast-icon');
      if (!toast) return;

      text.innerText = message;
      icon.className = type === 'error' ? 'text-rose-400' : 'text-[#2EC4B6]';
      icon.innerHTML = type === 'error'
        ? lucideIcon('x-circle', 'w-[18px] h-[18px]')
        : lucideIcon('check-circle', 'w-[18px] h-[18px]');

      toast.classList.remove('opacity-0', 'translate-y-20', 'pointer-events-none');
      setTimeout(() => {
        toast.classList.add('opacity-0', 'translate-y-20', 'pointer-events-none');
      }, 3500);
    }

    async function apiFetch(url, options = {}) {
      options.headers = options.headers || {};
      if (authToken) {
        options.headers['Authorization'] = 'Bearer ' + authToken;
      }
      if (options.body && typeof options.body === 'string' && !options.headers['Content-Type']) {
        options.headers['Content-Type'] = 'application/json';
      }
      if (!options.headers['Idempotency-Key'] && (options.method === 'POST' || options.method === 'PUT')) {
        options.headers['Idempotency-Key'] = 'key_' + Date.now() + '_' + Math.random().toString(36).substring(2, 9);
      }

      const res = await fetch(url, options);
      if (res.status === 401) {
        handleLogout();
        throw new Error('انتهت الجلسة، يرجى إعادة تسجيل الدخول');
      }
      return res;
    }

    function openModal(id) {
      const el = document.getElementById(id);
      if (el) el.classList.remove('hidden');
    }

    function closeModal(id) {
      const el = document.getElementById(id);
      if (el) el.classList.add('hidden');
    }

    function toggleMobileSidebar() {
      const sidebar = document.getElementById('mobile-sidebar');
      const backdrop = document.getElementById('mobile-sidebar-backdrop');
      if (!sidebar) return;
      if (sidebar.classList.contains('translate-x-full')) {
        sidebar.classList.remove('translate-x-full');
        backdrop.classList.remove('hidden');
      } else {
        sidebar.classList.add('translate-x-full');
        backdrop.classList.add('hidden');
      }
    }

    function updateClock() {
      const clockEl = document.getElementById('baghdad-clock');
      if (!clockEl) return;
      clockEl.innerText = new Date().toLocaleTimeString('en-US', { timeZone: 'Asia/Baghdad', hour: '2-digit', minute: '2-digit', second: '2-digit', hour12: true });
    }
    setInterval(updateClock, 1000);
    updateClock();

    // =========================================================================
    // AUTHENTICATION & LIFECYCLE
    // =========================================================================
    function showLogin() {
      document.getElementById('view-login').classList.remove('hidden');
      document.getElementById('view-app').classList.add('hidden');
    }

    function showApp() {
      document.getElementById('view-login').classList.add('hidden');
      document.getElementById('view-app').classList.remove('hidden');
      if (currentUser && document.getElementById('admin-name')) {
        document.getElementById('admin-name').innerText = currentUser.full_name || currentUser.email;
      }
      switchTab('stats');
      initConsoleWebSocket();
      refreshGlobalBadges();
    }

    function toggleLoginPassword() {
      const input = document.getElementById('login-password');
      const eye = document.getElementById('login-password-eye');
      if (!input || !eye) return;
      if (input.type === 'password') {
        input.type = 'text';
        eye.innerHTML = lucideIcon('eye-off', 'w-[18px] h-[18px] text-[#2EC4B6]');
      } else {
        input.type = 'password';
        eye.innerHTML = lucideIcon('eye', 'w-[18px] h-[18px]');
      }
    }

    async function handleLogin(e) {
      e.preventDefault();
      const errBox = document.getElementById('login-error');
      const btn = document.getElementById('btn-login');
      const btnText = document.getElementById('btn-login-text');
      const btnIcon = document.getElementById('btn-login-icon');
      errBox.classList.add('hidden');
      const email = document.getElementById('login-email').value.trim();
      const password = document.getElementById('login-password').value;

      if (btn) btn.disabled = true;
      if (btnText) btnText.innerText = 'جاري تسجيل الدخول...';
      if (btnIcon) btnIcon.innerHTML = lucideIcon('loader-circle', 'w-[18px] h-[18px] animate-spin');

      try {
        const res = await fetch('/api/auth/login', {
          method: 'POST',
          headers: { 'Content-Type': 'application/json' },
          body: JSON.stringify({ email, password })
        });
        const data = await res.json();
        if (!res.ok) throw new Error(data.error || 'فشل تسجيل الدخول');
        const allowedRoles = ['admin', 'superadmin', 'super_admin', 'platform_admin'];
        if (data.user && !allowedRoles.includes(String(data.user.role || '').toLowerCase())) {
          throw new Error('هذا الحساب غير مصرح له بالدخول إلى لوحة التحكم');
        }

        authToken = data.token;
        currentUser = data.user;
        localStorage.setItem('venus_admin_token', authToken);
        localStorage.setItem('venus_admin_user', JSON.stringify(currentUser));
        showApp();
      } catch (err) {
        errBox.innerText = err.message;
        errBox.classList.remove('hidden');
      } finally {
        if (btn) btn.disabled = false;
        if (btnText) btnText.innerText = 'تسجيل الدخول';
        if (btnIcon) btnIcon.innerHTML = lucideIcon('arrow-left', 'w-[18px] h-[18px]');
      }
    }

    function handleLogout() {
      authToken = '';
      currentUser = null;
      localStorage.removeItem('venus_admin_token');
      localStorage.removeItem('venus_admin_user');
      showLogin();
    }

    if (authToken && currentUser) {
      showApp();
    } else {
      showLogin();
    }

    // =========================================================================
    // 7-TAB NAVIGATION CONTROLLER
    // =========================================================================
    function switchTab(tabId) {
      currentTab = tabId;
      document.querySelectorAll('.tab-pane').forEach(el => el.classList.add('hidden'));
      const activePane = document.getElementById('tab-content-' + tabId);
      if (activePane) activePane.classList.remove('hidden');

      document.querySelectorAll('.nav-tab-btn').forEach(btn => {
        btn.classList.remove('bg-[#CBF3F0]', 'text-[#0F172A]', 'border', 'border-[#2EC4B6]/40', 'shadow-sm');
        btn.classList.add('text-[#475569]', 'hover:bg-[#CBF3F0]/40');
        const icon = btn.querySelector('.nav-icon');
        if (icon) {
          icon.classList.add('text-[#64748B]');
          icon.classList.remove('text-[#1FA396]');
        }
      });
      const activeBtn = document.getElementById('nav-' + tabId);
      if (activeBtn) {
        activeBtn.classList.remove('text-[#475569]', 'hover:bg-[#CBF3F0]/40');
        activeBtn.classList.add('bg-[#CBF3F0]', 'text-[#0F172A]', 'border', 'border-[#2EC4B6]/40', 'shadow-sm');
        const icon = activeBtn.querySelector('.nav-icon');
        if (icon) {
          icon.classList.remove('text-[#64748B]');
          icon.classList.add('text-[#1FA396]');
        }
      }

      const titles = {
        stats: 'الرئيسية',
        users: 'المشتركين',
        activation: 'الباقات وأكواد التفعيل',
        wallet: 'المحافظ والسجل المالي',
        cards: 'البطاقات وخزنة الأكواد',
        support: 'الدعم والتنبيهات',
        appconfig: 'إعدادات المنصة والرقابة'
      };
      const titleEl = document.getElementById('current-tab-title');
      if (titleEl && titles[tabId]) titleEl.innerText = titles[tabId];

      if (tabId === 'stats') loadStats();
      if (tabId === 'users') loadUsers();
      if (tabId === 'activation') { loadSubscriptionPlans(); loadActivationCodes(); }
      if (tabId === 'wallet') loadWalletTab();
      if (tabId === 'cards') loadDigitalCards();
      if (tabId === 'support') loadSupportData();
      if (tabId === 'appconfig') loadSettingsTab();
    }

    // =========================================================================
    // TAB 1: DASHBOARD STATS & LOW-STOCK CARD VAULT BANNER (< 5)
    // =========================================================================
    async function loadStats() {
      try {
        const res = await apiFetch('/api/admin/stats');
        const data = await res.json();
        if (res.ok) {
          document.getElementById('stat-total-users').innerText = (data.total_subscribers || 0).toLocaleString('en-US');
          document.getElementById('stat-active-subs').innerText = (data.active_subscribers || 0).toLocaleString('en-US');
          document.getElementById('stat-total-balance').innerText = formatIQD(data.total_wallet_balance || 0);
          document.getElementById('stat-zaincash-today').innerText = formatIQD(data.total_zain_amount || 0);
          document.getElementById('stat-codes-avail').innerText = (data.active_codes || 0) + ' كود تفعيل متاح';
          document.getElementById('stat-vault-avail').innerText = (data.available_vouchers || 0) + ' كارت جاهز بالخزنة';
          document.getElementById('stat-sales-profit').innerText = 'أرباح المبيعات: ' + formatIQD(data.total_sales_profit || 0);
        }
      } catch (err) {
        console.error('Stats error:', err);
      }

      // Check Low-Stock Card Vault (< 5 codes)
      try {
        const vRes = await apiFetch('/api/admin/vouchers');
        const vData = await vRes.json();
        const banner = document.getElementById('low-stock-banner');
        const details = document.getElementById('low-stock-details');
        const badge = document.getElementById('badge-radar-low');
        if (vRes.ok && vData.stock) {
          const lowItems = Object.entries(vData.stock)
            .filter(([, count]) => count < 5)
            .map(([vid, count]) => vid + ' (' + count + ' متبقي)');
          if (lowItems.length > 0) {
            if (details) details.innerText = 'الفئات المنخفضة: ' + lowItems.join(' • ');
            if (banner) banner.classList.remove('hidden');
            if (badge) { badge.innerText = lowItems.length; badge.classList.remove('hidden'); }
          } else {
            if (banner) banner.classList.add('hidden');
            if (badge) badge.classList.add('hidden');
          }
        }
      } catch (e) {
        console.warn('Low stock check warning:', e);
      }
    }

    // =========================================================================
    // TAB 2: SUBSCRIBERS MANAGEMENT
    // =========================================================================
    async function loadUsers() {
      try {
        const res = await apiFetch('/api/admin/users');
        const data = await res.json();
        if (res.ok && Array.isArray(data)) {
          allUsers = data;
          renderUsersTable();
        }
      } catch (err) {
        console.error('Users load error:', err);
      }
    }

    function setUserFilter(filter) {
      currentFilter = filter;
      document.querySelectorAll('.user-filter-btn').forEach(btn => {
        btn.className = btn.getAttribute('data-filter') === filter
          ? 'user-filter-btn whitespace-nowrap shrink-0 px-3.5 py-1.5 rounded-xl text-xs font-bold bg-[#2EC4B6] text-white shadow-sm transition'
          : 'user-filter-btn whitespace-nowrap shrink-0 px-3.5 py-1.5 rounded-xl text-xs font-bold text-[#475569] bg-slate-50 hover:bg-[#CBF3F0]/50 transition';
      });
      renderUsersTable();
    }

    function isSubscriptionActive(u) {
      if (!u || !u.subscription_ends_at) return false;
      return new Date(u.subscription_ends_at).getTime() > Date.now();
    }

    function renderUsersTable() {
      const tbody = document.getElementById('users-table-body');
      const mobileCards = document.getElementById('users-mobile-cards');
      if (!tbody && !mobileCards) return;
      const q = (document.getElementById('user-search')?.value || '').toLowerCase();

      const filtered = allUsers.filter(u => {
        if (String(u.role || '').toLowerCase() === 'system' || String(u.email || '').toLowerCase().endsWith('@venus.internal')) {
          return false;
        }
        const matchesQuery = !q || (u.email && u.email.toLowerCase().includes(q)) ||
          (u.full_name && u.full_name.toLowerCase().includes(q)) ||
          (u.store_name && u.store_name.toLowerCase().includes(q)) ||
          (u.phone && u.phone.includes(q));
        if (!matchesQuery) return false;
        if (currentFilter === 'all') return true;
        if (currentFilter === 'pending') return !u.is_approved;
        if (currentFilter === 'active') return isSubscriptionActive(u);
        if (currentFilter === 'expired') return !isSubscriptionActive(u);
        return true;
      });

      if (filtered.length === 0) {
        if (tbody) tbody.innerHTML = '<tr><td colspan="8" class="py-10 text-center text-slate-400 font-bold">لا يوجد مشتركون مطابقون للبحث</td></tr>';
        if (mobileCards) mobileCards.innerHTML = '<div class="py-10 text-center space-y-2 text-slate-400"><div class="inline-flex p-3 rounded-2xl bg-slate-100">' + lucideIcon('users', 'w-6 h-6') + '</div><p class="text-xs font-bold">لا يوجد مشتركون مطابقون للبحث</p></div>';
        return;
      }

      if (mobileCards) {
        mobileCards.innerHTML = filtered.map(u => {
          const subOk = isSubscriptionActive(u);
          const roleBadge = u.role === 'admin'
            ? '<span class="px-2 py-0.5 rounded-full text-[10px] font-black bg-[#0F172A] text-white">مدير</span>'
            : '<span class="px-2 py-0.5 rounded-full text-[10px] font-black bg-[#CBF3F0] text-[#0F766E]">مشترك</span>';
          const subBadge = subOk
            ? '<span class="px-2 py-0.5 rounded-full text-[10px] font-black bg-[#CBF3F0]/60 text-[#1FA396]">نشط</span>'
            : '<span class="px-2 py-0.5 rounded-full text-[10px] font-black bg-slate-100 text-slate-500">منتهي</span>';
          const approveBtn = !u.is_approved
            ? `<button onclick="approveUser(${u.id})" title="تفعيل الحساب" class="flex-1 py-2 rounded-xl bg-[#2EC4B6] text-white text-[11px] font-bold flex items-center justify-center gap-1">${lucideIcon('check-circle', 'w-3.5 h-3.5')}<span>تفعيل</span></button>`
            : '';
          return `
            <div class="p-4 rounded-2xl bg-white border border-slate-200/80 shadow-sm space-y-3">
              <div class="flex items-start justify-between gap-2">
                <div class="min-w-0">
                  <div class="font-black text-sm text-[#0F172A] truncate">${escapeHtml(u.store_name || u.full_name || u.email)}</div>
                  <div class="text-[11px] text-[#475569] truncate" dir="ltr" style="text-align:right">${escapeHtml(u.email)}</div>
                </div>
                <div class="text-left shrink-0">
                  <div class="font-black text-sm text-[#2EC4B6]">${formatIQD(u.wallet_balance || 0)}</div>
                  <div class="mt-1">${roleBadge}</div>
                </div>
              </div>
              <div class="flex flex-wrap items-center justify-between gap-2 text-[11px] text-[#475569] pt-2 border-t border-slate-100">
                <span class="font-bold" dir="ltr">${escapeHtml(u.phone || '—')}</span>
                <div class="flex items-center gap-2">${subBadge}<span class="font-bold text-[#D97706]">${escapeHtml(u.plan_name || 'تجريبي')}</span></div>
                <span class="text-slate-400">${u.subscription_ends_at ? formatDate(u.subscription_ends_at) : '—'}</span>
              </div>
              <div class="flex items-center gap-1.5 pt-1">
                ${approveBtn}
                <button onclick="openSubscriber360(${u.id})" title="ملف شامل" class="p-2 rounded-xl bg-[#CBF3F0]/50 text-[#0F766E] hover:bg-[#CBF3F0] transition">${lucideIcon('scan-eye', 'w-4 h-4')}</button>
                <button onclick="openManageSubModal(${u.id})" title="الاشتراك" class="p-2 rounded-xl bg-[#FFBF69]/25 text-[#D97706] hover:bg-[#FFBF69]/45 transition">${lucideIcon('crown', 'w-4 h-4')}</button>
                <button onclick="openWalletAdjustModal(${u.id})" title="المحفظة" class="p-2 rounded-xl bg-[#CBF3F0]/50 text-[#1FA396] hover:bg-[#CBF3F0] transition">${lucideIcon('wallet', 'w-4 h-4')}</button>
                <button onclick="openDeviceControls(${u.id}, '${escapeHtml(u.email)}', ${!!u.is_device_locked}, '${escapeHtml(u.device_id || '')}')" title="الأجهزة" class="p-2 rounded-xl bg-slate-100 text-[#475569] hover:bg-slate-200 transition">${lucideIcon('smartphone', 'w-4 h-4')}</button>
                <button onclick="openEditUserModal(${u.id})" title="تعديل" class="p-2 rounded-xl bg-slate-100 text-[#0F172A] hover:bg-slate-200 transition">${lucideIcon('pencil', 'w-4 h-4')}</button>
                <button onclick="deleteUserPrompt(${u.id}, '${escapeHtml(u.store_name || u.full_name || u.email)}')" title="حذف" class="p-2 rounded-xl bg-rose-50 text-[#EF4444] hover:bg-rose-100 transition mr-auto">${lucideIcon('trash-2', 'w-4 h-4')}</button>
              </div>
            </div>
          `;
        }).join('');
      }

      if (tbody) {
        tbody.innerHTML = filtered.map(u => {
          const subOk = isSubscriptionActive(u);
          const roleBadge = u.role === 'admin'
            ? '<span class="px-2 py-0.5 rounded-full text-[10px] font-black bg-[#0F172A] text-white">مدير</span>'
            : '<span class="px-2 py-0.5 rounded-full text-[10px] font-black bg-[#CBF3F0]/70 text-[#0F766E]">مشترك</span>';
          const subBadge = subOk
            ? '<span class="px-2 py-0.5 rounded-full text-[10px] font-black bg-[#CBF3F0]/60 text-[#1FA396]">نشط</span>'
            : '<span class="px-2 py-0.5 rounded-full text-[10px] font-black bg-slate-100 text-slate-500">منتهي</span>';
          const approveBtn = !u.is_approved
            ? `<button onclick="approveUser(${u.id})" title="تفعيل الحساب" class="p-1.5 rounded-lg text-[#1FA396] hover:bg-[#CBF3F0]/60 transition">${lucideIcon('check-circle', 'w-[18px] h-[18px]')}</button>`
            : '';

          return `
            <tr class="hover:bg-slate-50/80 transition">
              <td class="py-3 px-3">
                <div class="font-bold text-[#0F172A]">${escapeHtml(u.store_name || u.full_name || u.email)}</div>
                <div class="text-[10px] text-slate-400 font-mono" dir="ltr" style="text-align:right">${escapeHtml(u.email)}</div>
              </td>
              <td class="py-3 px-3 font-mono font-bold text-[#475569]" dir="ltr" style="text-align:right">${escapeHtml(u.phone || '—')}</td>
              <td class="py-3 px-3 space-y-1">
                <div>${roleBadge}</div>
                <div class="text-[10px] font-bold text-[#D97706]">${escapeHtml(u.plan_name || 'مشترك تجريبي')}</div>
              </td>
              <td class="py-3 px-3 font-black text-[#1FA396]">${formatIQD(u.wallet_balance || 0)}</td>
              <td class="py-3 px-3">
                ${subBadge}
                <div class="text-[10px] text-slate-400 mt-0.5">${u.subscription_ends_at ? formatDate(u.subscription_ends_at) : '—'}</div>
              </td>
              <td class="py-3 px-3 text-[11px] text-[#475569]">${u.is_device_locked ? '<span class="inline-flex items-center gap-1 text-[#D97706] font-bold">' + lucideIcon('lock', 'w-3.5 h-3.5') + 'مقفل</span>' : 'مفتوح'}</td>
              <td class="py-3 px-3 text-[11px] text-[#475569]">${formatDate(u.created_at)}</td>
              <td class="py-3 px-3 text-center">
                <div class="flex items-center justify-center gap-1">
                  ${approveBtn}
                  <button onclick="openSubscriber360(${u.id})" title="ملف شامل" class="p-1.5 rounded-lg text-[#1FA396] hover:bg-[#CBF3F0]/60 transition">${lucideIcon('scan-eye', 'w-[18px] h-[18px]')}</button>
                  <button onclick="openManageSubModal(${u.id})" title="إدارة الاشتراك" class="p-1.5 rounded-lg text-[#D97706] hover:bg-[#FFBF69]/25 transition">${lucideIcon('crown', 'w-[18px] h-[18px]')}</button>
                  <button onclick="openWalletAdjustModal(${u.id})" title="تعديل المحفظة" class="p-1.5 rounded-lg text-[#1FA396] hover:bg-[#CBF3F0]/60 transition">${lucideIcon('wallet', 'w-[18px] h-[18px]')}</button>
                  <button onclick="openDeviceControls(${u.id}, '${escapeHtml(u.email)}', ${!!u.is_device_locked}, '${escapeHtml(u.device_id || '')}')" title="أجهزة وجلسات" class="p-1.5 rounded-lg text-[#64748B] hover:bg-slate-100 transition">${lucideIcon('smartphone', 'w-[18px] h-[18px]')}</button>
                  <button onclick="openEditUserModal(${u.id})" title="تعديل" class="p-1.5 rounded-lg text-[#2EC4B6] hover:bg-[#CBF3F0]/60 transition">${lucideIcon('pencil', 'w-[18px] h-[18px]')}</button>
                  <button onclick="deleteUserPrompt(${u.id}, '${escapeHtml(u.store_name || u.full_name || u.email)}')" title="حذف" class="p-1.5 rounded-lg text-[#EF4444] hover:bg-rose-50 transition">${lucideIcon('trash-2', 'w-[18px] h-[18px]')}</button>
                </div>
              </td>
            </tr>
          `;
        }).join('');
      }
    }

    async function approveUser(id) {
      try {
        const res = await apiFetch('/api/admin/users/' + id + '/approve', { method: 'PUT', body: '{}' });
        if (!res.ok) throw new Error('فشل التفعيل');
        showToast('تمت الموافقة على الحساب بنجاح');
        loadUsers();
      } catch (err) {
        showToast(err.message, 'error');
      }
    }

    function openAddUserModal() {
      document.getElementById('add-user-name').value = '';
      document.getElementById('add-user-store').value = '';
      document.getElementById('add-user-email').value = '';
      document.getElementById('add-user-phone').value = '';
      document.getElementById('add-user-password').value = '';
      document.getElementById('add-user-role').value = 'subscriber';
      openModal('modal-add-user');
    }

    async function handleCreateUser(e) {
      e.preventDefault();
      const payload = {
        full_name: document.getElementById('add-user-name').value.trim(),
        store_name: document.getElementById('add-user-store').value.trim(),
        email: document.getElementById('add-user-email').value.trim(),
        phone: document.getElementById('add-user-phone').value.trim(),
        password: document.getElementById('add-user-password').value,
        role: document.getElementById('add-user-role').value
      };
      try {
        const res = await apiFetch('/api/admin/users', { method: 'POST', body: JSON.stringify(payload) });
        const data = await res.json();
        if (!res.ok) throw new Error(data.error || 'فشل إنشاء المشترك');
        closeModal('modal-add-user');
        showToast('تمت إضافة المشترك بنجاح');
        loadUsers();
      } catch (err) {
        showToast(err.message, 'error');
      }
    }

    function openEditUserModal(id) {
      const u = allUsers.find(x => x.id === id);
      if (!u) return;
      document.getElementById('edit-user-id').value = u.id;
      document.getElementById('edit-user-name').value = u.full_name || '';
      document.getElementById('edit-user-store').value = u.store_name || '';
      document.getElementById('edit-user-phone').value = u.phone || '';
      document.getElementById('edit-user-role').value = u.role || 'subscriber';
      openModal('modal-edit-user');
    }

    async function handleUpdateUser(e) {
      e.preventDefault();
      const id = document.getElementById('edit-user-id').value;
      const payload = {
        full_name: document.getElementById('edit-user-name').value.trim(),
        store_name: document.getElementById('edit-user-store').value.trim(),
        phone: document.getElementById('edit-user-phone').value.trim(),
        role: document.getElementById('edit-user-role').value
      };
      try {
        const res = await apiFetch('/api/admin/users/' + id, { method: 'PUT', body: JSON.stringify(payload) });
        const data = await res.json();
        if (!res.ok) throw new Error(data.error || 'فشل تعديل البيانات');
        closeModal('modal-edit-user');
        showToast('تم تحديث بيانات المشترك بنجاح');
        loadUsers();
      } catch (err) {
        showToast(err.message, 'error');
      }
    }

    async function deleteUserPrompt(id, name) {
      if (!confirm('هل أنت متأكد من حذف المشترك (' + name + ')؟ سيتم إلغاء وصوله نهائياً.')) return;
      try {
        const res = await apiFetch('/api/admin/users/' + id, { method: 'DELETE' });
        const data = await res.json();
        if (!res.ok) throw new Error(data.error || 'فشل حذف المشترك');
        showToast('تم حذف المشترك بنجاح');
        loadUsers();
      } catch (err) {
        showToast(err.message, 'error');
      }
    }

    function openManageSubModal(userId) {
      const u = allUsers.find(x => x.id === userId);
      if (!u) return;
      document.getElementById('sub-mgr-user-id').value = u.id;
      document.getElementById('sub-mgr-user-name').innerText = (u.store_name || u.full_name || u.email);
      document.getElementById('sub-mgr-current').innerText = 'الباقة الحالية: ' + (u.plan_name || '—') + ' | الانتهاء: ' + formatDate(u.subscription_ends_at);
      document.getElementById('sub-mgr-action').value = 'set_plan';
      document.getElementById('sub-mgr-days').value = 30;
      document.getElementById('sub-mgr-note').value = '';
      toggleSubMgrFields();
      openModal('modal-manage-sub');
    }

    function toggleSubMgrFields() {
      const action = document.getElementById('sub-mgr-action').value;
      const wrap = document.getElementById('sub-mgr-fields-wrap');
      const planWrap = document.getElementById('sub-mgr-plan-wrap');
      if (action === 'cancel') {
        wrap.classList.add('hidden');
      } else {
        wrap.classList.remove('hidden');
        if (action === 'set_plan') planWrap.classList.remove('hidden');
        else planWrap.classList.add('hidden');
      }
    }

    async function handleManageSubscription(e) {
      e.preventDefault();
      const userId = document.getElementById('sub-mgr-user-id').value;
      const payload = {
        action: document.getElementById('sub-mgr-action').value,
        plan_name: document.getElementById('sub-mgr-plan').value,
        days: parseInt(document.getElementById('sub-mgr-days').value, 10) || 0,
        note: document.getElementById('sub-mgr-note').value.trim()
      };
      try {
        const res = await apiFetch('/api/admin/users/' + userId + '/subscription', { method: 'POST', body: JSON.stringify(payload) });
        const data = await res.json();
        if (!res.ok) throw new Error(data.error || 'فشل تحديث الاشتراك');
        closeModal('modal-manage-sub');
        showToast(data.message || 'تم تحديث الاشتراك بنجاح');
        loadUsers();
      } catch (err) {
        showToast(err.message, 'error');
      }
    }

    // =========================================================================
    // TAB 3: SUBSCRIPTION PLANS & ACTIVATION CODES
    // =========================================================================
    async function loadSubscriptionPlans() {
      const grid = document.getElementById('plans-editor-grid');
      if (!grid) return;
      try {
        const res = await apiFetch('/api/subscriptions/plans');
        const data = await res.json();
        if (res.ok && Array.isArray(data.plans)) {
          allPlans = data.plans;
          grid.innerHTML = allPlans.map((p, idx) => `
            <div class="p-4 bg-slate-50 rounded-2xl border border-slate-200 space-y-3" data-plan-key="${escapeHtml(p.plan_key)}">
              <div class="flex items-center justify-between">
                <input type="text" id="plan-title-${idx}" value="${escapeHtml(p.title)}" class="font-black text-sm text-slate-800 bg-white border border-slate-200 rounded-lg px-2 py-1 w-32 outline-none focus:border-brand">
                <span class="text-[10px] font-mono text-slate-400 font-bold">${escapeHtml(p.plan_key)}</span>
              </div>
              <div class="grid grid-cols-2 gap-2 text-[11px]">
                <div>
                  <label class="text-slate-500 font-bold block mb-0.5">السعر قبل الخصم</label>
                  <input type="number" id="plan-orig-${idx}" value="${Math.round(p.original_price_iqd || p.price_iqd)}" class="w-full px-2 py-1.5 bg-white border border-slate-200 rounded-lg font-bold outline-none focus:border-brand">
                </div>
                <div>
                  <label class="text-slate-500 font-bold block mb-0.5">السعر الحالي (د.ع)</label>
                  <input type="number" id="plan-price-${idx}" value="${Math.round(p.price_iqd)}" class="w-full px-2 py-1.5 bg-white border border-slate-200 rounded-lg font-black text-[#0F766E] outline-none focus:border-brand">
                </div>
                <div>
                  <label class="text-slate-500 font-bold block mb-0.5">الخصم (%)</label>
                  <input type="number" id="plan-disc-${idx}" value="${p.discount_percent || 0}" min="0" max="100" class="w-full px-2 py-1.5 bg-white border border-slate-200 rounded-lg font-bold outline-none focus:border-brand">
                </div>
                <div>
                  <label class="text-slate-500 font-bold block mb-0.5">المدة (أيام)</label>
                  <input type="number" id="plan-days-${idx}" value="${p.duration_days || 30}" min="1" class="w-full px-2 py-1.5 bg-white border border-slate-200 rounded-lg font-bold outline-none focus:border-brand">
                </div>
              </div>
              <div>
                <label class="text-[11px] text-slate-500 font-bold block mb-0.5">الشارة (Badge)</label>
                <input type="text" id="plan-badge-${idx}" value="${escapeHtml(p.badge_text || '')}" class="w-full px-2 py-1.5 bg-white border border-slate-200 rounded-lg text-xs font-bold outline-none focus:border-brand">
              </div>
            </div>
          `).join('');
        }
      } catch (err) {
        grid.innerHTML = '<div class="col-span-full py-6 text-center text-rose-500 text-xs font-bold">خطأ في تحميل الباقات</div>';
      }
    }

    async function saveSubscriptionPlans() {
      if (!allPlans.length) return;
      const btn = document.getElementById('btn-save-plans');
      if (btn) btn.disabled = true;
      const updated = allPlans.map((p, idx) => ({
        plan_key: p.plan_key,
        title: document.getElementById('plan-title-' + idx).value.trim(),
        original_price_iqd: Number(document.getElementById('plan-orig-' + idx).value) || 0,
        price_iqd: Number(document.getElementById('plan-price-' + idx).value) || 0,
        discount_percent: parseInt(document.getElementById('plan-disc-' + idx).value, 10) || 0,
        duration_days: parseInt(document.getElementById('plan-days-' + idx).value, 10) || 30,
        badge_text: document.getElementById('plan-badge-' + idx).value.trim()
      }));
      try {
        const res = await apiFetch('/api/admin/subscriptions/plans', {
          method: 'PUT',
          body: JSON.stringify({ plans: updated })
        });
        const data = await res.json();
        if (!res.ok) throw new Error(data.error || 'فشل حفظ الباقات');
        showToast('تم حفظ أسعار وتخفيضات الباقات بنجاح');
        loadSubscriptionPlans();
      } catch (err) {
        showToast(err.message, 'error');
      } finally {
        if (btn) btn.disabled = false;
      }
    }

    function openGenerateCodesModal() {
      document.getElementById('gen-codes-result-box').classList.add('hidden');
      onSelectGenCodePlan(document.getElementById('gen-codes-plan').value);
      openModal('modal-generate-codes');
    }

    function onSelectGenCodePlan(planTitle) {
      const matched = allPlans.find(p => p.title === planTitle);
      if (matched) {
        document.getElementById('gen-codes-days').value = matched.duration_days || 30;
        document.getElementById('gen-codes-price').value = Math.round(matched.price_iqd || 0);
        return;
      }
      if (planTitle === 'أعمال') {
        document.getElementById('gen-codes-days').value = 365;
        document.getElementById('gen-codes-price').value = 125000;
      } else if (planTitle === 'بلص') {
        document.getElementById('gen-codes-days').value = 180;
        document.getElementById('gen-codes-price').value = 55000;
      } else {
        document.getElementById('gen-codes-days').value = 30;
        document.getElementById('gen-codes-price').value = 15000;
      }
    }

    async function handleGenerateCodes(e) {
      e.preventDefault();
      const btn = document.getElementById('btn-gen-codes-submit');
      if (btn) btn.disabled = true;
      const payload = {
        plan_name: document.getElementById('gen-codes-plan').value,
        duration_days: parseInt(document.getElementById('gen-codes-days').value, 10) || 30,
        price_iqd: Number(document.getElementById('gen-codes-price').value) || 0,
        count: parseInt(document.getElementById('gen-codes-count').value, 10) || 1
      };
      try {
        const res = await apiFetch('/api/admin/activation-codes/generate', {
          method: 'POST',
          body: JSON.stringify(payload)
        });
        const data = await res.json();
        if (!res.ok) throw new Error(data.error || 'فشل توليد الأكواد');
        lastGeneratedCodes = data.codes || [];
        const listEl = document.getElementById('gen-codes-list');
        listEl.innerHTML = lastGeneratedCodes.map(c => `
          <div class="flex items-center justify-between bg-white px-3 py-2 rounded-xl border border-[#2EC4B6]/40">
            <span class="font-black text-brand">${escapeHtml(c.code)}</span>
            <button type="button" onclick="copyToClipboard('${escapeHtml(c.code)}')" class="text-slate-500 hover:text-[#2EC4B6] transition">${lucideIcon('copy', 'w-4 h-4')}</button>
          </div>
        `).join('');
        document.getElementById('gen-codes-result-box').classList.remove('hidden');
        showToast('تم توليد ' + lastGeneratedCodes.length + ' كود تفعيل بنجاح');
        loadActivationCodes();
      } catch (err) {
        showToast(err.message, 'error');
      } finally {
        if (btn) btn.disabled = false;
      }
    }

    function copyGeneratedCodes() {
      if (!lastGeneratedCodes.length) return;
      const txt = lastGeneratedCodes.map(c => c.code + ' (' + c.plan_name + ' - ' + c.duration_days + ' يوم)').join('\n');
      copyToClipboard(txt);
    }

    function shareGeneratedCodesWhatsApp() {
      if (!lastGeneratedCodes.length) return;
      const txt = 'أكواد تفعيل فينوس POS:\n' + lastGeneratedCodes.map(c => c.code + ' — ' + c.plan_name + ' (' + c.duration_days + ' يوم)').join('\n');
      window.open('https://api.whatsapp.com/send?text=' + encodeURIComponent(txt), '_blank');
    }

    function exportGeneratedCodesCSV() {
      exportArrayAsCSV(lastGeneratedCodes, 'venus_generated_codes.csv');
    }

    function exportCodesCSV() {
      exportArrayAsCSV(allCodes, 'venus_all_activation_codes.csv');
    }

    function exportArrayAsCSV(rows, filename) {
      if (!rows || !rows.length) {
        showToast('لا توجد أكواد للتصدير', 'error');
        return;
      }
      const header = ['Code', 'Plan', 'Days', 'Price_IQD', 'Used', 'Used_By', 'Created_At'];
      const lines = [header.join(',')].concat(rows.map(c => [
        '"' + (c.code || '') + '"',
        '"' + (c.plan_name || '') + '"',
        c.duration_days || 0,
        c.price_iqd || 0,
        c.is_used ? 'YES' : 'NO',
        '"' + (c.used_by_email || '') + '"',
        '"' + (c.created_at || '') + '"'
      ].join(',')));
      const blob = new Blob(['\ufeff' + lines.join('\n')], { type: 'text/csv;charset=utf-8;' });
      const url = URL.createObjectURL(blob);
      const a = document.createElement('a');
      a.href = url;
      a.download = filename;
      a.click();
      URL.revokeObjectURL(url);
    }

    async function loadActivationCodes() {
      const tbody = document.getElementById('codes-table-body');
      const mobileCards = document.getElementById('codes-mobile-cards');
      try {
        const res = await apiFetch('/api/admin/activation-codes');
        const data = await res.json();
        if (res.ok && Array.isArray(data)) {
          allCodes = data;
          if (data.length === 0) {
            if (tbody) tbody.innerHTML = '<tr><td colspan="8" class="py-8 text-center text-slate-400 font-bold">لا توجد أكواد تفعيل مصدرة</td></tr>';
            if (mobileCards) mobileCards.innerHTML = '<div class="py-8 text-center text-slate-400 text-xs font-bold">لا توجد أكواد تفعيل مصدرة</div>';
            return;
          }
          if (mobileCards) {
            mobileCards.innerHTML = data.map(c => `
              <div class="p-3.5 rounded-2xl bg-slate-50/70 border border-slate-200/80 space-y-2">
                <div class="flex items-center justify-between gap-2">
                  <span class="font-mono font-black text-[#1FA396] text-xs" dir="ltr">${escapeHtml(c.code)}</span>
                  ${c.is_used ? '<span class="px-2 py-0.5 rounded-full text-[10px] font-black bg-rose-50 text-[#EF4444]">مستخدم</span>' : '<span class="px-2 py-0.5 rounded-full text-[10px] font-black bg-[#CBF3F0] text-[#0F766E]">متاح</span>'}
                </div>
                <div class="flex items-center justify-between text-[11px] font-bold text-[#475569]">
                  <span>${escapeHtml(c.plan_name || 'باقة')} • ${c.duration_days || 30} يوم</span>
                  <span class="text-[#0F172A]">${formatIQD(c.price_iqd || 0)}</span>
                </div>
                <div class="flex items-center justify-between pt-1 border-t border-slate-200/60 text-[10px] text-slate-400">
                  <span>${formatDate(c.created_at)}</span>
                  <div class="flex items-center gap-2">
                    <button onclick="copyToClipboard('${escapeHtml(c.code)}')" title="نسخ" class="p-1.5 rounded-lg bg-white text-[#475569] hover:text-[#2EC4B6] border border-slate-200">${lucideIcon('copy', 'w-3.5 h-3.5')}</button>
                    <button onclick="shareSingleCodeWhatsApp('${escapeHtml(c.code)}', '${escapeHtml(c.plan_name)}', ${c.duration_days || 30})" title="واتساب" class="p-1.5 rounded-lg bg-[#2EC4B6] text-white">${lucideIcon('message-circle', 'w-3.5 h-3.5')}</button>
                  </div>
                </div>
              </div>
            `).join('');
          }
          if (tbody) {
            tbody.innerHTML = data.map(c => `
              <tr class="hover:bg-slate-50 transition">
                <td class="py-3 px-3 font-mono font-black text-[#1FA396] text-xs" dir="ltr" style="text-align:right">${escapeHtml(c.code)}</td>
                <td class="py-3 px-3 font-bold text-[#0F172A]">${escapeHtml(c.plan_name || 'باقة')}</td>
                <td class="py-3 px-3 font-bold text-[#475569]">${c.duration_days || 30} يوم</td>
                <td class="py-3 px-3 font-bold text-[#1FA396]">${formatIQD(c.price_iqd || 0)}</td>
                <td class="py-3 px-3">${c.is_used ? '<span class="px-2 py-0.5 rounded-full text-[10px] font-black bg-rose-50 text-[#EF4444]">مستخدم</span>' : '<span class="px-2 py-0.5 rounded-full text-[10px] font-black bg-[#CBF3F0]/60 text-[#1FA396]">متاح</span>'}</td>
                <td class="py-3 px-3 text-[#475569] font-mono text-[11px]" dir="ltr" style="text-align:right">${escapeHtml(c.used_by_email || '—')}</td>
                <td class="py-3 px-3 text-slate-400 text-[11px]">${formatDate(c.created_at)}</td>
                <td class="py-3 px-3 text-center">
                  <div class="flex items-center justify-center gap-1">
                    <button onclick="copyToClipboard('${escapeHtml(c.code)}')" title="نسخ" class="p-1.5 text-[#64748B] hover:text-[#2EC4B6] transition">${lucideIcon('copy', 'w-[18px] h-[18px]')}</button>
                    <button onclick="shareSingleCodeWhatsApp('${escapeHtml(c.code)}', '${escapeHtml(c.plan_name)}', ${c.duration_days || 30})" title="مشاركة واتساب" class="p-1.5 text-[#1FA396] hover:text-[#0F766E] transition">${lucideIcon('message-circle', 'w-[18px] h-[18px]')}</button>
                  </div>
                </td>
              </tr>
            `).join('');
          }
        }
      } catch (err) {
        if (tbody) tbody.innerHTML = '<tr><td colspan="8" class="py-8 text-center text-[#EF4444] font-bold">خطأ في تحميل الأكواد</td></tr>';
      }
    }

    function shareSingleCodeWhatsApp(code, plan, days) {
      const msg = 'كود تفعيل فينوس POS (' + plan + ' — ' + days + ' يوم):\n' + code;
      window.open('https://api.whatsapp.com/send?text=' + encodeURIComponent(msg), '_blank');
    }

    function copyToClipboard(text) {
      navigator.clipboard.writeText(text);
      showToast('تم النسخ للحافظة');
    }
