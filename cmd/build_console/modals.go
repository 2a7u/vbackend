package main

func GetModalsCore() string {
	return `  <!-- 1. ADD USER MODAL -->
  <div id="modal-add-user" class="fixed inset-0 z-50 flex items-center justify-center p-4 modal-backdrop hidden">
    <div class="w-full max-w-md bg-white rounded-3xl shadow-2xl border border-slate-100 p-6 space-y-4">
      <div class="flex items-center justify-between border-b border-slate-100 pb-3">
        <h3 class="text-sm font-black text-slate-800">إضافة مشترك جديد</h3>
        <button onclick="closeModal('modal-add-user')" aria-label="إغلاق" class="text-slate-400 hover:text-slate-600 transition">` + LucideIcon("x", "w-5 h-5") + `</button>
      </div>
      <form onsubmit="handleCreateUser(event)" class="space-y-3">
        <div>
          <label class="block text-xs font-bold text-slate-700 mb-1">الاسم الكامل</label>
          <input type="text" id="add-user-name" required class="w-full px-3 py-2 bg-slate-50 border border-slate-200 rounded-xl text-xs font-bold text-slate-800 outline-none focus:border-brand">
        </div>
        <div>
          <label class="block text-xs font-bold text-slate-700 mb-1">اسم المتجر / النقطة</label>
          <input type="text" id="add-user-store" required class="w-full px-3 py-2 bg-slate-50 border border-slate-200 rounded-xl text-xs font-bold text-slate-800 outline-none focus:border-brand">
        </div>
        <div>
          <label class="block text-xs font-bold text-slate-700 mb-1">البريد الإلكتروني</label>
          <input type="email" id="add-user-email" required dir="ltr" style="text-align:left" placeholder="name@example.com" class="w-full px-3 py-2 bg-slate-50 border border-slate-200 rounded-xl text-xs font-bold text-slate-800 outline-none focus:border-brand">
        </div>
        <div class="grid grid-cols-2 gap-3">
          <div>
            <label class="block text-xs font-bold text-slate-700 mb-1">رقم الهاتف</label>
            <input type="tel" id="add-user-phone" required dir="ltr" style="text-align:left" placeholder="+9647XXXXXXXXX" class="w-full px-3 py-2 bg-slate-50 border border-slate-200 rounded-xl text-xs font-bold text-slate-800 outline-none focus:border-brand">
          </div>
          <div>
            <label class="block text-xs font-bold text-slate-700 mb-1">الدور</label>
            <select id="add-user-role" class="w-full px-3 py-2 bg-slate-50 border border-slate-200 rounded-xl text-xs font-bold text-slate-800 outline-none focus:border-brand">
              <option value="subscriber">مشترك</option>
              <option value="admin">مدير</option>
            </select>
          </div>
        </div>
        <div>
          <label class="block text-xs font-bold text-slate-700 mb-1">كلمة المرور المؤقتة (6 أحرف فأكثر)</label>
          <input type="password" id="add-user-password" required minlength="6" dir="ltr" style="text-align:left" class="w-full px-3 py-2 bg-slate-50 border border-slate-200 rounded-xl text-xs font-bold text-slate-800 outline-none focus:border-brand">
        </div>
        <div class="flex items-center justify-end gap-2 pt-2 border-t border-slate-100">
          <button type="button" onclick="closeModal('modal-add-user')" class="px-4 py-2 bg-slate-100 hover:bg-slate-200 text-slate-600 rounded-xl text-xs font-bold">إلغاء</button>
          <button type="submit" class="px-5 py-2 bg-brand hover:bg-brand-dark text-white rounded-xl text-xs font-bold shadow-sm transition">حفظ وإضافة</button>
        </div>
      </form>
    </div>
  </div>

  <!-- 2. EDIT USER MODAL -->
  <div id="modal-edit-user" class="fixed inset-0 z-50 flex items-center justify-center p-4 modal-backdrop hidden">
    <div class="w-full max-w-md bg-white rounded-3xl shadow-2xl border border-slate-100 p-6 space-y-4">
      <div class="flex items-center justify-between border-b border-slate-100 pb-3">
        <h3 class="text-sm font-black text-slate-800">تعديل بيانات المشترك</h3>
        <button onclick="closeModal('modal-edit-user')" aria-label="إغلاق" class="text-slate-400 hover:text-slate-600 transition">` + LucideIcon("x", "w-5 h-5") + `</button>
      </div>
      <form onsubmit="handleUpdateUser(event)" class="space-y-3">
        <input type="hidden" id="edit-user-id">
        <div>
          <label class="block text-xs font-bold text-slate-700 mb-1">الاسم الكامل</label>
          <input type="text" id="edit-user-name" required class="w-full px-3 py-2 bg-slate-50 border border-slate-200 rounded-xl text-xs font-bold text-slate-800 outline-none focus:border-brand">
        </div>
        <div>
          <label class="block text-xs font-bold text-slate-700 mb-1">اسم المتجر</label>
          <input type="text" id="edit-user-store" required class="w-full px-3 py-2 bg-slate-50 border border-slate-200 rounded-xl text-xs font-bold text-slate-800 outline-none focus:border-brand">
        </div>
        <div class="grid grid-cols-2 gap-3">
          <div>
            <label class="block text-xs font-bold text-slate-700 mb-1">رقم الهاتف</label>
            <input type="tel" id="edit-user-phone" dir="ltr" style="text-align:left" placeholder="+9647XXXXXXXXX" class="w-full px-3 py-2 bg-slate-50 border border-slate-200 rounded-xl text-xs font-bold text-slate-800 outline-none focus:border-brand">
          </div>
          <div>
            <label class="block text-xs font-bold text-slate-700 mb-1">الدور</label>
            <select id="edit-user-role" class="w-full px-3 py-2 bg-slate-50 border border-slate-200 rounded-xl text-xs font-bold text-slate-800 outline-none focus:border-brand">
              <option value="subscriber">مشترك</option>
              <option value="admin">مدير</option>
            </select>
          </div>
        </div>
        <div class="flex items-center justify-end gap-2 pt-2 border-t border-slate-100">
          <button type="button" onclick="closeModal('modal-edit-user')" class="px-4 py-2 bg-slate-100 hover:bg-slate-200 text-slate-600 rounded-xl text-xs font-bold">إلغاء</button>
          <button type="submit" class="px-5 py-2 bg-brand hover:bg-brand-dark text-white rounded-xl text-xs font-bold shadow-sm transition">حفظ التعديلات</button>
        </div>
      </form>
    </div>
  </div>

  <!-- 3. WALLET ADJUST MODAL -->
  <div id="modal-wallet-adjust" class="fixed inset-0 z-50 flex items-center justify-center p-4 modal-backdrop hidden">
    <div class="w-full max-w-md bg-white rounded-3xl shadow-2xl border border-slate-100 p-6 space-y-4">
      <div class="flex items-center justify-between border-b border-slate-100 pb-3">
        <h3 class="text-sm font-black text-slate-800">تعديل رصيد المحفظة</h3>
        <button onclick="closeModal('modal-wallet-adjust')" aria-label="إغلاق" class="text-slate-400 hover:text-slate-600 transition">` + LucideIcon("x", "w-5 h-5") + `</button>
      </div>
      <form onsubmit="handleWalletAdjustment(event)" class="space-y-3">
        <input type="hidden" id="wallet-adjust-user-id">
        <div id="wallet-adjust-user-select-wrap" class="hidden">
          <label class="block text-xs font-bold text-slate-700 mb-1">اختر المشترك</label>
          <select id="wallet-adjust-user-select" onchange="onWalletSelectUser(this.value)" class="w-full px-3 py-2 bg-slate-50 border border-slate-200 rounded-xl text-xs font-bold text-slate-800 outline-none focus:border-brand"></select>
        </div>
        <div class="p-3 bg-slate-50 rounded-2xl border border-slate-100">
          <span class="text-[10px] text-slate-400 block font-bold">المشترك المستهدف:</span>
          <span id="wallet-adjust-user-name" class="text-xs font-bold text-slate-800 block">...</span>
          <span id="wallet-adjust-current-balance" class="text-xs font-black text-[#1FA396] block mt-0.5">الرصيد الحالي: 0 د.ع</span>
        </div>
        <div class="grid grid-cols-2 gap-3">
          <div>
            <label class="block text-xs font-bold text-slate-700 mb-1">نوع الحركة</label>
            <select id="wallet-adjust-type" class="w-full px-3 py-2 bg-slate-50 border border-slate-200 rounded-xl text-xs font-bold text-slate-800 outline-none focus:border-brand">
              <option value="credit">إيداع / شحن (+)</option>
              <option value="debit">خصم / سحب (-)</option>
            </select>
          </div>
          <div>
            <label class="block text-xs font-bold text-slate-700 mb-1">المبلغ (د.ع)</label>
            <input type="number" id="wallet-adjust-amount" required min="250" placeholder="مثال: 50000" class="w-full px-3 py-2 bg-slate-50 border border-slate-200 rounded-xl text-xs font-black text-slate-800 outline-none focus:border-brand">
          </div>
        </div>
        <div>
          <label class="block text-xs font-bold text-slate-700 mb-1">السبب / ملاحظة التدقيق</label>
          <input type="text" id="wallet-adjust-notes" required placeholder="مثال: شحن رصيد نقدي مباشر" class="w-full px-3 py-2 bg-slate-50 border border-slate-200 rounded-xl text-xs font-bold text-slate-800 outline-none focus:border-brand">
        </div>
        <div class="flex items-center justify-end gap-2 pt-2 border-t border-slate-100">
          <button type="button" onclick="closeModal('modal-wallet-adjust')" class="px-4 py-2 bg-slate-100 hover:bg-slate-200 text-slate-600 rounded-xl text-xs font-bold">إلغاء</button>
          <button type="submit" class="px-5 py-2 bg-[#2EC4B6] hover:bg-[#1FA396] text-white rounded-xl text-xs font-bold shadow-sm transition">تنفيذ القيد المحاسبي</button>
        </div>
      </form>
    </div>
  </div>

  <!-- 4. MANAGE SUBSCRIPTION MODAL -->
  <div id="modal-manage-sub" class="fixed inset-0 z-50 flex items-center justify-center p-4 modal-backdrop hidden">
    <div class="w-full max-w-md bg-white rounded-3xl shadow-2xl border border-slate-100 p-6 space-y-4">
      <div class="flex items-center justify-between border-b border-slate-100 pb-3">
        <h3 class="text-sm font-black text-slate-800">إدارة اشتراك المشترك</h3>
        <button onclick="closeModal('modal-manage-sub')" aria-label="إغلاق" class="text-slate-400 hover:text-slate-600 transition">` + LucideIcon("x", "w-5 h-5") + `</button>
      </div>
      <form onsubmit="handleManageSubscription(event)" class="space-y-3">
        <input type="hidden" id="sub-mgr-user-id">
        <div class="p-3 bg-slate-50 rounded-2xl border border-slate-100">
          <span id="sub-mgr-user-name" class="text-xs font-bold text-slate-800 block">...</span>
          <span id="sub-mgr-current" class="text-[11px] font-bold text-brand block mt-0.5">...</span>
        </div>
        <div>
          <label class="block text-xs font-bold text-slate-700 mb-1">الإجراء</label>
          <select id="sub-mgr-action" onchange="toggleSubMgrFields()" class="w-full px-3 py-2 bg-slate-50 border border-slate-200 rounded-xl text-xs font-bold text-slate-800 outline-none focus:border-brand">
            <option value="set_plan">تفعيل / تغيير الباقة</option>
            <option value="add_days">إضافة أيام إضافية</option>
            <option value="sub_days">خصم أيام</option>
            <option value="cancel">إلغاء / إنهاء الاشتراك</option>
          </select>
        </div>
        <div class="grid grid-cols-2 gap-3" id="sub-mgr-fields-wrap">
          <div id="sub-mgr-plan-wrap">
            <label class="block text-xs font-bold text-slate-700 mb-1">الباقة</label>
            <select id="sub-mgr-plan" class="w-full px-3 py-2 bg-slate-50 border border-slate-200 rounded-xl text-xs font-bold text-slate-800 outline-none focus:border-brand">
              <option value="سوبر اقتصادي">سوبر اقتصادي</option>
              <option value="بلص">بلص</option>
              <option value="أعمال">أعمال</option>
              <option value="مشترك تجريبي">مشترك تجريبي</option>
            </select>
          </div>
          <div>
            <label class="block text-xs font-bold text-slate-700 mb-1">عدد الأيام</label>
            <input type="number" id="sub-mgr-days" min="1" value="30" class="w-full px-3 py-2 bg-slate-50 border border-slate-200 rounded-xl text-xs font-bold text-slate-800 outline-none focus:border-brand">
          </div>
        </div>
        <div>
          <label class="block text-xs font-bold text-slate-700 mb-1">ملاحظة</label>
          <input type="text" id="sub-mgr-note" placeholder="سبب التعديل" class="w-full px-3 py-2 bg-slate-50 border border-slate-200 rounded-xl text-xs font-bold text-slate-800 outline-none focus:border-brand">
        </div>
        <div class="flex items-center justify-end gap-2 pt-2 border-t border-slate-100">
          <button type="button" onclick="closeModal('modal-manage-sub')" class="px-4 py-2 bg-slate-100 hover:bg-slate-200 text-slate-600 rounded-xl text-xs font-bold">إلغاء</button>
          <button type="submit" class="px-5 py-2 bg-brand hover:bg-brand-dark text-white rounded-xl text-xs font-bold shadow-sm transition">تنفيذ</button>
        </div>
      </form>
    </div>
  </div>

  <!-- 5. GENERATE ACTIVATION CODES MODAL (FIXED) -->
  <div id="modal-generate-codes" class="fixed inset-0 z-50 flex items-center justify-center p-4 modal-backdrop hidden">
    <div class="w-full max-w-lg bg-white rounded-3xl shadow-2xl border border-slate-100 p-6 space-y-4 max-h-[90vh] overflow-y-auto">
      <div class="flex items-center justify-between border-b border-slate-100 pb-3">
        <h3 class="text-sm font-black text-slate-800 flex items-center gap-2">
          <span class="text-[#2EC4B6]">` + LucideIcon("sparkles", "w-4 h-4") + `</span>
          <span>توليد دفعة أكواد تفعيل جديدة</span>
        </h3>
        <button onclick="closeModal('modal-generate-codes')" aria-label="إغلاق" class="text-slate-400 hover:text-slate-600 transition">` + LucideIcon("x", "w-5 h-5") + `</button>
      </div>
      <form onsubmit="handleGenerateCodes(event)" class="space-y-3">
        <div>
          <label class="block text-xs font-bold text-slate-700 mb-1">اختر الباقة</label>
          <select id="gen-codes-plan" onchange="onSelectGenCodePlan(this.value)" class="w-full px-3 py-2 bg-slate-50 border border-slate-200 rounded-xl text-xs font-bold text-slate-800 outline-none focus:border-brand">
            <option value="سوبر اقتصادي">سوبر اقتصادي (30 يوم)</option>
            <option value="بلص">بلص (180 يوم)</option>
            <option value="أعمال">أعمال (365 يوم)</option>
          </select>
        </div>
        <div class="grid grid-cols-3 gap-3">
          <div>
            <label class="block text-xs font-bold text-slate-700 mb-1">المدة (أيام)</label>
            <input type="number" id="gen-codes-days" required min="1" value="30" class="w-full px-3 py-2 bg-slate-50 border border-slate-200 rounded-xl text-xs font-black text-slate-800 outline-none focus:border-brand">
          </div>
          <div>
            <label class="block text-xs font-bold text-slate-700 mb-1">السعر (د.ع)</label>
            <input type="number" id="gen-codes-price" required min="0" value="15000" class="w-full px-3 py-2 bg-slate-50 border border-slate-200 rounded-xl text-xs font-black text-slate-800 outline-none focus:border-brand">
          </div>
          <div>
            <label class="block text-xs font-bold text-slate-700 mb-1">العدد (1-50)</label>
            <input type="number" id="gen-codes-count" required min="1" max="50" value="5" class="w-full px-3 py-2 bg-slate-50 border border-slate-200 rounded-xl text-xs font-black text-brand outline-none focus:border-brand">
          </div>
        </div>
        <div class="flex items-center justify-end gap-2 pt-2 border-t border-slate-100">
          <button type="button" onclick="closeModal('modal-generate-codes')" class="px-4 py-2 bg-slate-100 hover:bg-slate-200 text-slate-600 rounded-xl text-xs font-bold">إغلاق</button>
          <button type="submit" id="btn-gen-codes-submit" class="px-5 py-2 bg-brand hover:bg-brand-dark text-white rounded-xl text-xs font-bold shadow-sm transition flex items-center gap-1.5">
            ` + LucideIcon("zap", "w-4 h-4") + `<span>توليد الأكواد الآن</span>
          </button>
        </div>
      </form>
      <div id="gen-codes-result-box" class="hidden p-4 bg-[#CBF3F0]/55 rounded-2xl border border-[#2EC4B6]/40 space-y-3">
        <div class="flex items-center justify-between">
          <span class="text-xs font-black text-slate-800">تم توليد الأكواد بنجاح:</span>
          <div class="flex items-center gap-1.5">
            <button type="button" onclick="copyGeneratedCodes()" class="px-2.5 py-1 bg-white border border-[#2EC4B6]/40 text-[#0F766E] hover:bg-[#CBF3F0] rounded-lg text-[11px] font-bold">نسخ الكل</button>
            <button type="button" onclick="shareGeneratedCodesWhatsApp()" class="px-2.5 py-1 bg-[#2EC4B6] hover:bg-[#1FA396] text-white rounded-lg text-[11px] font-bold flex items-center gap-1">` + LucideIcon("message-circle", "w-3.5 h-3.5") + `<span>واتساب</span></button>
            <button type="button" onclick="exportGeneratedCodesCSV()" class="px-2.5 py-1 bg-slate-800 hover:bg-slate-900 text-white rounded-lg text-[11px] font-bold">تصدير</button>
          </div>
        </div>
        <div id="gen-codes-list" class="space-y-1.5 max-h-48 overflow-y-auto font-mono text-xs"></div>
      </div>
    </div>
  </div>
`
}

