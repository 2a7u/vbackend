package main

// iosToggle renders a sleek iOS-style animated toggle switch bound to element id.
func iosToggle(id string) string {
	return `<label class="relative inline-flex items-center cursor-pointer flex-shrink-0">
                  <input type="checkbox" id="` + id + `" class="sr-only peer">
                  <div class="w-11 h-6 bg-slate-200 rounded-full peer peer-focus:ring-4 peer-focus:ring-[#E8F1F8] peer-checked:bg-[#031A31] transition-colors after:content-[''] after:absolute after:top-0.5 after:right-0.5 after:bg-white after:rounded-full after:h-5 after:w-5 after:shadow-sm after:transition-transform peer-checked:after:-translate-x-5"></div>
                </label>`
}

func GetTabsEnterprise() string {
	return `        <!-- ========================================================================= -->
        <!-- TAB 6: SUPPORT TICKETS & IN-APP ANNOUNCEMENTS                             -->
        <!-- ========================================================================= -->
        <section id="tab-content-support" class="tab-pane hidden space-y-6">
          <div class="flex flex-col sm:flex-row sm:items-center justify-between gap-4">
            <div>
              <h2 class="text-xl font-black text-[#0F172A]">الدعم والتنبيهات</h2>
              <p class="text-xs text-[#475569] mt-0.5">الرد على تذاكر الدعم الفني وإرسال الإعلانات والتعميمات داخل التطبيق</p>
            </div>
            <button onclick="openAddAnnouncementModal()" class="px-4 py-2 bg-[#D62935] hover:bg-[#AA1E28] text-white rounded-xl font-bold text-xs shadow-md shadow-[#D62935]/20 flex items-center gap-2 transition active:scale-[0.99]">
              ` + LucideIcon("megaphone", "w-[18px] h-[18px]") + `<span>إرسال تنبيه جديد</span>
            </button>
          </div>

          <div class="bg-white rounded-3xl border border-slate-200/80 shadow-sm overflow-hidden p-4 space-y-3">
            <div class="flex items-center justify-between">
              <h3 class="text-sm font-black text-[#0F172A] flex items-center gap-2">
                <span class="text-[#031A31]">` + LucideIcon("life-buoy", "w-[18px] h-[18px]") + `</span><span>تذاكر الدعم الفني من المشتركين</span>
              </h3>
              <button onclick="loadSupportData()" class="px-3 py-1.5 bg-slate-50 hover:bg-[#E8F1F8]/40 border border-slate-200 text-[#0F172A] rounded-xl text-xs font-bold transition">تحديث</button>
            </div>
            <div class="overflow-x-auto">
              <table class="w-full text-right border-collapse text-xs">
                <thead>
                  <tr class="bg-slate-50/80 border-b border-slate-200 text-[#475569] font-bold">
                    <th class="py-3 px-3">#</th>
                    <th class="py-3 px-3">المتجر / البريد</th>
                    <th class="py-3 px-3">الموضوع والرسالة</th>
                    <th class="py-3 px-3">الأولوية / الحالة</th>
                    <th class="py-3 px-3">الرد الإداري</th>
                    <th class="py-3 px-3">التوقيت</th>
                    <th class="py-3 px-3 text-center">إجراء</th>
                  </tr>
                </thead>
                <tbody id="tickets-table-body" class="divide-y divide-slate-100 font-medium">
                  <tr><td colspan="7" class="py-8 text-center text-slate-400">جاري تحميل التذاكر...</td></tr>
                </tbody>
              </table>
            </div>
          </div>

          <div class="bg-white rounded-3xl border border-slate-200/80 shadow-sm overflow-hidden p-4 space-y-3">
            <h3 class="text-sm font-black text-[#0F172A] flex items-center gap-2">
              <span class="text-[#072B4F]">` + LucideIcon("radio", "w-[18px] h-[18px]") + `</span><span>الإعلانات النشطة داخل التطبيق</span>
            </h3>
            <div class="overflow-x-auto">
              <table class="w-full text-right border-collapse text-xs">
                <thead>
                  <tr class="bg-slate-50/80 border-b border-slate-200 text-[#475569] font-bold">
                    <th class="py-3 px-3">العنوان</th>
                    <th class="py-3 px-3">المحتوى</th>
                    <th class="py-3 px-3">الجمهور</th>
                    <th class="py-3 px-3">الحالة</th>
                    <th class="py-3 px-3">التاريخ</th>
                    <th class="py-3 px-3 text-center">حذف</th>
                  </tr>
                </thead>
                <tbody id="announcements-table-body" class="divide-y divide-slate-100 font-medium">
                  <tr><td colspan="6" class="py-8 text-center text-slate-400">جاري تحميل الإعلانات...</td></tr>
                </tbody>
              </table>
            </div>
          </div>
        </section>

        <!-- ========================================================================= -->
        <!-- TAB 7: PLATFORM SETTINGS, AUDIT LOGS, FULL BACKUP & RESET                 -->
        <!-- ========================================================================= -->
        <section id="tab-content-appconfig" class="tab-pane hidden space-y-6">
          <div class="flex flex-col sm:flex-row sm:items-center justify-between gap-4">
            <div>
              <h2 class="text-xl font-black text-[#0F172A]">إعدادات المنصة والرقابة</h2>
              <p class="text-xs text-[#475569] mt-0.5">الصيانة، التحديث الإجباري، خصائص النظام، سجل التدقيق والدخول، النسخ الاحتياطي، وتصفير البيانات</p>
            </div>
            <button onclick="downloadSecureBackup()" class="px-4 py-2 bg-[#031A31] hover:bg-[#072B4F] text-white rounded-xl font-bold text-xs shadow-md shadow-[#031A31]/20 flex items-center gap-2 transition">
              ` + LucideIcon("download", "w-[18px] h-[18px]") + `<span>تحميل نسخة احتياطية شاملة</span>
            </button>
          </div>

          <div class="grid grid-cols-1 md:grid-cols-2 gap-6">
            <!-- Maintenance Mode -->
            <div class="bg-white p-5 rounded-3xl border border-slate-200/80 shadow-sm space-y-4">
              <div class="flex items-center justify-between gap-3">
                <div class="flex items-center gap-3">
                  <div class="w-9 h-9 rounded-xl bg-[#8BB9D9]/25 text-[#D97706] flex items-center justify-center flex-shrink-0">` + LucideIcon("power", "w-[18px] h-[18px]") + `</div>
                  <div>
                    <h3 class="text-sm font-black text-[#0F172A]">وضع الصيانة</h3>
                    <p class="text-[11px] text-[#475569]">تعطيل وصول المشتركين مؤقتاً مع استثناء الإدارة</p>
                  </div>
                </div>
                ` + iosToggle("cfg-maintenance-toggle") + `
              </div>
              <div>
                <label class="text-[11px] font-bold text-[#475569] block mb-1.5">رسالة الصيانة المعروضة بالتطبيق:</label>
                <input type="text" id="cfg-maintenance-msg" placeholder="نجري حالياً تحديثاً مجدولاً لتحسين الخدمة..." class="w-full px-3.5 py-2.5 bg-slate-50 border border-slate-200 rounded-xl text-xs font-medium text-[#0F172A] outline-none focus:border-[#031A31] focus:ring-2 focus:ring-[#E8F1F8]">
              </div>
              <button onclick="saveMaintenanceConfig()" class="w-full py-2.5 bg-[#031A31] hover:bg-[#072B4F] text-white rounded-xl font-bold text-xs shadow-sm transition">حفظ وضع الصيانة</button>
            </div>

            <!-- التحديث الإجباري -->
            <div class="bg-white p-5 rounded-3xl border border-slate-200/80 shadow-sm space-y-4">
              <div class="flex items-center justify-between gap-3">
                <div class="flex items-center gap-3">
                  <div class="w-9 h-9 rounded-xl bg-[#E8F1F8]/60 text-[#072B4F] flex items-center justify-center flex-shrink-0">` + LucideIcon("upload-cloud", "w-[18px] h-[18px]") + `</div>
                  <div>
                    <h3 class="text-sm font-black text-[#0F172A]">التحديث الإجباري</h3>
                    <p class="text-[11px] text-[#475569]">إلزام النسخ القديمة من التطبيق بالتحديث</p>
                  </div>
                </div>
                ` + iosToggle("cfg-force-update-toggle") + `
              </div>
              <div class="grid grid-cols-1 sm:grid-cols-2 gap-3">
                <div>
                  <label class="text-[11px] font-bold text-[#475569] block mb-1.5">الحد الأدنى للإصدار:</label>
                  <input type="text" id="cfg-min-version" dir="ltr" style="text-align:left" placeholder="1.1.0" class="w-full px-3.5 py-2.5 bg-slate-50 border border-slate-200 rounded-xl text-xs font-bold text-[#0F172A] outline-none focus:border-[#031A31] focus:ring-2 focus:ring-[#E8F1F8]">
                </div>
                <div>
                  <label class="text-[11px] font-bold text-[#475569] block mb-1.5">رابط التحميل المباشر:</label>
                  <input type="url" id="cfg-update-url" dir="ltr" style="text-align:left" placeholder="https://v.urukiq.com/download" class="w-full px-3.5 py-2.5 bg-slate-50 border border-slate-200 rounded-xl text-xs font-medium text-[#0F172A] outline-none focus:border-[#031A31] focus:ring-2 focus:ring-[#E8F1F8]">
                </div>
              </div>
              <button onclick="saveForceUpdateConfig()" class="w-full py-2.5 bg-[#031A31] hover:bg-[#072B4F] text-white rounded-xl font-bold text-xs shadow-sm transition">حفظ التحديث الإجباري</button>
            </div>

            <!-- خصائص النظام -->
            <div class="bg-white p-5 rounded-3xl border border-slate-200/80 shadow-sm space-y-4 md:col-span-2">
              <div class="flex flex-wrap items-center justify-between gap-3">
                <h3 class="text-sm font-black text-[#0F172A] flex items-center gap-2">
                  <span class="text-[#031A31]">` + LucideIcon("toggle-right", "w-5 h-5") + `</span><span>خصائص النظام</span>
                </h3>
                <button onclick="saveFeatureFlagsConfig()" class="px-5 py-2 bg-[#031A31] hover:bg-[#072B4F] text-white rounded-xl font-bold text-xs shadow-sm transition">حفظ الخصائص</button>
              </div>
              <div class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-4 gap-3 text-xs font-bold text-[#0F172A]">
                <div class="flex items-center justify-between gap-3 p-3.5 bg-slate-50 rounded-2xl border border-slate-200/80">
                  <span>بوابة زين كاش</span>
                  ` + iosToggle("ff-zaincash") + `
                </div>
                <div class="flex items-center justify-between gap-3 p-3.5 bg-slate-50 rounded-2xl border border-slate-200/80">
                  <span>بيع البطاقات</span>
                  ` + iosToggle("ff-vouchers") + `
                </div>
                <div class="flex items-center justify-between gap-3 p-3.5 bg-slate-50 rounded-2xl border border-slate-200/80">
                  <span>التجربة المجانية</span>
                  ` + iosToggle("ff-trial") + `
                </div>
                <div class="flex items-center justify-between gap-3 p-3.5 bg-slate-50 rounded-2xl border border-slate-200/80">
                  <span>الديون والآجل</span>
                  ` + iosToggle("ff-debts") + `
                </div>
              </div>
            </div>

            <!-- Audit Trail -->
            <div class="bg-white p-5 rounded-3xl border border-slate-200/80 shadow-sm space-y-3 md:col-span-2">
              <div class="flex items-center justify-between">
                <h3 class="text-sm font-black text-[#0F172A] flex items-center gap-2">
                  <span class="text-[#031A31]">` + LucideIcon("history", "w-[18px] h-[18px]") + `</span><span>سجل التدقيق والرقابة</span>
                </h3>
                <button onclick="loadAuditLogs()" class="px-3 py-1.5 bg-slate-50 hover:bg-[#E8F1F8]/40 border border-slate-200 text-[#0F172A] rounded-xl font-bold text-xs transition">تحديث السجل</button>
              </div>
              <div class="overflow-x-auto max-h-80">
                <table class="w-full text-right border-collapse text-xs">
                  <thead>
                    <tr class="bg-slate-50/80 border-b border-slate-200 text-[#475569] font-bold">
                      <th class="py-2.5 px-3">#</th>
                      <th class="py-2.5 px-3">المنفذ</th>
                      <th class="py-2.5 px-3">الإجراء</th>
                      <th class="py-2.5 px-3">الهدف</th>
                      <th class="py-2.5 px-3">التفاصيل</th>
                      <th class="py-2.5 px-3">التوقيت</th>
                      <th class="py-2.5 px-3 text-center">إجراء عكسي</th>
                    </tr>
                  </thead>
                  <tbody id="audit-table-body" class="divide-y divide-slate-100 font-medium">
                    <tr><td colspan="7" class="py-6 text-center text-slate-400">جاري تحميل سجل التدقيق...</td></tr>
                  </tbody>
                </table>
              </div>
            </div>

            <!-- Login History -->
            <div class="bg-white p-5 rounded-3xl border border-slate-200/80 shadow-sm space-y-3 md:col-span-2">
              <div class="flex items-center justify-between">
                <h3 class="text-sm font-black text-[#0F172A] flex items-center gap-2">
                  <span class="text-[#D62935]">` + LucideIcon("shield-alert", "w-[18px] h-[18px]") + `</span><span>سجل محاولات الدخول</span>
                </h3>
                <button onclick="loadLoginHistory()" class="px-3 py-1.5 bg-slate-50 hover:bg-[#E8F1F8]/40 border border-slate-200 text-[#0F172A] rounded-xl font-bold text-xs transition">تحديث</button>
              </div>
              <div class="overflow-x-auto max-h-64">
                <table class="w-full text-right border-collapse text-xs">
                  <thead>
                    <tr class="bg-slate-50/80 border-b border-slate-200 text-[#475569] font-bold">
                      <th class="py-2.5 px-3">#</th>
                      <th class="py-2.5 px-3">البريد الإلكتروني</th>
                      <th class="py-2.5 px-3">الحالة</th>
                      <th class="py-2.5 px-3">عنوان الاتصال</th>
                      <th class="py-2.5 px-3">التوقيت (بغداد)</th>
                    </tr>
                  </thead>
                  <tbody id="login-history-table-body" class="divide-y divide-slate-100 font-medium">
                    <tr><td colspan="5" class="py-6 text-center text-slate-400">جاري تحميل سجل الدخول...</td></tr>
                  </tbody>
                </table>
              </div>
            </div>

            <!-- Platform Reset -->
            <div class="bg-rose-50/70 p-5 rounded-3xl border border-rose-200 shadow-sm space-y-3 md:col-span-2">
              <div class="flex flex-col sm:flex-row sm:items-center justify-between gap-4">
                <div class="flex items-start gap-3">
                  <div class="w-10 h-10 rounded-2xl bg-rose-100 text-[#EF4444] flex items-center justify-center flex-shrink-0">
                    ` + LucideIcon("alert-triangle", "w-5 h-5") + `
                  </div>
                  <div>
                    <h3 class="text-sm font-black text-rose-800">تصفير بيانات المنصة</h3>
                    <p class="text-xs text-rose-600/90 mt-0.5">حذف جميع المشتركين التجريبيين والسجلات المالية والبطاقات والأكواد والعودة إلى الصفر مع الحفاظ على حساب المدير العام والباقات الافتراضية.</p>
                  </div>
                </div>
                <button onclick="triggerFactoryReset()" class="px-5 py-2.5 bg-[#EF4444] hover:bg-rose-600 text-white rounded-2xl font-black text-xs shadow-sm transition flex items-center justify-center gap-2 flex-shrink-0">
                  ` + LucideIcon("rotate-ccw", "w-4 h-4") + `
                  <span>تصفير المنصة</span>
                </button>
              </div>
            </div>
          </div>
        </section>
`
}
