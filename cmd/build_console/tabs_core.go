package main

func GetTabsCore() string {
	return `        <!-- ========================================================================= -->
        <!-- TAB 1: DASHBOARD STATS & LOW-STOCK WARNINGS                               -->
        <!-- ========================================================================= -->
        <section id="tab-content-stats" class="tab-pane space-y-6">
          <div class="flex flex-col sm:flex-row sm:items-center justify-between gap-3">
            <div>
              <h2 class="text-xl font-black text-[#0F172A]">لوحة المتابعة اللحظية</h2>
              <p class="text-xs text-[#475569] mt-0.5">إحصائيات المشتركين والمحافظ ومخزون خزنة البطاقات الرقمية</p>
            </div>
            <button onclick="loadStats()" class="px-3.5 py-2 bg-white hover:bg-[#CBF3F0]/40 border border-slate-200 text-[#0F172A] rounded-xl font-bold text-xs shadow-sm flex items-center justify-center gap-2 transition">
              <span class="text-[#2EC4B6]">` + LucideIcon("refresh-cw", "w-4 h-4") + `</span><span>تحديث البيانات</span>
            </button>
          </div>

          <div id="low-stock-banner" class="hidden p-4 rounded-3xl bg-[#FFBF69]/20 border border-[#FF9F1C]/40 flex flex-col sm:flex-row sm:items-center justify-between gap-3">
            <div class="flex items-start gap-3">
              <div class="w-10 h-10 rounded-2xl bg-[#FFBF69]/40 text-[#B45309] flex items-center justify-center flex-shrink-0">
                ` + LucideIcon("alert-triangle", "w-5 h-5") + `
              </div>
              <div>
                <h3 class="text-sm font-black text-[#0F172A]">تنبيه نقص مخزون البطاقات الرقمية (أقل من 5 أكواد)</h3>
                <p id="low-stock-details" class="text-xs text-[#475569] mt-0.5 font-bold">...</p>
              </div>
            </div>
            <button onclick="switchTab('cards')" class="px-4 py-2 bg-[#FF9F1C] hover:bg-[#E58A0B] text-white rounded-xl text-xs font-bold shadow-sm transition flex-shrink-0">
              رفع أكواد جديدة
            </button>
          </div>

          <div class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-4 gap-4">
            <div class="bg-white p-5 rounded-3xl border border-slate-200/80 shadow-sm space-y-1.5">
              <div class="flex items-center justify-between">
                <span class="text-[#475569] text-xs font-bold">إجمالي المشتركين</span>
                <span class="w-9 h-9 rounded-xl bg-[#CBF3F0]/60 text-[#1FA396] flex items-center justify-center">` + LucideIcon("users", "w-[18px] h-[18px]") + `</span>
              </div>
              <div class="text-2xl font-black text-[#0F172A]" id="stat-total-users">0</div>
              <div class="text-[11px] font-bold text-slate-400" id="stat-codes-avail">0 كود تفعيل متاح</div>
            </div>
            <div class="bg-white p-5 rounded-3xl border border-slate-200/80 shadow-sm space-y-1.5">
              <div class="flex items-center justify-between">
                <span class="text-[#475569] text-xs font-bold">الاشتراكات الفعالة</span>
                <span class="w-9 h-9 rounded-xl bg-[#CBF3F0]/60 text-[#2EC4B6] flex items-center justify-center">` + LucideIcon("check-circle", "w-[18px] h-[18px]") + `</span>
              </div>
              <div class="text-2xl font-black text-[#2EC4B6]" id="stat-active-subs">0</div>
              <div class="text-[11px] font-bold text-[#1FA396]" id="stat-vault-avail">0 بطاقة جاهزة للبيع</div>
            </div>
            <div class="bg-white p-5 rounded-3xl border border-slate-200/80 shadow-sm space-y-1.5">
              <div class="flex items-center justify-between">
                <span class="text-[#475569] text-xs font-bold">إجمالي أرصدة المحافظ</span>
                <span class="w-9 h-9 rounded-xl bg-[#CBF3F0]/60 text-[#1FA396] flex items-center justify-center">` + LucideIcon("wallet", "w-[18px] h-[18px]") + `</span>
              </div>
              <div class="text-2xl font-black text-[#1FA396]" id="stat-total-balance">0 د.ع</div>
              <div class="text-[11px] font-bold text-slate-400">أرصدة المشتركين والوكلاء فقط</div>
            </div>
            <div class="bg-white p-5 rounded-3xl border border-slate-200/80 shadow-sm space-y-1.5">
              <div class="flex items-center justify-between">
                <span class="text-[#475569] text-xs font-bold">مدفوعات زين كاش والبطاقات</span>
                <span class="w-9 h-9 rounded-xl bg-[#FFBF69]/25 text-[#FF9F1C] flex items-center justify-center">` + LucideIcon("trending-up", "w-[18px] h-[18px]") + `</span>
              </div>
              <div class="text-2xl font-black text-[#D97706]" id="stat-zaincash-today">0 د.ع</div>
              <div class="text-[11px] font-bold text-[#1FA396]" id="stat-sales-profit">أرباح المبيعات: 0 د.ع</div>
            </div>
          </div>
        </section>

        <!-- ========================================================================= -->
        <!-- TAB 2: SUBSCRIBERS MANAGEMENT                                             -->
        <!-- ========================================================================= -->
        <section id="tab-content-users" class="tab-pane hidden space-y-6">
          <div class="flex flex-col sm:flex-row sm:items-center justify-between gap-4">
            <div>
              <h2 class="text-xl font-black text-[#0F172A]">المشتركين</h2>
              <p class="text-xs text-[#475569] mt-0.5">البحث الفوري، ملف المشترك الشامل، المحفظة، الاشتراك، والتحكم بالجهاز</p>
            </div>
            <div class="flex flex-wrap items-center gap-2">
              <button onclick="exportSubscribersCSV()" class="px-3.5 py-2 bg-[#CBF3F0]/55 hover:bg-[#CBF3F0] text-[#0F766E] border border-[#2EC4B6]/40 rounded-xl font-bold text-xs shadow-sm flex items-center gap-1.5 transition">
                ` + LucideIcon("file-spreadsheet", "w-[18px] h-[18px]") + `<span>تصدير البيانات</span>
              </button>
              <button onclick="openBulkActionModal()" class="px-3.5 py-2 bg-[#FFBF69]/25 hover:bg-[#FFBF69]/45 text-[#0F172A] border border-[#FFBF69] rounded-xl font-bold text-xs shadow-sm flex items-center gap-1.5 transition">
                <span class="text-[#D97706]">` + LucideIcon("layers", "w-[18px] h-[18px]") + `</span><span>إجراء جماعي</span>
              </button>
              <button onclick="openAddUserModal()" class="px-4 py-2 bg-[#FF9F1C] hover:bg-[#E58A0B] text-white rounded-xl font-bold text-xs shadow-md shadow-[#FF9F1C]/20 flex items-center gap-2 transition active:scale-[0.99]">
                ` + LucideIcon("user-plus", "w-[18px] h-[18px]") + `<span>إضافة مشترك</span>
              </button>
            </div>
          </div>

          <div class="flex flex-col md:flex-row items-stretch md:items-center justify-between gap-3 bg-white p-3.5 rounded-3xl border border-slate-200/80 shadow-sm">
            <div class="relative flex-1">
              <span class="absolute right-3.5 top-1/2 -translate-y-1/2 text-slate-400 pointer-events-none">` + LucideIcon("search", "w-4 h-4") + `</span>
              <input type="text" id="user-search" oninput="renderUsersTable()" placeholder="ابحث بالاسم، المتجر، البريد، أو الهاتف..." class="w-full pr-10 pl-4 py-2 bg-slate-50 border border-slate-200 rounded-xl text-xs font-bold text-[#0F172A] outline-none focus:border-[#2EC4B6] focus:ring-2 focus:ring-[#CBF3F0]">
            </div>
            <div class="flex items-center gap-2 overflow-x-auto no-scrollbar pb-0.5 md:pb-0">
              <button onclick="setUserFilter('all')" class="user-filter-btn whitespace-nowrap shrink-0 px-3.5 py-1.5 rounded-xl text-xs font-bold bg-[#2EC4B6] text-white shadow-sm transition" data-filter="all">الكل</button>
              <button onclick="setUserFilter('active')" class="user-filter-btn whitespace-nowrap shrink-0 px-3.5 py-1.5 rounded-xl text-xs font-bold text-[#475569] bg-slate-50 hover:bg-[#CBF3F0]/50 transition" data-filter="active">نشط</button>
              <button onclick="setUserFilter('expired')" class="user-filter-btn whitespace-nowrap shrink-0 px-3.5 py-1.5 rounded-xl text-xs font-bold text-[#475569] bg-slate-50 hover:bg-[#CBF3F0]/50 transition" data-filter="expired">منتهي</button>
              <button onclick="setUserFilter('pending')" class="user-filter-btn whitespace-nowrap shrink-0 px-3.5 py-1.5 rounded-xl text-xs font-bold text-[#475569] bg-slate-50 hover:bg-[#CBF3F0]/50 transition" data-filter="pending">بانتظار التفعيل</button>
            </div>
          </div>

          <div class="bg-white rounded-3xl border border-slate-200/80 shadow-sm overflow-hidden p-4">
            <!-- Mobile Stacked Fintech Cards (< 768px) -->
            <div id="users-mobile-cards" class="md:hidden space-y-3">
              <div class="animate-pulse space-y-3">
                <div class="h-28 bg-slate-100 rounded-2xl"></div>
                <div class="h-28 bg-slate-100 rounded-2xl"></div>
              </div>
            </div>
            <!-- Desktop Table (>= 768px) -->
            <div class="hidden md:block overflow-x-auto">
              <table class="w-full text-right border-collapse text-xs">
                <thead>
                  <tr class="bg-slate-50/80 border-b border-slate-200 text-[#475569] font-bold">
                    <th class="py-3 px-3">المتجر / المشترك</th>
                    <th class="py-3 px-3">الهاتف</th>
                    <th class="py-3 px-3">الدور / الباقة</th>
                    <th class="py-3 px-3">المحفظة</th>
                    <th class="py-3 px-3">الاشتراك</th>
                    <th class="py-3 px-3">الجهاز</th>
                    <th class="py-3 px-3">تاريخ الانضمام</th>
                    <th class="py-3 px-3 text-center">الإجراءات</th>
                  </tr>
                </thead>
                <tbody id="users-table-body" class="divide-y divide-slate-100 font-medium">
                  <tr><td colspan="8" class="py-8 text-center text-slate-400">جاري تحميل المشتركين...</td></tr>
                </tbody>
              </table>
            </div>
          </div>
        </section>

        <!-- ========================================================================= -->
        <!-- TAB 3: SUBSCRIPTION PLANS & ACTIVATION CODES                              -->
        <!-- ========================================================================= -->
        <section id="tab-content-activation" class="tab-pane hidden space-y-6">
          <div class="flex flex-col sm:flex-row sm:items-center justify-between gap-4">
            <div>
              <h2 class="text-xl font-black text-[#0F172A]">الباقات وأكواد التفعيل</h2>
              <p class="text-xs text-[#475569] mt-0.5">تعديل أسعار وتخفيضات الباقات السحابية وتوليد أكواد التفعيل الفورية</p>
            </div>
            <div class="flex flex-wrap items-center gap-2">
              <button onclick="exportCodesCSV()" class="px-3.5 py-2 bg-[#CBF3F0]/55 hover:bg-[#CBF3F0] text-[#0F766E] border border-[#2EC4B6]/40 rounded-xl font-bold text-xs shadow-sm flex items-center gap-1.5 transition">
                ` + LucideIcon("file-spreadsheet", "w-[18px] h-[18px]") + `<span>تصدير البيانات</span>
              </button>
              <button onclick="openGenerateCodesModal()" class="px-4 py-2 bg-[#FF9F1C] hover:bg-[#E58A0B] text-white rounded-xl font-bold text-xs shadow-md shadow-[#FF9F1C]/20 flex items-center gap-2 transition active:scale-[0.99]">
                ` + LucideIcon("sparkles", "w-[18px] h-[18px]") + `<span>توليد أكواد جديدة</span>
              </button>
            </div>
          </div>

          <div class="bg-white rounded-3xl border border-slate-200/80 shadow-sm p-5 space-y-4">
            <div class="flex flex-wrap items-center justify-between gap-3">
              <h3 class="text-sm font-black text-[#0F172A] flex items-center gap-2">
                <span class="text-[#FF9F1C]">` + LucideIcon("crown", "w-[18px] h-[18px]") + `</span>
                <span>إدارة أسعار وخصومات الباقات</span>
              </h3>
              <button onclick="saveSubscriptionPlans()" id="btn-save-plans" class="px-4 py-2 bg-[#2EC4B6] hover:bg-[#1FA396] text-white rounded-xl font-bold text-xs shadow-sm transition flex items-center gap-1.5">
                ` + LucideIcon("save", "w-4 h-4") + `<span>حفظ الباقات</span>
              </button>
            </div>
            <div id="plans-editor-grid" class="grid grid-cols-1 md:grid-cols-3 gap-4">
              <div class="col-span-full py-6 text-center text-slate-400 text-xs font-bold">جاري تحميل الباقات...</div>
            </div>
          </div>

          <div class="bg-white rounded-3xl border border-slate-200/80 shadow-sm overflow-hidden p-4 space-y-3">
            <h3 class="text-sm font-black text-[#0F172A]">سجل أكواد التفعيل المصدرة</h3>
            <div id="codes-mobile-cards" class="md:hidden space-y-3"></div>
            <div class="hidden md:block overflow-x-auto">
              <table class="w-full text-right border-collapse text-xs">
                <thead>
                  <tr class="bg-slate-50/80 border-b border-slate-200 text-[#475569] font-bold">
                    <th class="py-3 px-3">كود التفعيل</th>
                    <th class="py-3 px-3">الباقة</th>
                    <th class="py-3 px-3">المدة</th>
                    <th class="py-3 px-3">السعر</th>
                    <th class="py-3 px-3">الحالة</th>
                    <th class="py-3 px-3">المستخدم المفعل</th>
                    <th class="py-3 px-3">تاريخ التوليد</th>
                    <th class="py-3 px-3 text-center">مشاركة / نسخ</th>
                  </tr>
                </thead>
                <tbody id="codes-table-body" class="divide-y divide-slate-100 font-medium">
                  <tr><td colspan="8" class="py-8 text-center text-slate-400">جاري تحميل الأكواد...</td></tr>
                </tbody>
              </table>
            </div>
          </div>
        </section>
`
}
