package main

func GetTabsEnterprise() string {
	return `        <!-- ========================================================================= -->
        <!-- TAB 6: SUPPORT TICKETS & IN-APP ANNOUNCEMENTS                             -->
        <!-- ========================================================================= -->
        <section id="tab-content-support" class="tab-pane hidden space-y-6">
          <div class="flex flex-col sm:flex-row sm:items-center justify-between gap-4">
            <div>
              <h2 class="text-xl font-black text-slate-800">الدعم والتنبيهات</h2>
              <p class="text-xs text-slate-500 mt-0.5">الرد على تذاكر الدعم الفني وإرسال الإعلانات والتعميمات داخل تطبيق الموبايل</p>
            </div>
            <button onclick="openAddAnnouncementModal()" class="px-4 py-2 bg-brand hover:bg-brand-dark text-white rounded-xl font-bold text-xs shadow-md shadow-brand/20 flex items-center gap-2 transition active:scale-[0.99]">
              <i class="fa-solid fa-bullhorn"></i><span>إرسال تنبيه / إعلان جديد</span>
            </button>
          </div>

          <!-- Support Tickets Table -->
          <div class="bg-white rounded-3xl border border-slate-200/80 shadow-sm overflow-hidden p-4 space-y-3">
            <div class="flex items-center justify-between">
              <h3 class="text-sm font-black text-slate-800 flex items-center gap-2">
                <i class="fa-solid fa-headset text-brand"></i><span>تذاكر الدعم الفني من المشتركين</span>
              </h3>
              <button onclick="loadSupportData()" class="px-3 py-1.5 bg-slate-50 hover:bg-slate-100 border border-slate-200 text-slate-700 rounded-xl text-xs font-bold">تحديث</button>
            </div>
            <div class="overflow-x-auto">
              <table class="w-full text-right border-collapse text-xs">
                <thead>
                  <tr class="bg-slate-50/80 border-b border-slate-200 text-slate-500 font-bold">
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

          <!-- Broadcast Announcements List -->
          <div class="bg-white rounded-3xl border border-slate-200/80 shadow-sm overflow-hidden p-4 space-y-3">
            <h3 class="text-sm font-black text-slate-800 flex items-center gap-2">
              <i class="fa-solid fa-tower-broadcast text-[#1FA396]"></i><span>الإعلانات النشطة داخل التطبيق</span>
            </h3>
            <div class="overflow-x-auto">
              <table class="w-full text-right border-collapse text-xs">
                <thead>
                  <tr class="bg-slate-50/80 border-b border-slate-200 text-slate-500 font-bold">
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
        <!-- TAB 7: PLATFORM SETTINGS, AUDIT LOGS, FULL BACKUP & FACTORY RESET         -->
        <!-- ========================================================================= -->
        <section id="tab-content-appconfig" class="tab-pane hidden space-y-6">
          <div class="flex flex-col sm:flex-row sm:items-center justify-between gap-4">
            <div>
              <h2 class="text-xl font-black text-slate-800">إعدادات المنصة والرقابة</h2>
              <p class="text-xs text-slate-500 mt-0.5">الصيانة، التحديث الإجباري، الخدمات، سجل التدقيق والدخول، النسخ الاحتياطي الشامل، وإعادة الضبط</p>
            </div>
            <button onclick="downloadSecureBackup()" class="px-4 py-2 bg-[#2EC4B6] hover:bg-[#1FA396] text-white rounded-xl font-bold text-xs shadow-md shadow-[#2EC4B6]/20 flex items-center gap-2 transition">
              <i class="fa-solid fa-download"></i><span>تحميل نسخة احتياطية شاملة (JSON)</span>
            </button>
          </div>

          <div class="grid grid-cols-1 md:grid-cols-2 gap-6">
            <!-- Maintenance Mode -->
            <div class="bg-white p-5 rounded-3xl border border-slate-200/80 shadow-sm space-y-4">
              <div class="flex items-center justify-between">
                <div class="flex items-center gap-2">
                  <div class="w-8 h-8 rounded-xl bg-[#FFBF69]/20 text-[#D97706] flex items-center justify-center text-sm font-black"><i class="fa-solid fa-power-off"></i></div>
                  <div>
                    <h3 class="text-sm font-black text-slate-800">وضع الصيانة (Kill-Switch)</h3>
                    <p class="text-[11px] text-slate-400">تعطيل وصول المشتركين فورياً مع استثناء الإدارة</p>
                  </div>
                </div>
                <input type="checkbox" id="cfg-maintenance-toggle" class="w-5 h-5 accent-brand cursor-pointer">
              </div>
              <div>
                <label class="text-[11px] font-bold text-slate-500 block mb-1">رسالة الصيانة المعروضة بالتطبيق:</label>
                <input type="text" id="cfg-maintenance-msg" class="w-full px-3 py-2 bg-slate-50 border border-slate-200 rounded-xl text-xs font-medium outline-none focus:border-brand">
              </div>
              <button onclick="saveMaintenanceConfig()" class="w-full py-2 bg-brand hover:bg-brand-dark text-white rounded-xl font-bold text-xs shadow-sm transition">حفظ الصيانة</button>
            </div>

            <!-- Force Update -->
            <div class="bg-white p-5 rounded-3xl border border-slate-200/80 shadow-sm space-y-4">
              <div class="flex items-center justify-between">
                <div class="flex items-center gap-2">
                  <div class="w-8 h-8 rounded-xl bg-[#CBF3F0]/60 text-brand flex items-center justify-center text-sm font-black"><i class="fa-solid fa-cloud-arrow-up"></i></div>
                  <div>
                    <h3 class="text-sm font-black text-slate-800">إجبار التحديث (Force Update)</h3>
                    <p class="text-[11px] text-slate-400">تحديث النسخ القديمة من التطبيق</p>
                  </div>
                </div>
                <input type="checkbox" id="cfg-force-update-toggle" class="w-5 h-5 accent-brand cursor-pointer">
              </div>
              <div class="grid grid-cols-2 gap-2">
                <div>
                  <label class="text-[11px] font-bold text-slate-500 block mb-1">الحد الأدنى للإصدار:</label>
                  <input type="text" id="cfg-min-version" placeholder="1.0.0" class="w-full px-3 py-2 bg-slate-50 border border-slate-200 rounded-xl text-xs font-medium outline-none focus:border-brand">
                </div>
                <div>
                  <label class="text-[11px] font-bold text-slate-500 block mb-1">رابط التحميل المباشر:</label>
                  <input type="text" id="cfg-update-url" placeholder="https://..." class="w-full px-3 py-2 bg-slate-50 border border-slate-200 rounded-xl text-xs font-medium outline-none focus:border-brand">
                </div>
              </div>
              <button onclick="saveForceUpdateConfig()" class="w-full py-2 bg-brand hover:bg-brand-dark text-white rounded-xl font-bold text-xs shadow-sm transition">حفظ إعدادات التحديث</button>
            </div>

            <!-- Feature Flags -->
            <div class="bg-white p-5 rounded-3xl border border-slate-200/80 shadow-sm space-y-4 md:col-span-2">
              <h3 class="text-sm font-black text-slate-800 flex items-center gap-2">
                <i class="fa-solid fa-toggle-on text-brand"></i><span>تفعيل وتعطيل الخدمات (Feature Flags)</span>
              </h3>
              <div class="grid grid-cols-2 sm:grid-cols-4 gap-4 text-xs font-bold text-slate-700">
                <label class="flex items-center gap-2 p-3 bg-slate-50 rounded-xl border border-slate-200 cursor-pointer">
                  <input type="checkbox" id="ff-zaincash" class="accent-brand w-4 h-4"><span>بوابة زين كاش</span>
                </label>
                <label class="flex items-center gap-2 p-3 bg-slate-50 rounded-xl border border-slate-200 cursor-pointer">
                  <input type="checkbox" id="ff-vouchers" class="accent-brand w-4 h-4"><span>بيع البطاقات</span>
                </label>
                <label class="flex items-center gap-2 p-3 bg-slate-50 rounded-xl border border-slate-200 cursor-pointer">
                  <input type="checkbox" id="ff-trial" class="accent-brand w-4 h-4"><span>التجربة المجانية</span>
                </label>
                <label class="flex items-center gap-2 p-3 bg-slate-50 rounded-xl border border-slate-200 cursor-pointer">
                  <input type="checkbox" id="ff-debts" class="accent-brand w-4 h-4"><span>الديون والآجل</span>
                </label>
              </div>
              <button onclick="saveFeatureFlagsConfig()" class="px-5 py-2 bg-brand hover:bg-brand-dark text-white rounded-xl font-bold text-xs shadow-sm transition">حفظ إعدادات الخدمات</button>
            </div>

            <!-- Audit Trail -->
            <div class="bg-white p-5 rounded-3xl border border-slate-200/80 shadow-sm space-y-3 md:col-span-2">
              <div class="flex items-center justify-between">
                <h3 class="text-sm font-black text-slate-800 flex items-center gap-2">
                  <i class="fa-solid fa-clock-rotate-left text-brand"></i><span>سجل التدقيق الجنائي (Audit Trail)</span>
                </h3>
                <button onclick="loadAuditLogs()" class="px-3 py-1.5 bg-slate-50 hover:bg-slate-100 border border-slate-200 text-slate-700 rounded-xl font-bold text-xs transition">تحديث السجل</button>
              </div>
              <div class="overflow-x-auto max-h-80">
                <table class="w-full text-right border-collapse text-xs">
                  <thead>
                    <tr class="bg-slate-50/80 border-b border-slate-200 text-slate-500 font-bold">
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
                <h3 class="text-sm font-black text-slate-800 flex items-center gap-2">
                  <i class="fa-solid fa-shield-halved text-[#D97706]"></i><span>سجل محاولات الدخول (Login History)</span>
                </h3>
                <button onclick="loadLoginHistory()" class="px-3 py-1.5 bg-slate-50 hover:bg-slate-100 border border-slate-200 text-slate-700 rounded-xl font-bold text-xs transition">تحديث</button>
              </div>
              <div class="overflow-x-auto max-h-64">
                <table class="w-full text-right border-collapse text-xs">
                  <thead>
                    <tr class="bg-slate-50/80 border-b border-slate-200 text-slate-500 font-bold">
                      <th class="py-2.5 px-3">#</th>
                      <th class="py-2.5 px-3">البريد الإلكتروني</th>
                      <th class="py-2.5 px-3">الحالة</th>
                      <th class="py-2.5 px-3">IP</th>
                      <th class="py-2.5 px-3">التوقيت (بغداد)</th>
                    </tr>
                  </thead>
                  <tbody id="login-history-table-body" class="divide-y divide-slate-100 font-medium">
                    <tr><td colspan="5" class="py-6 text-center text-slate-400">جاري تحميل سجل الدخول...</td></tr>
                  </tbody>
                </table>
              </div>
            </div>

            <!-- Safe Factory Reset -->
            <div class="bg-rose-50/70 p-5 rounded-3xl border border-rose-200 shadow-sm space-y-3 md:col-span-2">
              <div class="flex flex-col sm:flex-row sm:items-center justify-between gap-4">
                <div class="flex items-start gap-3">
                  <div class="w-10 h-10 rounded-2xl bg-rose-100 text-rose-600 flex items-center justify-center text-base font-black flex-shrink-0">
                    <i class="fa-solid fa-triangle-exclamation"></i>
                  </div>
                  <div>
                    <h3 class="text-sm font-black text-rose-800">إعادة ضبط المصنع وتصفير البيانات (Factory Reset)</h3>
                    <p class="text-xs text-rose-600/90 mt-0.5">حذف جميع المشتركين التجريبيين والسجلات المالية والبطاقات والأكواد والعودة إلى الصفر مع الحفاظ على حساب المدير العام والباقات الافتراضية.</p>
                  </div>
                </div>
                <button onclick="triggerFactoryReset()" class="px-5 py-2.5 bg-rose-600 hover:bg-rose-700 text-white rounded-2xl font-black text-xs shadow-sm transition flex items-center justify-center gap-2 flex-shrink-0">
                  <i class="fa-solid fa-rotate-left"></i>
                  <span>تصفير المنصة إلى الصفر</span>
                </button>
              </div>
            </div>
          </div>
        </section>
`
}