func GetModalsFintech() string {
	return `  <!-- 6. ADD / EDIT DIGITAL CARD MODAL -->
  <div id="modal-add-card" class="fixed inset-0 z-50 flex items-center justify-center p-4 modal-backdrop hidden">
    <div class="w-full max-w-md bg-white rounded-3xl shadow-2xl border border-slate-100 p-6 space-y-4">
      <div class="flex items-center justify-between border-b border-slate-100 pb-3">
        <h3 id="card-modal-title" class="text-sm font-black text-slate-800">إضافة بطاقة رقمية</h3>
        <button onclick="closeModal('modal-add-card')" aria-label="إغلاق" class="text-slate-400 hover:text-slate-600 transition">` + LucideIcon("x", "w-5 h-5") + `</button>
      </div>
      <form onsubmit="handleSaveDigitalCard(event)" class="space-y-3">
        <input type="hidden" id="card-edit-id">
        <div>
          <label class="block text-xs font-bold text-slate-700 mb-1">اسم البطاقة (مثال: آسيا سيل 5,000)</label>
          <input type="text" id="card-name" required class="w-full px-3 py-2 bg-slate-50 border border-slate-200 rounded-xl text-xs font-bold text-slate-800 outline-none focus:border-brand">
        </div>
        <div class="grid grid-cols-2 gap-3">
          <div>
            <label class="block text-xs font-bold text-slate-700 mb-1">سعر الشراء / الكلفة (د.ع)</label>
            <input type="number" id="card-cost" required min="0" class="w-full px-3 py-2 bg-slate-50 border border-slate-200 rounded-xl text-xs font-bold text-slate-800 outline-none focus:border-brand">
          </div>
          <div>
            <label class="block text-xs font-bold text-slate-700 mb-1">سعر البيع الافتراضي (د.ع)</label>
            <input type="number" id="card-price" required min="0" class="w-full px-3 py-2 bg-slate-50 border border-slate-200 rounded-xl text-xs font-bold text-slate-800 outline-none focus:border-brand">
          </div>
        </div>
        <div>
          <label class="block text-xs font-bold text-slate-700 mb-1">الشركة / الفئة (مثال: Asiacell, Zain)</label>
          <input type="text" id="card-category" required placeholder="Asiacell" class="w-full px-3 py-2 bg-slate-50 border border-slate-200 rounded-xl text-xs font-bold text-slate-800 outline-none focus:border-brand">
        </div>
        <label class="flex items-center gap-2 text-xs font-bold text-slate-700 cursor-pointer pt-1">
          <input type="checkbox" id="card-active" checked class="w-4 h-4 accent-brand"><span>البطاقة مفعلة في التطبيق</span>
        </label>
        <div class="flex items-center justify-end gap-2 pt-2 border-t border-slate-100">
          <button type="button" onclick="closeModal('modal-add-card')" class="px-4 py-2 bg-slate-100 hover:bg-slate-200 text-slate-600 rounded-xl text-xs font-bold">إلغاء</button>
          <button type="submit" class="px-5 py-2 bg-brand hover:bg-brand-dark text-white rounded-xl text-xs font-bold shadow-sm transition">حفظ البطاقة</button>
        </div>
      </form>
    </div>
  </div>

  <!-- 7. UPLOAD ENCRYPTED VOUCHERS MODAL -->
  <div id="modal-upload-vouchers" class="fixed inset-0 z-50 flex items-center justify-center p-4 modal-backdrop hidden">
    <div class="w-full max-w-lg bg-white rounded-3xl shadow-2xl border border-slate-100 p-6 space-y-4">
      <div class="flex items-center justify-between border-b border-slate-100 pb-3">
        <h3 class="text-sm font-black text-slate-800 flex items-center gap-2">
          <span class="text-[#1FA396]">` + LucideIcon("lock", "w-4 h-4") + `</span>
          <span>رفع أكواد للخزنة المشفرة</span>
        </h3>
        <button onclick="closeModal('modal-upload-vouchers')" aria-label="إغلاق" class="text-slate-400 hover:text-slate-600 transition">` + LucideIcon("x", "w-5 h-5") + `</button>
      </div>
      <form onsubmit="handleUploadVouchers(event)" class="space-y-3">
        <div>
          <label class="block text-xs font-bold text-slate-700 mb-1">اختر بطاقة من الكتالوج (أو أدخل البيانات يدوياً)</label>
          <select id="upload-vouchers-card-select" onchange="onSelectUploadCard(this.value)" class="w-full px-3 py-2 bg-slate-50 border border-slate-200 rounded-xl text-xs font-bold text-slate-800 outline-none focus:border-brand"></select>
        </div>
        <div class="grid grid-cols-2 gap-3">
          <div>
            <label class="block text-xs font-bold text-slate-700 mb-1">معرف الشركة</label>
            <input type="text" id="upload-vouchers-brand" required dir="ltr" style="text-align:left" placeholder="asiacell" class="w-full px-3 py-2 bg-slate-50 border border-slate-200 rounded-xl text-xs font-bold text-slate-800 outline-none focus:border-brand">
          </div>
          <div>
            <label class="block text-xs font-bold text-slate-700 mb-1">معرف البطاقة</label>
            <input type="text" id="upload-vouchers-id" required dir="ltr" style="text-align:left" placeholder="asiacell_5000" class="w-full px-3 py-2 bg-slate-50 border border-slate-200 rounded-xl text-xs font-mono font-bold text-slate-800 outline-none focus:border-brand">
          </div>
        </div>
        <div class="grid grid-cols-2 gap-3">
          <div>
            <label class="block text-xs font-bold text-slate-700 mb-1">سعر التكلفة (د.ع)</label>
            <input type="number" id="upload-vouchers-cost" required min="0" class="w-full px-3 py-2 bg-slate-50 border border-slate-200 rounded-xl text-xs font-bold text-slate-800 outline-none focus:border-brand">
          </div>
          <div>
            <label class="block text-xs font-bold text-slate-700 mb-1">سعر البيع (د.ع)</label>
            <input type="number" id="upload-vouchers-price" required min="0" class="w-full px-3 py-2 bg-slate-50 border border-slate-200 rounded-xl text-xs font-bold text-slate-800 outline-none focus:border-brand">
          </div>
        </div>
        <div>
          <label class="block text-xs font-bold text-slate-700 mb-1">الأكواد (سطر لكل كود — الرقم السري أو الرقم السري,التسلسلي)</label>
          <textarea id="upload-vouchers-pins" rows="5" required dir="ltr" style="text-align:left" placeholder="12345678901234&#10;98765432109876,SN0002" class="w-full px-3 py-2 bg-slate-50 border border-slate-200 rounded-xl text-xs font-mono font-bold text-slate-800 outline-none focus:border-brand"></textarea>
        </div>
        <div class="flex items-center justify-end gap-2 pt-2 border-t border-slate-100">
          <button type="button" onclick="closeModal('modal-upload-vouchers')" class="px-4 py-2 bg-slate-100 hover:bg-slate-200 text-slate-600 rounded-xl text-xs font-bold">إلغاء</button>
          <button type="submit" id="btn-upload-vouchers" class="px-5 py-2 bg-[#2EC4B6] hover:bg-[#1FA396] text-white rounded-xl text-xs font-bold shadow-sm transition">تشفير ورفع للخزنة</button>
        </div>
      </form>
    </div>
  </div>

  <!-- 8. SET TIER PRICE MODAL -->
  <div id="modal-set-tier-price" class="fixed inset-0 z-50 flex items-center justify-center p-4 modal-backdrop hidden">
    <div class="w-full max-w-md bg-white rounded-3xl shadow-2xl border border-slate-100 p-6 space-y-4">
      <div class="flex items-center justify-between border-b border-slate-100 pb-3">
        <h3 class="text-sm font-black text-slate-800">تسعير الفئات الخاصة</h3>
        <button onclick="closeModal('modal-set-tier-price')" aria-label="إغلاق" class="text-slate-400 hover:text-slate-600 transition">` + LucideIcon("x", "w-5 h-5") + `</button>
      </div>
      <form onsubmit="handleSaveTierPrice(event)" class="space-y-3">
        <div>
          <label class="block text-xs font-bold text-slate-700 mb-1">الفئة المستهدفة</label>
          <select id="tier-price-tier-select" class="w-full px-3 py-2 bg-slate-50 border border-slate-200 rounded-xl text-xs font-bold text-slate-800 outline-none focus:border-brand"></select>
        </div>
        <div>
          <label class="block text-xs font-bold text-slate-700 mb-1">رمز المنتج</label>
          <input type="text" id="tier-price-product-id" required dir="ltr" style="text-align:left" placeholder="asiacell_5000" class="w-full px-3 py-2 bg-slate-50 border border-slate-200 rounded-xl text-xs font-bold text-slate-800 outline-none focus:border-brand">
        </div>
        <div>
          <label class="block text-xs font-bold text-slate-700 mb-1">السعر المعتمد لهذه الفئة (د.ع)</label>
          <input type="number" id="tier-price-amount" required min="100" class="w-full px-3 py-2 bg-slate-50 border border-slate-200 rounded-xl text-xs font-black text-slate-800 outline-none focus:border-brand">
        </div>
        <div class="flex items-center justify-end gap-2 pt-2 border-t border-slate-100">
          <button type="button" onclick="closeModal('modal-set-tier-price')" class="px-4 py-2 bg-slate-100 hover:bg-slate-200 text-slate-600 rounded-xl text-xs font-bold">إلغاء</button>
          <button type="submit" class="px-5 py-2 bg-brand hover:bg-brand-dark text-white rounded-xl text-xs font-bold shadow-sm transition">حفظ السعر</button>
        </div>
      </form>
    </div>
  </div>

  <!-- 9. SET CREDIT LIMIT MODAL -->
  <div id="modal-set-credit-limit" class="fixed inset-0 z-50 flex items-center justify-center p-4 modal-backdrop hidden">
    <div class="w-full max-w-md bg-white rounded-3xl shadow-2xl border border-slate-100 p-6 space-y-4">
      <div class="flex items-center justify-between border-b border-slate-100 pb-3">
        <h3 class="text-sm font-black text-slate-800">تعديل سقف الائتمان</h3>
        <button onclick="closeModal('modal-set-credit-limit')" aria-label="إغلاق" class="text-slate-400 hover:text-slate-600 transition">` + LucideIcon("x", "w-5 h-5") + `</button>
      </div>
      <form onsubmit="handleSaveCreditLimit(event)" class="space-y-3">
        <div>
          <label class="block text-xs font-bold text-slate-700 mb-1">الوكيل / المشترك</label>
          <select id="credit-limit-user-select" class="w-full px-3 py-2 bg-slate-50 border border-slate-200 rounded-xl text-xs font-bold text-slate-800 outline-none focus:border-brand"></select>
        </div>
        <div>
          <label class="block text-xs font-bold text-slate-700 mb-1">سقف الائتمان المسموح (د.ع)</label>
          <input type="number" id="credit-limit-amount" required min="0" step="1000" class="w-full px-3 py-2 bg-slate-50 border border-slate-200 rounded-xl text-xs font-black text-slate-800 outline-none focus:border-brand">
        </div>
        <div class="flex items-center justify-end gap-2 pt-2 border-t border-slate-100">
          <button type="button" onclick="closeModal('modal-set-credit-limit')" class="px-4 py-2 bg-slate-100 hover:bg-slate-200 text-slate-600 rounded-xl text-xs font-bold">إلغاء</button>
          <button type="submit" class="px-5 py-2 bg-brand hover:bg-brand-dark text-white rounded-xl text-xs font-bold shadow-sm transition">حفظ السقف</button>
        </div>
      </form>
    </div>
  </div>

  <!-- 10. STATEMENT MODAL (PRINTABLE) -->
  <div id="modal-statement" class="fixed inset-0 z-50 flex items-center justify-center p-4 modal-backdrop hidden">
    <div class="w-full max-w-3xl bg-white rounded-3xl shadow-2xl border border-slate-100 p-6 space-y-4 max-h-[90vh] flex flex-col">
      <div class="flex items-center justify-between border-b border-slate-100 pb-3">
        <div>
          <h3 class="text-base font-black text-slate-800">كشف الحساب</h3>
          <p id="statement-header-info" class="text-xs text-slate-400">...</p>
        </div>
        <div class="flex items-center gap-2">
          <button onclick="shareStatementWhatsApp()" class="px-3 py-1.5 bg-[#CBF3F0]/55 text-[#0F766E] hover:bg-[#CBF3F0] rounded-xl text-xs font-bold flex items-center gap-1.5">` + LucideIcon("message-circle", "w-4 h-4") + `<span>مشاركة واتساب</span></button>
          <button onclick="window.print()" class="px-3 py-1.5 bg-slate-100 hover:bg-slate-200 text-slate-700 rounded-xl text-xs font-bold flex items-center gap-1.5">` + LucideIcon("printer", "w-4 h-4") + `<span>طباعة التقرير</span></button>
          <button onclick="closeModal('modal-statement')" aria-label="إغلاق" class="text-slate-400 hover:text-slate-600 p-1 transition">` + LucideIcon("x", "w-5 h-5") + `</button>
        </div>
      </div>
      <div class="flex-1 overflow-y-auto space-y-4 text-xs font-medium" id="statement-content-body"></div>
    </div>
  </div>
`
}

