package main

// BuildDownloadHTML generates the embedded Android APK Download Center page for v.urukiq.com/download.
func BuildDownloadHTML() string {
	return `<!DOCTYPE html>
<html lang="ar" dir="rtl">
<head>
  <meta charset="UTF-8">
  <meta name="viewport" content="width=device-width, initial-scale=1.0">
  <title>تحميل تطبيق فينوس — VENUS POS (Android APK)</title>
  <meta name="description" content="مركز التحميل الرسمي لتطبيق فينوس VENUS POS للأندرويد مع معلومات الإصدار وبصمة الأمان SHA-256 وخطوات التثبيت.">
  <meta name="theme-color" content="#031A31">
  <link rel="icon" type="image/svg+xml" href="/favicon.svg">
  <link rel="alternate icon" type="image/png" href="/assets/appicon.png">
  <link rel="preconnect" href="https://fonts.googleapis.com">
  <link rel="preconnect" href="https://fonts.gstatic.com" crossorigin>
  <link href="https://fonts.googleapis.com/css2?family=Cairo:wght@400;500;600;700;800;900&display=swap" rel="stylesheet">
  <script src="https://cdn.tailwindcss.com"></script>
  <script>
    tailwind.config = {
      theme: {
        extend: {
          colors: {
            brand: {
              DEFAULT: '#031A31',
              dark: '#072B4F',
              light: '#E8F1F8',
              surface: '#FFFFFF',
              accent: '#D62935',
              accentDark: '#AA1E28',
              bronze: '#8BB9D9',
            }
          },
          fontFamily: { sans: ['Cairo', 'sans-serif'] }
        }
      }
    }
  </script>
  <style>
    * { font-family: 'Cairo', sans-serif; }
  </style>
</head>
<body class="bg-[#F5F8FB] text-[#0F172A] antialiased min-h-screen flex flex-col">

  <!-- NAVBAR -->
  <header class="sticky top-0 z-40 bg-white/90 backdrop-blur-lg border-b border-[#E8F1F8]">
    <div class="max-w-6xl mx-auto px-4 sm:px-6 lg:px-8 h-[72px] flex items-center justify-between gap-4">
      <a href="/" class="flex items-center">
        ` + GetVenusLogoSVG("h-8 w-auto") + `
      </a>

      <div class="flex items-center gap-2.5">
        <a href="/" class="px-3.5 py-2 rounded-xl text-xs sm:text-sm font-bold text-[#475569] hover:bg-[#E8F1F8]/50 transition">الرئيسية</a>
        <a href="/console" class="px-4 py-2 rounded-xl bg-[#031A31] hover:bg-[#072B4F] text-white text-xs sm:text-sm font-extrabold transition flex items-center gap-2">
          ` + LucideIcon("shield-check", "w-4 h-4") + `
          <span>لوحة الإدارة</span>
        </a>
      </div>
    </div>
  </header>

  <main class="flex-1 max-w-5xl w-full mx-auto px-4 sm:px-6 lg:px-8 py-10 sm:py-16 space-y-10">

    <!-- MAIN DOWNLOAD CARD -->
    <section class="bg-white rounded-[32px] border border-[#E8F1F8] shadow-[0_20px_50px_-15px_rgba(3,26,49,0.18)] p-6 sm:p-10">
      <div class="flex flex-col md:flex-row items-center md:items-start gap-7 text-center md:text-right">
        <div class="px-5 py-4 rounded-[24px] bg-gradient-to-br from-[#031A31] to-[#072B4F] shadow-lg shadow-[#031A31]/20 flex items-center justify-center flex-shrink-0">
          ` + GetVenusLogoWhiteSVG("h-9 w-auto") + `
        </div>

        <div class="flex-1 space-y-4">
          <div class="flex flex-wrap items-center justify-center md:justify-start gap-2">
            <span class="inline-flex items-center gap-1.5 px-3 py-1 rounded-full bg-[#E8F1F8] text-[#0F172A] text-xs font-extrabold">
              <span class="text-[#072B4F]">` + LucideIcon("smartphone", "w-4 h-4") + `</span>
              مركز التحميل الرسمي
            </span>
            <span id="release-version-badge" class="inline-flex items-center gap-1.5 px-3 py-1 rounded-full bg-[#E8F1F8] text-[#031A31] text-xs font-extrabold">
              v1.2.1 (Build 5)
            </span>
          </div>

          <h1 class="text-2xl sm:text-4xl font-black text-[#0F172A] leading-tight">
            تحميل تطبيق فينوس للأندرويد
          </h1>

          <p class="text-sm sm:text-base font-medium text-[#475569] leading-relaxed">
            النسخة الرسمية المباشرة من تطبيق <strong class="text-[#0F172A]">VENUS POS</strong> لهواتف وأجهزة نقاط البيع بنظام Android (الإصدار 7.0 أو أحدث).
          </p>

          <!-- Primary CTA & Fallback Notice -->
          <div class="pt-2 space-y-3">
            <div class="flex flex-col sm:flex-row items-center justify-center md:justify-start gap-3">
              <a id="btn-download-apk" href="/download/venus-pos.apk" class="w-full sm:w-auto px-8 py-4 rounded-2xl bg-[#D62935] hover:bg-[#AA1E28] text-white font-black text-base shadow-lg shadow-[#D62935]/25 hover:-translate-y-0.5 transition-all flex items-center justify-center gap-2.5">
                ` + LucideIcon("download", "w-5 h-5") + `
                <span>تحميل التطبيق للأندرويد</span>
              </a>
              <a href="https://wa.me/9647874500747" target="_blank" rel="noopener" class="w-full sm:w-auto px-6 py-4 rounded-2xl bg-[#E8F1F8]/60 hover:bg-[#E8F1F8] text-[#0F172A] font-extrabold text-sm border border-[#031A31]/30 transition flex items-center justify-center gap-2">
                <span class="text-[#072B4F]">` + LucideIcon("message-circle", "w-5 h-5") + `</span>
                <span>مساعدة التثبيت</span>
              </a>
            </div>

            <div id="abi-links" class="hidden flex flex-wrap items-center justify-center md:justify-start gap-2 text-xs font-bold">
              <span class="text-[#475569]">نسخ إضافية حسب المعالج:</span>
              <a id="link-armv7" href="#" class="hidden px-3 py-1.5 rounded-xl bg-slate-100 hover:bg-[#E8F1F8] text-[#0F172A] transition" dir="ltr">armeabi-v7a</a>
              <a id="link-x86" href="#" class="hidden px-3 py-1.5 rounded-xl bg-slate-100 hover:bg-[#E8F1F8] text-[#0F172A] transition" dir="ltr">x86_64</a>
            </div>

            <div id="apk-status-notice" class="hidden rounded-2xl bg-[#8BB9D9]/20 border border-[#D62935]/40 px-4 py-3 text-xs sm:text-sm font-bold text-[#0F172A] flex flex-col sm:flex-row items-center justify-between gap-2">
              <span class="flex items-center gap-2">
                <span class="text-[#D62935]">` + LucideIcon("info", "w-4 h-4") + `</span>
                <span>ملف التطبيق المباشر غير مرفوع على الخادم حالياً — يمكنك طلب أحدث نسخة فوراً عبر واتساب.</span>
              </span>
              <a href="https://wa.me/9647874500747?text=%D8%A7%D9%84%D8%B3%D9%84%D8%A7%D9%85%20%D8%B9%D9%84%D9%8A%D9%83%D9%85%D8%8C%20%D8%A3%D8%B1%D8%AC%D9%88%20%D8%A5%D8%B1%D8%B3%D8%A7%D9%84%20%D9%86%D8%B3%D8%AE%D8%A9%20APK%20%D8%A7%D9%84%D8%AD%D8%AF%D9%8A%D8%AB%D8%A9%20%D9%85%D9%86%20%D8%AA%D8%B7%D8%A8%D9%8A%D9%82%20VENUS%20POS" target="_blank" rel="noopener" class="px-3.5 py-1.5 rounded-xl bg-[#031A31] text-white text-xs font-extrabold whitespace-nowrap">طلب عبر واتساب</a>
            </div>
          </div>
        </div>
      </div>

      <!-- METADATA GRID -->
      <div class="grid grid-cols-2 lg:grid-cols-4 gap-3.5 mt-8 pt-8 border-t border-slate-100">
        <div class="p-4 rounded-2xl bg-[#F5F8FB] border border-slate-200/70">
          <span class="block text-[11px] font-bold text-[#475569] mb-1">الإصدار</span>
          <span id="meta-version" class="text-base font-black text-[#0F172A]">1.2.1</span>
        </div>
        <div class="p-4 rounded-2xl bg-[#F5F8FB] border border-slate-200/70">
          <span class="block text-[11px] font-bold text-[#475569] mb-1">رقم البناء</span>
          <span id="meta-build" class="text-base font-black text-[#0F172A]">Build 5</span>
        </div>
        <div class="p-4 rounded-2xl bg-[#F5F8FB] border border-slate-200/70">
          <span class="block text-[11px] font-bold text-[#475569] mb-1">تاريخ الإصدار</span>
          <span id="meta-date" class="text-base font-black text-[#0F172A]">2026-12-31</span>
        </div>
        <div class="p-4 rounded-2xl bg-[#F5F8FB] border border-slate-200/70">
          <span class="block text-[11px] font-bold text-[#475569] mb-1">حجم الملف</span>
          <span id="meta-size" class="text-base font-black text-[#031A31]">قيد التحديث</span>
        </div>
      </div>

      <!-- SHA-256 CHECKSUM -->
      <div id="sha-container" class="hidden mt-4 p-4 rounded-2xl bg-[#E8F1F8]/30 border border-[#E8F1F8] flex flex-col sm:flex-row sm:items-center justify-between gap-3">
        <div class="min-w-0">
          <span class="inline-flex items-center gap-1.5 text-[11px] font-extrabold text-[#072B4F] mb-1">` + LucideIcon("shield-check", "w-4 h-4") + `<span>بصمة التحقق الرقمية</span></span>
          <code id="meta-sha" class="block text-[11px] font-mono text-[#0F172A] break-all" dir="ltr"></code>
        </div>
        <button type="button" onclick="copyChecksum()" class="px-3.5 py-2 rounded-xl bg-white border border-[#031A31]/30 hover:bg-[#E8F1F8] text-xs font-extrabold text-[#0F172A] flex-shrink-0 transition flex items-center gap-1.5">
          <span class="text-[#072B4F]">` + LucideIcon("copy", "w-4 h-4") + `</span>
          <span id="copy-sha-label">نسخ البصمة</span>
        </button>
      </div>
    </section>

    <!-- 3-STEP INSTALL GUIDE -->
    <section class="space-y-5">
      <h2 class="text-xl sm:text-2xl font-black text-[#0F172A]">خطوات التثبيت على هاتف الأندرويد</h2>
      <div class="grid md:grid-cols-3 gap-5">
        <div class="bg-white rounded-3xl border border-slate-200/80 p-6 space-y-3">
          <div class="w-10 h-10 rounded-2xl bg-[#D62935] text-white font-black text-lg flex items-center justify-center">1</div>
          <h3 class="font-black text-base text-[#0F172A]">تحميل ملف APK</h3>
          <p class="text-sm text-[#475569] leading-relaxed">
            اضغط على زر <strong class="text-[#0F172A]">تحميل APK للأندرويد</strong> أعلاه وانتظر اكتمال تنزيل الملف في مجلد التنزيلات.
          </p>
        </div>

        <div class="bg-white rounded-3xl border border-slate-200/80 p-6 space-y-3">
          <div class="w-10 h-10 rounded-2xl bg-[#031A31] text-white font-black text-lg flex items-center justify-center">2</div>
          <h3 class="font-black text-base text-[#0F172A]">السماح بالتثبيت المباشر</h3>
          <p class="text-sm text-[#475569] leading-relaxed">
            افتح الملف من الإشعارات، وإذا طلب النظام الإذن ففعّل خيار <strong class="text-[#0F172A]">السماح من هذا المصدر</strong> للمتصفح.
          </p>
        </div>

        <div class="bg-white rounded-3xl border border-slate-200/80 p-6 space-y-3">
          <div class="w-10 h-10 rounded-2xl bg-[#0F172A] text-white font-black text-lg flex items-center justify-center">3</div>
          <h3 class="font-black text-base text-[#0F172A]">تثبيت وتسجيل الدخول</h3>
          <p class="text-sm text-[#475569] leading-relaxed">
            اضغط <strong class="text-[#0F172A]">تثبيت</strong> ثم افتح تطبيق فينوس وسجّل الدخول بحساب متجرك لبدء المزامنة الفورية.
          </p>
        </div>
      </div>
    </section>

    <!-- CHANGELOG -->
    <section class="bg-white rounded-3xl border border-slate-200/80 p-6 sm:p-8 space-y-4">
      <div class="flex flex-wrap items-center justify-between gap-2 pb-3 border-b border-slate-100">
        <h2 class="text-lg sm:text-xl font-black text-[#031A31]">سجل التحديثات</h2>
        <span class="px-3 py-1 rounded-full bg-[#E8F1F8] text-[#031A31] text-xs font-extrabold">الإصدار 1.2.1</span>
      </div>
      <ul class="space-y-3 text-sm font-semibold text-[#475569]">
        <li class="flex items-start gap-2.5">
          <span class="text-[#031A31] mt-0.5 flex-shrink-0">` + LucideIcon("check-circle", "w-[18px] h-[18px]") + `</span>
          <span>حماية مطلقة للبيانات: تفعيل الحذف الآمن (Soft Delete)، تعطيل أي مسح تلقائي نهائياً، وإضافة صندوق مزامنة دائم للعمل بدون إنترنت.</span>
        </li>
        <li class="flex items-start gap-2.5">
          <span class="text-[#031A31] mt-0.5 flex-shrink-0">` + LucideIcon("check-circle", "w-[18px] h-[18px]") + `</span>
          <span>نسخ احتياطي ليلي تلقائي مشفّر ومضغوط يومياً إلى Cloudflare R2 الخاص مع الاحتفاظ بآخر 30 نسخة.</span>
        </li>
        <li class="flex items-start gap-2.5">
          <span class="text-[#D62935] mt-0.5 flex-shrink-0">` + LucideIcon("check-circle", "w-[18px] h-[18px]") + `</span>
          <span>إعادة بناء واجهات الدخول والتسجيل والديون باتجاه عربي RTL حقيقي وحقول حديثة مريحة.</span>
        </li>
        <li class="flex items-start gap-2.5">
          <span class="text-[#D62935] mt-0.5 flex-shrink-0">` + LucideIcon("check-circle", "w-[18px] h-[18px]") + `</span>
          <span>تطبيق نظام ألوان منتصف الليل المصرفي الجديد 60-30-10 (<span dir="ltr">#031A31 / #8BB9D9 / #D62935</span>) عبر التطبيق والويب والشعار.</span>
        </li>
      </ul>
    </section>

  </main>

  <!-- FOOTER -->
  <footer class="bg-[#0F172A] text-slate-300 py-7 mt-8">
    <div class="max-w-5xl mx-auto px-4 sm:px-6 lg:px-8 flex flex-col sm:flex-row items-center justify-between gap-3 text-xs font-semibold">
      <span>© 2026 VENUS POS — urukiq.com</span>
      <div class="flex items-center gap-5">
        <a href="/" class="hover:text-[#031A31] transition">الرئيسية</a>
        <a href="/console" class="hover:text-[#031A31] transition">لوحة الإدارة</a>
        <a href="https://wa.me/9647874500747" target="_blank" rel="noopener" class="hover:text-[#D62935] transition" dir="ltr">+964 787 450 0747</a>
      </div>
    </div>
  </footer>

  <script>
    async function loadReleaseInfo() {
      try {
        const res = await fetch('/api/app-release', { headers: { 'Accept': 'application/json' } });
        if (!res.ok) return;
        const info = await res.json();
        if (!info) return;

        const ver = info.version || '1.2.1';
        const build = info.build_number || '5';
        const date = info.release_date || '2026-12-31';

        const elBadge = document.getElementById('release-version-badge');
        const elVer = document.getElementById('meta-version');
        const elBuild = document.getElementById('meta-build');
        const elDate = document.getElementById('meta-date');
        const elSize = document.getElementById('meta-size');
        const elBtn = document.getElementById('btn-download-apk');
        const elNotice = document.getElementById('apk-status-notice');
        const elShaBox = document.getElementById('sha-container');
        const elSha = document.getElementById('meta-sha');

        if (elBadge) elBadge.innerText = 'v' + ver + ' (Build ' + build + ')';
        if (elVer) elVer.innerText = ver;
        if (elBuild) elBuild.innerText = 'Build ' + build;
        if (elDate) elDate.innerText = date;
        if (elSize) elSize.innerText = info.file_size_label || (info.apk_available ? 'رابط خارجي' : 'غير مرفوع حالياً');

        if (elBtn && info.download_url) {
          elBtn.setAttribute('href', info.download_url);
        }

        if (info.downloads) {
          const wrap = document.getElementById('abi-links');
          const a7 = document.getElementById('link-armv7');
          const ax = document.getElementById('link-x86');
          let anyExtra = false;
          if (info.downloads.armeabi_v7a && a7) {
            a7.setAttribute('href', info.downloads.armeabi_v7a);
            a7.classList.remove('hidden');
            anyExtra = true;
          }
          if (info.downloads.x86_64 && ax) {
            ax.setAttribute('href', info.downloads.x86_64);
            ax.classList.remove('hidden');
            anyExtra = true;
          }
          if (anyExtra && wrap) wrap.classList.remove('hidden');
        }

        if (info.apk_available === false) {
          if (elNotice) elNotice.classList.remove('hidden');
        } else {
          if (elNotice) elNotice.classList.add('hidden');
        }

        if (info.sha256 && elSha && elShaBox) {
          elSha.innerText = info.sha256;
          elShaBox.classList.remove('hidden');
        }
      } catch (e) {
        // Keep defaults gracefully
      }
    }

    function copyChecksum() {
      const el = document.getElementById('meta-sha');
      const label = document.getElementById('copy-sha-label');
      if (!el || !el.innerText) return;
      navigator.clipboard.writeText(el.innerText.trim()).then(() => {
        if (label) {
          label.innerText = 'تم النسخ ✓';
          setTimeout(() => { label.innerText = 'نسخ البصمة'; }, 2000);
        }
      });
    }

    loadReleaseInfo();
  </script>
</body>
</html>
`
}
