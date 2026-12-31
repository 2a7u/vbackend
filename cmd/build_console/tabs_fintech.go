package main

func GetTabsFintech() string {
	return `        <!-- ========================================================================= -->
        <!-- TAB 4: WALLET, ZAINCASH, LEDGER & CREDIT LIMITS                           -->
        <!-- ========================================================================= -->
        <section id="tab-content-wallet" class="tab-pane hidden space-y-6">
          <div class="flex flex-col sm:flex-row sm:items-center justify-between gap-4">
            <div>
              <h2 class="text-xl font-black text-slate-800">المحافظ والسجل المالي</h2>
              <p class="text-xs text-slate-500 mt-0.5">حركات بوابة ZainCash، التغذية اليدوية، دفتر الأستاذ المزدوج، وسقوف الائتمان</p>
            </div>
            <div class="flex flex-wrap items-center gap-2">
              <button onclick="openQuickWalletAdjust()" class="px-3.5 py-2 bg-[#2EC4B6] hover:bg-[#1FA396] text-white rounded-xl font-bold text-xs shadow-sm flex items-center gap-1.5 transition">
                <i class="fa-solid fa-plus-minus"></i><span>تعديل رصيد مشترك</span>
              </button>
              <button onclick="triggerIntegrityCheck()" id="btn-verify-integrity" class="px-3.5 py-2 bg-brand hover:bg-brand-dark text-white rounded-xl font-bold text-xs shadow-sm flex items-center gap-1.5 transition">
                <i class="fa-solid fa-fingerprint"></i><span>فحص سلامة السلسلة</span>
              </button>
              <button onclick="openSetCreditLimitModal()" class="px-3.5 py-2 bg-slate-800 hover:bg-slate-900 text-white rounded-xl font-bold text-xs shadow-sm flex items-center gap-1.5 transition">
                <i class="fa-solid fa-hand-holding-dollar"></i><span>تعديل سقف ائتمان</span>
              </button>
            </div>
          </div>

          <!-- Hash Chain Integrity Status Card -->
          <div id="integrity-status-card" class="p-4 rounded-3xl bg-[#CBF3F0]/50 border border-[#2EC4B6]/40 flex flex-col md:flex-row md:items-center justify-between gap-4">
            <div class="flex items-center gap-3">
              <div class="w-10 h-10 rounded-2xl bg-[#CBF3F0] text-[#0F766E] flex items-center justify-center text-lg flex-shrink-0">
                <i class="fa-solid fa-shield-check"></i>
              </div>
              <div>
                <h3 class="font-black text-sm text-slate-900" id="integrity-status-title">جاري فحص سلاسل السجل المالي...</h3>
                <p class="text-xs text-[#0F766E] mt-0.5" id="integrity-status-desc">التحقق من تطابق القيود وسلاسل SHA-256</p>
              </div>
            </div>
            <div class="text-left text-[11px] font-bold text-slate-800">
              <span>آخر فحص: </span><span id="integrity-last-checked">—</span>
            </div>
          </div>

          <!-- Account Statement Generator -->
          <div class="bg-white rounded-3xl border border-slate-200/80 shadow-sm p-4 flex flex-col sm:flex-row sm:items-center justify-between gap-3">
            <div class="flex items-center gap-2 text-xs font-black text-slate-800">
              <i class="fa-solid fa-file-invoice-dollar text-brand"></i>
              <span>استخراج كشف حساب تفصيلي (PDF / واتساب):</span>
            </div>
            <div class="flex items-center gap-2 flex-1 max-w-md">
              <select id="statement-user-select" class="flex-1 px-3 py-2 bg-slate-50 border border-slate-200 rounded-xl text-xs font-bold text-slate-800 outline-none focus:border-brand"></select>
              <button onclick="generateAccountStatement()" class="px-4 py-2 bg-slate-800 hover:bg-slate-900 text-white rounded-xl text-xs font-bold transition flex-shrink-0">عرض الكشف</button>
            </div>
          </div>

          <!-- ZainCash Transactions -->
          <div class="bg-white rounded-3xl border border-slate-200/80 shadow-sm overflow-hidden p-4 space-y-3">
            <h3 class="text-sm font-black text-slate-800">حركات بوابة الدفع الإلكتروني (ZainCash)</h3>
            <div class="overflow-x-auto">
              <table class="w-full text-right border-collapse text-xs">
                <thead>
                  <tr class="bg-slate-50/80 border-b border-slate-200 text-slate-500 font-bold">
                    <th class="py-3 px-3">#</th>
                    <th class="py-3 px-3">المشترك</th>
                    <th class="py-3 px-3">الغرض</th>
                    <th class="py-3 px-3">المبلغ (د.ع)</th>
                    <th class="py-3 px-3">الحالة</th>
                    <th class="py-3 px-3">مرجع زين كاش</th>
                    <th class="py-3 px-3">التوقيت (بغداد)</th>
                  </tr>
                </thead>
                <tbody id="zaincash-table-body" class="divide-y divide-slate-100 font-medium">
                  <tr><td colspan="7" class="py-8 text-center text-slate-400">جاري تحميل حركات زين كاش...</td></tr>
                </tbody>
              </table>
            </div>
          </div>

          <!-- Agent Credit Limits & Debt -->
          <div class="bg-white rounded-3xl border border-slate-200/80 shadow-sm overflow-hidden p-4 space-y-3">
            <h3 class="text-sm font-black text-slate-800">سقوف الائتمان ومديونيات الوكلاء (Agent Credit Limits)</h3>
            <div class="overflow-x-auto">
              <table class="w-full text-right border-collapse text-xs">
                <thead>
                  <tr class="bg-slate-50/80 border-b border-slate-200 text-slate-500 font-bold">
                    <th class="py-3 px-3">الوكيل / المشترك</th>
                    <th class="py-3 px-3">الرصيد الحالي</th>
                    <th class="py-3 px-3">سقف الائتمان</th>
                    <th class="py-3 px-3">المتاح للسحب</th>
                    <th class="py-3 px-3">المديونية</th>
                    <th class="py-3 px-3 text-center">إجراء</th>
                  </tr>
                </thead>
                <tbody id="agent-debts-table-body" class="divide-y divide-slate-100 font-medium">
                  <tr><td colspan="6" class="py-6 text-center text-slate-400">جاري تحميل سقوف الائتمان...</td></tr>
                </tbody>
              </table>
            </div>
          </div>

          <!-- Double-Entry Ledger Table -->
          <div class="bg-white rounded-3xl border border-slate-200/80 shadow-sm overflow-hidden p-4 space-y-3">
            <div class="flex items-center justify-between">
              <h3 class="text-sm font-black text-slate-800">دفتر الأستاذ المزدوج (Double-Entry Ledger)</h3>
              <button onclick="loadLedgerEntries()" class="px-3 py-1.5 bg-slate-50 hover:bg-slate-100 border border-slate-200 text-slate-700 rounded-xl text-xs font-bold">تحديث القيود</button>
            </div>
            <div class="overflow-x-auto">
              <table class="w-full text-right border-collapse text-xs">
                <thead>
                  <tr class="bg-slate-50/80 border-b border-slate-200 text-slate-500 font-bold">
                    <th class="py-3 px-3">القيد</th>
                    <th class="py-3 px-3">الحساب</th>
                    <th class="py-3 px-3">مدين</th>
                    <th class="py-3 px-3">دائن</th>
                    <th class="py-3 px-3">الرصيد بعدها</th>
                    <th class="py-3 px-3">النوع / المرجع</th>
                    <th class="py-3 px-3">التوقيت</th>
                    <th class="py-3 px-3">التجزئة (Hash)</th>
                  </tr>
                </thead>
                <tbody id="ledger-table-body" class="divide-y divide-slate-100 font-medium">
                  <tr><td colspan="8" class="py-8 text-center text-slate-400">جاري تحميل دفتر الأستاذ...</td></tr>
                </tbody>
              </table>
            </div>
          </div>
        </section>

        <!-- ========================================================================= -->
        <!-- TAB 5: DIGITAL CARDS CATALOG, TIER PRICING & ENCRYPTED VOUCHER VAULT      -->
        <!-- ========================================================================= -->
        <section id="tab-content-cards" class="tab-pane hidden space-y-6">
          <div class="flex flex-col sm:flex-row sm:items-center justify-between gap-4">
            <div>
              <h2 class="text-xl font-black text-slate-800">البطاقات وخزنة الأكواد المشفرة</h2>
              <p class="text-xs text-slate-500 mt-0.5">كتالوج البطاقات، تسعير فئات VIP، ورفع الكروت المشفرة (AES-256-GCM + HMAC)</p>
            </div>
            <div class="flex flex-wrap items-center gap-2">
              <button onclick="openSetTierPriceModal()" class="px-3.5 py-2 bg-[#FFBF69]/20 hover:bg-[#FFBF69]/40 text-slate-900 border border-[#FFBF69] rounded-xl font-bold text-xs shadow-sm flex items-center gap-1.5 transition">
                <i class="fa-solid fa-tags"></i><span>تسعير VIP / الفئات</span>
              </button>
              <button onclick="openUploadVouchersModal()" class="px-3.5 py-2 bg-[#2EC4B6] hover:bg-[#1FA396] text-white rounded-xl font-bold text-xs shadow-sm flex items-center gap-1.5 transition">
                <i class="fa-solid fa-vault"></i><span>رفع أكواد للخزنة</span>
              </button>
              <button onclick="openAddCardModal()" class="px-4 py-2 bg-brand hover:bg-brand-dark text-white rounded-xl font-bold text-xs shadow-md shadow-brand/20 flex items-center gap-1.5 transition">
                <i class="fa-solid fa-plus"></i><span>إضافة بطاقة</span>
              </button>
            </div>
          </div>

          <!-- Digital Cards Grid -->
          <div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-4" id="cards-grid">
            <div class="col-span-full py-12 text-center text-slate-400 font-bold">جاري تحميل البطاقات...</div>
          </div>

          <!-- Price Tiers Overview -->
          <div class="bg-white rounded-3xl border border-slate-200/80 shadow-sm p-5 space-y-3">
            <h3 class="text-sm font-black text-slate-800">فئات التسعير المعتمدة (VIP / جملة / نقاط بيع)</h3>
            <div id="pricing-tiers-grid" class="grid grid-cols-1 md:grid-cols-3 gap-4">
              <div class="col-span-full py-4 text-center text-slate-400 text-xs">جاري تحميل الفئات...</div>
            </div>
          </div>

          <!-- Encrypted Vault Stock & Recent Vouchers -->
          <div class="bg-white rounded-3xl border border-slate-200/80 shadow-sm overflow-hidden p-4 space-y-3">
            <div class="flex items-center justify-between">
              <h3 class="text-sm font-black text-slate-800">مخزون الخزنة المشفرة (آخر 100 بطاقة)</h3>
              <button onclick="loadDigitalCards()" class="px-3 py-1.5 bg-slate-50 hover:bg-slate-100 border border-slate-200 text-slate-700 rounded-xl text-xs font-bold">تحديث المخزون</button>
            </div>
            <div class="overflow-x-auto">
              <table class="w-full text-right border-collapse text-xs">
                <thead>
                  <tr class="bg-slate-50/80 border-b border-slate-200 text-slate-500 font-bold">
                    <th class="py-3 px-3">معرف البطاقة</th>
                    <th class="py-3 px-3">الشركة</th>
                    <th class="py-3 px-3">السيريال</th>
                    <th class="py-3 px-3">التكلفة / البيع</th>
                    <th class="py-3 px-3">الحالة</th>
                    <th class="py-3 px-3">التاريخ</th>
                  </tr>
                </thead>
                <tbody id="vouchers-table-body" class="divide-y divide-slate-100 font-medium">
                  <tr><td colspan="6" class="py-8 text-center text-slate-400">جاري تحميل مخزون الخزنة...</td></tr>
                </tbody>
              </table>
            </div>
          </div>
        </section>
`
}