func GetModalsEnterprise() string {
	return `  <!-- 11. SUBSCRIBER 360 MODAL -->
  <div id="modal-subscriber-360" class="fixed inset-0 z-50 flex items-center justify-center p-4 modal-backdrop hidden">
    <div class="w-full max-w-4xl bg-white rounded-3xl shadow-2xl border border-slate-100 max-h-[90vh] flex flex-col overflow-hidden">
      <div class="flex items-center justify-between p-6 border-b border-slate-100 bg-slate-50/50">
        <div class="flex items-center gap-3">
          <div class="w-12 h-12 rounded-2xl bg-[#CBF3F0]/60 text-brand flex items-center justify-center text-xl font-black">
            ` + LucideIcon("scan-eye", "w-6 h-6") + `
          </div>
          <div>
            <div class="flex items-center gap-2">
              <h3 id="sub360-name" class="text-base font-black text-slate-800">ملف المشترك الشامل</h3>
              <span id="sub360-role-badge" class="px-2 py-0.5 rounded-full text-[10px] font-black bg-[#CBF3F0]/60 text-brand">مشترك</span>
              <span id="sub360-status-badge" class="px-2 py-0.5 rounded-full text-[10px] font-black bg-[#CBF3F0]/55 text-[#1FA396]">نشط</span>
            </div>
            <p id="sub360-email-phone" dir="ltr" style="text-align:right" class="text-xs text-slate-400 mt-0.5 font-mono">user@example.com</p>
          </div>
        </div>
        <button onclick="closeModal('modal-subscriber-360')" aria-label="إغلاق" class="text-slate-400 hover:text-slate-600 p-2 transition">` + LucideIcon("x", "w-5 h-5") + `</button>
      </div>

      <div class="p-6 overflow-y-auto space-y-6">
        <div class="grid grid-cols-2 sm:grid-cols-4 gap-3">
          <div class="p-3.5 bg-slate-50 rounded-2xl border border-slate-200">
            <span class="text-[10px] text-slate-400 block font-bold">الرصيد المالي الحالي</span>
            <span id="sub360-wallet" class="text-base font-black text-[#1FA396]">0 د.ع</span>
          </div>
          <div class="p-3.5 bg-slate-50 rounded-2xl border border-slate-200">
            <span class="text-[10px] text-slate-400 block font-bold">سقف الائتمان</span>
            <span id="sub360-credit-limit" class="text-base font-black text-[#1FA396]">0 د.ع</span>
          </div>
          <div class="p-3.5 bg-slate-50 rounded-2xl border border-slate-200">
            <span class="text-[10px] text-slate-400 block font-bold">الباقة الحالية</span>
            <span id="sub360-plan" class="text-xs font-black text-[#D97706] block mt-1">بدون باقة</span>
          </div>
          <div class="p-3.5 bg-slate-50 rounded-2xl border border-slate-200">
            <span class="text-[10px] text-slate-400 block font-bold">الأيام المتبقية</span>
            <span id="sub360-days-left" class="text-base font-black text-slate-800">0 يوم</span>
          </div>
        </div>

        <div class="grid grid-cols-1 sm:grid-cols-3 gap-3">
          <div class="p-4 bg-[#CBF3F0]/35 rounded-2xl border border-[#2EC4B6]/25">
            <div class="flex items-center justify-between text-xs font-bold text-slate-800 mb-1">
              <span>مخزون الشرائح</span><span class="text-[#1FA396]">` + LucideIcon("credit-card", "w-4 h-4") + `</span>
            </div>
            <div id="sub360-vouchers" class="text-sm font-black text-[#0F766E]">0</div>
          </div>
          <div class="p-4 bg-[#FFBF69]/20 rounded-2xl border border-[#FFBF69]/60">
            <div class="flex items-center justify-between text-xs font-bold text-[#0F172A] mb-1">
              <span>الديون المتبقية</span><span class="text-[#D97706]">` + LucideIcon("receipt-text", "w-4 h-4") + `</span>
            </div>
            <div id="sub360-debts" class="text-sm font-black text-slate-700">0 د.ع</div>
          </div>
          <div class="p-4 bg-[#CBF3F0]/35 rounded-2xl border border-[#2EC4B6]/25">
            <div class="flex items-center justify-between text-xs font-bold text-[#0F172A] mb-1">
              <span>الأرباح المحققة</span><span class="text-[#1FA396]">` + LucideIcon("trending-up", "w-4 h-4") + `</span>
            </div>
            <div id="sub360-profits" class="text-sm font-black text-slate-900">0 د.ع</div>
          </div>
        </div>

        <div class="p-4 bg-slate-50 rounded-2xl border border-slate-200 space-y-2">
          <div class="flex items-center justify-between">
            <div class="flex items-center gap-2">
              <span class="text-[#2EC4B6]">` + LucideIcon("fingerprint", "w-4 h-4") + `</span>
              <h4 class="text-xs font-black text-slate-800">بصمة الجهاز والتحكم بالأمان</h4>
            </div>
            <div id="sub360-device-lock-badge"></div>
          </div>
          <div class="grid grid-cols-1 sm:grid-cols-3 gap-2 text-[11px] font-mono text-slate-600 pt-1">
            <div><span class="text-slate-400 block font-sans">معرف الجهاز:</span> <span id="sub360-device-id" class="font-bold">غير مربوط</span></div>
            <div><span class="text-slate-400 block font-sans">موديل الجهاز:</span> <span id="sub360-device-model" class="font-bold">غير متوفر</span></div>
            <div><span class="text-slate-400 block font-sans">إصدار التطبيق:</span> <span id="sub360-app-version" class="font-bold">v1.0.0</span></div>
          </div>
        </div>

        <div class="space-y-2">
          <h4 class="text-xs font-black text-slate-800">آخر حركات السجل المالي</h4>
          <div class="border border-slate-200 rounded-2xl overflow-hidden">
            <table class="w-full text-right border-collapse text-[11px]">
              <thead class="bg-slate-50 text-slate-400 font-bold border-b border-slate-200">
                <tr>
                  <th class="py-2 px-3">#</th>
                  <th class="py-2 px-3">النوع</th>
                  <th class="py-2 px-3">مدين</th>
                  <th class="py-2 px-3">دائن</th>
                  <th class="py-2 px-3">الرصيد بعدها</th>
                  <th class="py-2 px-3">التوقيت</th>
                </tr>
              </thead>
              <tbody id="sub360-ledger-table" class="divide-y divide-slate-100 font-medium">
                <tr><td colspan="6" class="py-4 text-center text-slate-400">لا توجد حركات سابقة</td></tr>
              </tbody>
            </table>
          </div>
        </div>
      </div>

      <div class="p-4 border-t border-slate-100 bg-slate-50/50 flex flex-wrap items-center justify-between gap-2">
        <div class="flex items-center gap-2">
          <button id="sub360-btn-impersonate" class="px-3.5 py-2 bg-[#2EC4B6] hover:bg-[#1FA396] text-white rounded-xl text-xs font-bold transition flex items-center gap-1.5 shadow-sm">
            ` + LucideIcon("eye", "w-4 h-4") + `<span>معاينة الحساب للقراءة فقط</span>
          </button>
          <button id="sub360-btn-lock" class="px-3.5 py-2 bg-[#FF9F1C] hover:bg-[#E58A0B] text-white rounded-xl text-xs font-bold transition flex items-center gap-1.5 shadow-sm">
            ` + LucideIcon("lock", "w-4 h-4") + `<span>إدارة الجهاز</span>
          </button>
          <button id="sub360-btn-kick" class="px-3.5 py-2 bg-[#EF4444] hover:bg-rose-600 text-white rounded-xl text-xs font-bold transition flex items-center gap-1.5 shadow-sm">
            ` + LucideIcon("log-out", "w-4 h-4") + `<span>طرد الجلسات</span>
          </button>
        </div>
        <button onclick="closeModal('modal-subscriber-360')" class="px-4 py-2 bg-slate-200 hover:bg-slate-300 text-slate-700 rounded-xl text-xs font-bold">إغلاق</button>
      </div>
    </div>
  </div>

  <!-- 12. BULK ACTION MODAL -->
  <div id="modal-bulk-action" class="fixed inset-0 z-50 flex items-center justify-center p-4 modal-backdrop hidden">
    <div class="w-full max-w-xl bg-white rounded-3xl shadow-2xl border border-slate-100 p-6 space-y-4">
      <div class="flex items-center justify-between border-b border-slate-100 pb-3">
        <h3 class="text-sm font-black text-slate-800 flex items-center gap-2">
          <span class="text-[#D97706]">` + LucideIcon("layers", "w-4 h-4") + `</span>
          <span>إجراء جماعي للمشتركين</span>
        </h3>
        <button onclick="closeModal('modal-bulk-action')" aria-label="إغلاق" class="text-slate-400 hover:text-slate-600 transition">` + LucideIcon("x", "w-5 h-5") + `</button>
      </div>

      <div class="space-y-3">
        <div class="grid grid-cols-2 gap-3">
          <div>
            <label class="block text-xs font-bold text-slate-700 mb-1">الباقة المستهدفة</label>
            <select id="bulk-filter-plan" class="w-full px-3 py-2 bg-slate-50 border border-slate-200 rounded-xl text-xs font-bold text-slate-800 outline-none focus:border-brand">
              <option value="">كافة الباقات</option>
              <option value="سوبر اقتصادي">سوبر اقتصادي</option>
              <option value="بلص">بلص</option>
              <option value="أعمال">أعمال</option>
              <option value="مشترك تجريبي">مشترك تجريبي</option>
            </select>
          </div>
          <div>
            <label class="block text-xs font-bold text-slate-700 mb-1">حالة الاشتراك</label>
            <select id="bulk-filter-status" class="w-full px-3 py-2 bg-slate-50 border border-slate-200 rounded-xl text-xs font-bold text-slate-800 outline-none focus:border-brand">
              <option value="">كافة الحالات</option>
              <option value="active">نشط</option>
              <option value="expired">منتهي</option>
            </select>
          </div>
        </div>

        <div>
          <label class="block text-xs font-bold text-slate-700 mb-1">نوع الإجراء الجماعي</label>
          <select id="bulk-action-type" onchange="toggleBulkActionFields()" class="w-full px-3 py-2 bg-slate-50 border border-slate-200 rounded-xl text-xs font-bold text-slate-900 outline-none focus:border-brand">
            <option value="add_gift_days">تمديد أيام اشتراك مجانية</option>
            <option value="credit_wallet">إضافة رصيد للمحفظة</option>
            <option value="send_notification">إرسال إشعار فوري لجميع المشتركين</option>
          </select>
        </div>

        <div class="grid grid-cols-2 gap-3">
          <div id="bulk-days-wrap">
            <label class="block text-xs font-bold text-slate-700 mb-1">عدد الأيام المضافة</label>
            <input type="number" id="bulk-gift-days" min="1" value="7" class="w-full px-3 py-2 bg-slate-50 border border-slate-200 rounded-xl text-xs font-bold text-slate-800 outline-none focus:border-brand">
          </div>
          <div id="bulk-credit-wrap" class="hidden">
            <label class="block text-xs font-bold text-slate-700 mb-1">مبلغ الشحن (د.ع)</label>
            <input type="number" id="bulk-credit-amount" min="250" value="5000" class="w-full px-3 py-2 bg-slate-50 border border-slate-200 rounded-xl text-xs font-bold text-slate-800 outline-none focus:border-brand">
          </div>
        </div>

        <div>
          <label class="block text-xs font-bold text-slate-700 mb-1">الرسالة / الملاحظة</label>
          <input type="text" id="bulk-param-msg" placeholder="ملاحظة الإجراء أو نص الإشعار..." class="w-full px-3 py-2 bg-slate-50 border border-slate-200 rounded-xl text-xs font-bold text-slate-800 outline-none focus:border-brand">
        </div>

        <div id="bulk-preview-box" class="p-3 bg-[#FFBF69]/20 rounded-2xl border border-[#FFBF69]/60 text-xs hidden">
          <p id="bulk-preview-text" class="text-slate-900 font-bold">...</p>
        </div>

        <div class="flex items-center justify-between pt-2 border-t border-slate-100">
          <button type="button" onclick="runBulkPreview()" class="px-4 py-2 bg-[#FFBF69]/40 hover:bg-[#FFBF69]/60 text-slate-900 rounded-xl text-xs font-bold transition">معاينة العدد</button>
          <div class="flex items-center gap-2">
            <button type="button" onclick="closeModal('modal-bulk-action')" class="px-4 py-2 bg-slate-100 hover:bg-slate-200 text-slate-600 rounded-xl text-xs font-bold">إلغاء</button>
            <button type="button" onclick="runBulkExecute()" class="px-5 py-2 bg-[#FF9F1C] hover:bg-[#E58A0B] text-white rounded-xl text-xs font-bold shadow-sm transition">تنفيذ الإجراء</button>
          </div>
        </div>
      </div>
    </div>
  </div>

  <!-- 13. DEVICE CONTROLS MODAL -->
  <div id="modal-device-controls" class="fixed inset-0 z-50 flex items-center justify-center p-4 modal-backdrop hidden">
    <div class="w-full max-w-md bg-white rounded-3xl shadow-2xl border border-slate-100 p-6 space-y-4">
      <div class="flex items-center justify-between border-b border-slate-100 pb-3">
        <h3 class="text-sm font-black text-slate-800">التحكم بالأجهزة والجلسات</h3>
        <button onclick="closeModal('modal-device-controls')" aria-label="إغلاق" class="text-slate-400 hover:text-slate-600 transition">` + LucideIcon("x", "w-5 h-5") + `</button>
      </div>
      <input type="hidden" id="devctrl-user-id">
      <div class="space-y-3">
        <div class="p-3 bg-slate-50 rounded-2xl border border-slate-200 space-y-1">
          <span class="text-[10px] text-slate-400 font-bold block">معرف الجهاز المقترن حالياً:</span>
          <span id="devctrl-device-id" class="text-xs font-mono font-bold text-slate-700 block truncate">لا يوجد</span>
          <span id="devctrl-lock-status" class="text-[11px] font-black text-slate-600 block mt-1">الحالة: غير مقفل</span>
        </div>
        <div class="space-y-2 pt-2">
          <button type="button" onclick="submitToggleDeviceLock()" id="devctrl-btn-toggle-lock" class="w-full py-2.5 px-3 bg-[#FFBF69]/20 hover:bg-[#FFBF69]/40 text-slate-700 border border-[#FF9F1C]/40 rounded-xl text-xs font-bold transition flex items-center justify-between">
            <span class="flex items-center gap-2">` + LucideIcon("lock", "w-4 h-4") + `<span id="devctrl-toggle-text">قفل الجهاز</span></span>
          </button>
          <button type="button" onclick="submitResetDevice()" class="w-full py-2.5 px-3 bg-[#CBF3F0]/60 hover:bg-[#CBF3F0] text-slate-900 border border-[#2EC4B6]/40 rounded-xl text-xs font-bold transition flex items-center justify-between">
            <span class="flex items-center gap-2">` + LucideIcon("refresh-cw", "w-4 h-4") + `<span>تصفير بصمة الجهاز (فك الارتباط)</span></span>
          </button>
          <button type="button" onclick="submitKickSessions()" class="w-full py-2.5 px-3 bg-rose-50 hover:bg-rose-100 text-rose-700 border border-rose-200 rounded-xl text-xs font-bold transition flex items-center justify-between">
            <span class="flex items-center gap-2">` + LucideIcon("power", "w-4 h-4") + `<span>طرد جميع الجلسات النشطة</span></span>
          </button>
        </div>
      </div>
      <div class="flex items-center justify-end pt-2 border-t border-slate-100">
        <button type="button" onclick="closeModal('modal-device-controls')" class="px-4 py-2 bg-slate-100 hover:bg-slate-200 text-slate-600 rounded-xl text-xs font-bold">إغلاق</button>
      </div>
    </div>
  </div>

  <!-- 14. REPLY SUPPORT TICKET MODAL -->
  <div id="modal-reply-ticket" class="fixed inset-0 z-50 flex items-center justify-center p-4 modal-backdrop hidden">
    <div class="w-full max-w-md bg-white rounded-3xl shadow-2xl border border-slate-100 p-6 space-y-4">
      <div class="flex items-center justify-between border-b border-slate-100 pb-3">
        <h3 class="text-sm font-black text-slate-800">الرد على تذكرة الدعم</h3>
        <button onclick="closeModal('modal-reply-ticket')" aria-label="إغلاق" class="text-slate-400 hover:text-slate-600 transition">` + LucideIcon("x", "w-5 h-5") + `</button>
      </div>
      <form onsubmit="handleReplyTicket(event)" class="space-y-3">
        <input type="hidden" id="reply-ticket-id">
        <div id="reply-ticket-meta" class="p-3 bg-slate-50 rounded-2xl border border-slate-100 text-xs font-bold text-slate-700">...</div>
        <div>
          <label class="block text-xs font-bold text-slate-700 mb-1">نص الرد</label>
          <textarea id="reply-ticket-text" rows="4" required placeholder="اكتب رد الدعم الفني هنا..." class="w-full px-3 py-2 bg-slate-50 border border-slate-200 rounded-xl text-xs font-bold text-slate-800 outline-none focus:border-brand"></textarea>
        </div>
        <div>
          <label class="block text-xs font-bold text-slate-700 mb-1">حالة التذكرة</label>
          <select id="reply-ticket-status" class="w-full px-3 py-2 bg-slate-50 border border-slate-200 rounded-xl text-xs font-bold text-slate-800 outline-none focus:border-brand">
            <option value="replied">تم الرد</option>
            <option value="closed">مغلقة</option>
          </select>
        </div>
        <div class="flex items-center justify-end gap-2 pt-2 border-t border-slate-100">
          <button type="button" onclick="closeModal('modal-reply-ticket')" class="px-4 py-2 bg-slate-100 hover:bg-slate-200 text-slate-600 rounded-xl text-xs font-bold">إلغاء</button>
          <button type="submit" class="px-5 py-2 bg-brand hover:bg-brand-dark text-white rounded-xl text-xs font-bold shadow-sm transition">إرسال الرد</button>
        </div>
      </form>
    </div>
  </div>

  <!-- 15. ADD ANNOUNCEMENT MODAL -->
  <div id="modal-add-announcement" class="fixed inset-0 z-50 flex items-center justify-center p-4 modal-backdrop hidden">
    <div class="w-full max-w-md bg-white rounded-3xl shadow-2xl border border-slate-100 p-6 space-y-4">
      <div class="flex items-center justify-between border-b border-slate-100 pb-3">
        <h3 class="text-sm font-black text-slate-800">نشر إعلان / تنبيه داخل التطبيق</h3>
        <button onclick="closeModal('modal-add-announcement')" aria-label="إغلاق" class="text-slate-400 hover:text-slate-600 transition">` + LucideIcon("x", "w-5 h-5") + `</button>
      </div>
      <form onsubmit="handleSaveAnnouncement(event)" class="space-y-3">
        <div>
          <label class="block text-xs font-bold text-slate-700 mb-1">عنوان الإعلان</label>
          <input type="text" id="ann-title" required placeholder="مثال: تحديث جديد أو عرض خاص" class="w-full px-3 py-2 bg-slate-50 border border-slate-200 rounded-xl text-xs font-bold text-slate-800 outline-none focus:border-brand">
        </div>
        <div>
          <label class="block text-xs font-bold text-slate-700 mb-1">الفئة المستهدفة</label>
          <select id="ann-audience" class="w-full px-3 py-2 bg-slate-50 border border-slate-200 rounded-xl text-xs font-bold text-slate-800 outline-none focus:border-brand">
            <option value="all">جميع المشتركين</option>
            <option value="subscribers">المشتركين الفعالين</option>
            <option value="expired">الاشتراكات المنتهية</option>
          </select>
        </div>
        <div>
          <label class="block text-xs font-bold text-slate-700 mb-1">تفاصيل التنبيه</label>
          <textarea id="ann-body" rows="4" required placeholder="محتوى التنبيه الذي سيظهر في تطبيق الموبايل..." class="w-full px-3 py-2 bg-slate-50 border border-slate-200 rounded-xl text-xs font-bold text-slate-800 outline-none focus:border-brand"></textarea>
        </div>
        <div class="flex items-center justify-end gap-2 pt-2 border-t border-slate-100">
          <button type="button" onclick="closeModal('modal-add-announcement')" class="px-4 py-2 bg-slate-100 hover:bg-slate-200 text-slate-600 rounded-xl text-xs font-bold">إلغاء</button>
          <button type="submit" class="px-5 py-2 bg-brand hover:bg-brand-dark text-white rounded-xl text-xs font-bold shadow-sm transition">نشر التنبيه</button>
        </div>
      </form>
    </div>
  </div>
`
}

func GetToast() string {
	return `  <!-- GLOBAL TOAST NOTIFICATION -->
  <div id="toast" class="fixed bottom-5 left-5 z-50 transform translate-y-20 opacity-0 transition-all duration-300 pointer-events-none">
    <div id="toast-inner" class="flex items-center gap-2.5 px-4 py-3 rounded-2xl shadow-xl text-xs font-bold text-white bg-slate-900 border border-slate-800">
      <span id="toast-icon" class="text-[#2EC4B6]">` + LucideIcon("check-circle", "w-[18px] h-[18px]") + `</span>
      <span id="toast-text">تمت العملية بنجاح</span>
    </div>
  </div>
`
}
