package main

// GetVenusLogoSVG returns the redesigned inline geometric VENUS POS prism SVG logo
// matching assets/venus_logo_mark.svg in the unified #2EC4B6 & #FF9F1C palette.
func GetVenusLogoSVG(classAttr string) string {
	return `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 512 512" class="` + classAttr + `" aria-label="VENUS POS">
  <defs>
    <linearGradient id="vp-bg" x1="32" y1="24" x2="480" y2="488" gradientUnits="userSpaceOnUse">
      <stop offset="0%" stop-color="#FFFFFF"/>
      <stop offset="65%" stop-color="#F1FCFB"/>
      <stop offset="100%" stop-color="#CBF3F0"/>
    </linearGradient>
    <linearGradient id="vp-left" x1="108" y1="112" x2="270" y2="404" gradientUnits="userSpaceOnUse">
      <stop offset="0%" stop-color="#2EC4B6"/>
      <stop offset="100%" stop-color="#199B8E"/>
    </linearGradient>
    <linearGradient id="vp-right" x1="252" y1="398" x2="394" y2="112" gradientUnits="userSpaceOnUse">
      <stop offset="0%" stop-color="#FF9F1C"/>
      <stop offset="100%" stop-color="#FFBF69"/>
    </linearGradient>
    <linearGradient id="vp-crease" x1="210" y1="316" x2="276" y2="404" gradientUnits="userSpaceOnUse">
      <stop offset="0%" stop-color="#0F766E" stop-opacity="0.45"/>
      <stop offset="100%" stop-color="#0F766E" stop-opacity="0.0"/>
    </linearGradient>
  </defs>
  <rect x="20" y="20" width="472" height="472" rx="118" ry="118" fill="url(#vp-bg)" stroke="#2EC4B6" stroke-opacity="0.28" stroke-width="10"/>
  <path d="M256 398 L216 322 L330 120 C338 106 356 102 370 110 L394 124 C408 132 412 150 404 164 L274 398 C268 408 260 406 256 398 Z" fill="url(#vp-right)"/>
  <path d="M108 158 C101 144 106 126 120 119 L146 107 C160 101 177 107 184 121 L296 346 L266 402 C258 416 238 416 230 402 L108 158 Z" fill="url(#vp-left)"/>
  <path d="M216 322 L256 398 L296 346 L248 286 Z" fill="url(#vp-crease)"/>
  <path d="M392 66 L402 96 L432 106 L402 116 L392 146 L382 116 L352 106 L382 96 Z" fill="#FF9F1C"/>
  <circle cx="392" cy="106" r="6" fill="#FFFFFF"/>
</svg>`
}

func GetHead() string {
	return `<!DOCTYPE html>
<html lang="ar" dir="rtl">
<head>
  <meta charset="UTF-8">
  <meta name="viewport" content="width=device-width, initial-scale=1.0, maximum-scale=1.0, user-scalable=no">
  <title>فينوس — لوحة التحكم</title>
  <link rel="icon" type="image/svg+xml" href="/favicon.svg">
  <link rel="alternate icon" type="image/png" href="/assets/appicon.png">
  <link rel="preconnect" href="https://fonts.googleapis.com">
  <link rel="preconnect" href="https://fonts.gstatic.com" crossorigin>
  <link href="https://fonts.googleapis.com/css2?family=Cairo:wght@400;500;600;700;800;900&display=swap" rel="stylesheet">
  <script src="https://cdn.tailwindcss.com"></script>
  <script>
    tailwind.config = {
      darkMode: 'class',
      theme: {
        extend: {
          colors: {
            brand: {
              DEFAULT: '#2EC4B6',
              dark: '#1FA396',
              light: '#CBF3F0',
              surface: '#FFFFFF',
              accent: '#FF9F1C',
              bronze: '#FFBF69',
            },
            amberGlow: '#FF9F1C',
            honeyBronze: '#FFBF69',
            frozenWater: '#CBF3F0',
          },
          fontFamily: {
            sans: ['Cairo', 'sans-serif'],
          }
        }
      }
    }
  </script>

  <style>
    * { font-family: 'Cairo', sans-serif; }
    ::-webkit-scrollbar { width: 6px; height: 6px; }
    ::-webkit-scrollbar-track { background: #F8FAFC; }
    ::-webkit-scrollbar-thumb { background: #CBD5E1; border-radius: 9999px; }
    ::-webkit-scrollbar-thumb:hover { background: #2EC4B6; }
    .no-scrollbar::-webkit-scrollbar { display: none; }
    .no-scrollbar { -ms-overflow-style: none; scrollbar-width: none; }
    .modal-backdrop {
      background-color: rgba(15, 23, 42, 0.55);
      backdrop-filter: blur(4px);
      transition: opacity 200ms cubic-bezier(0.22, 1, 0.36, 1);
    }
    .tab-pane {
      animation: venusFadeIn 220ms cubic-bezier(0.22, 1, 0.36, 1);
    }
    @keyframes venusFadeIn {
      from { opacity: 0; transform: translateY(6px); }
      to { opacity: 1; transform: translateY(0); }
    }
    .nav-tab-btn {
      transition: all 200ms cubic-bezier(0.22, 1, 0.36, 1);
    }
    @media print {
      body * { visibility: hidden; }
      #modal-statement, #modal-statement * { visibility: visible; }
      #modal-statement { position: absolute; left: 0; top: 0; width: 100%; max-height: none; border: none; box-shadow: none; padding: 0; }
    }
  </style>
</head>
`
}

func GetLoginView() string {
	return `  <!-- LOGIN VIEW -->
  <div id="view-login" class="relative min-h-screen overflow-hidden bg-white flex items-center justify-center p-4 sm:p-6">
    <div class="pointer-events-none fixed inset-0 overflow-hidden">
      <div class="absolute -top-32 -right-32 w-96 h-96 rounded-full bg-[#CBF3F0]/70 blur-3xl"></div>
      <div class="absolute -bottom-32 -left-32 w-96 h-96 rounded-full bg-[#FFBF69]/25 blur-3xl"></div>
    </div>

    <div class="relative w-full max-w-[420px] bg-white/95 backdrop-blur-xl rounded-[28px] shadow-[0_24px_60px_-15px_rgba(46,196,182,0.18),0_4px_20px_-4px_rgba(15,23,42,0.06)] border border-[#CBF3F0] ring-1 ring-slate-200/70 p-8 sm:p-10 space-y-7">
      <div class="text-center space-y-3">
        <div class="inline-flex items-center justify-center w-20 h-20 rounded-[22px] bg-white p-1 shadow-lg shadow-[#2EC4B6]/15 ring-1 ring-[#CBF3F0] mx-auto">
          ` + GetVenusLogoSVG("w-full h-full") + `
        </div>
        <div class="space-y-1.5">
          <h1 class="text-2xl sm:text-[26px] font-black text-[#0F172A] tracking-tight">فينوس</h1>
          <div>
            <span class="inline-flex items-center gap-1.5 px-3 py-1 rounded-full bg-[#CBF3F0]/70 border border-[#2EC4B6]/30 text-[#0F172A] text-xs font-bold">
              <span class="w-1.5 h-1.5 rounded-full bg-[#2EC4B6]"></span>
              <span>لوحة التحكم</span>
            </span>
          </div>
        </div>
      </div>

      <div id="login-error" class="hidden p-3.5 rounded-2xl bg-rose-50 border border-rose-200/80 text-rose-700 text-xs font-bold text-center"></div>

      <form onsubmit="handleLogin(event)" class="space-y-4">
        <div class="group">
          <label for="login-email" class="block text-[13px] font-bold text-[#475569] mb-2">البريد الإلكتروني</label>
          <div class="relative">
            <span class="absolute inset-y-0 right-0 flex items-center pr-4 text-slate-400 group-focus-within:text-[#2EC4B6] transition-colors pointer-events-none">
              ` + LucideIcon("mail", "w-[18px] h-[18px]") + `
            </span>
            <input type="email" id="login-email" required autocomplete="email" dir="ltr" style="text-align:left" placeholder="name@example.com" class="w-full pr-11 pl-4 py-3.5 bg-slate-50/80 hover:bg-slate-50 focus:bg-white border border-slate-200/90 rounded-2xl text-sm font-semibold text-[#0F172A] placeholder:text-slate-400 placeholder:font-medium outline-none focus:border-[#2EC4B6] focus:ring-4 focus:ring-[#CBF3F0] transition-all duration-200">
          </div>
        </div>

        <div class="group">
          <label for="login-password" class="block text-[13px] font-bold text-[#475569] mb-2">كلمة المرور</label>
          <div class="relative">
            <span class="absolute inset-y-0 right-0 flex items-center pr-4 text-slate-400 group-focus-within:text-[#2EC4B6] transition-colors pointer-events-none">
              ` + LucideIcon("lock", "w-[18px] h-[18px]") + `
            </span>
            <input type="password" id="login-password" required autocomplete="current-password" dir="ltr" style="text-align:left" placeholder="••••••••" class="w-full pr-11 pl-11 py-3.5 bg-slate-50/80 hover:bg-slate-50 focus:bg-white border border-slate-200/90 rounded-2xl text-sm font-semibold text-[#0F172A] placeholder:text-slate-400 outline-none focus:border-[#2EC4B6] focus:ring-4 focus:ring-[#CBF3F0] transition-all duration-200">
            <button type="button" onclick="toggleLoginPassword()" aria-label="إظهار كلمة المرور" class="absolute inset-y-0 left-0 flex items-center pl-4 text-slate-400 hover:text-slate-600 transition-colors focus:outline-none">
              <span id="login-password-eye">` + LucideIcon("eye", "w-[18px] h-[18px]") + `</span>
            </button>
          </div>
        </div>

        <button type="submit" id="btn-login" class="w-full py-3.5 mt-2 bg-[#2EC4B6] hover:bg-[#1FA396] text-white rounded-2xl font-extrabold text-sm shadow-lg shadow-[#2EC4B6]/25 hover:shadow-xl hover:shadow-[#2EC4B6]/30 hover:-translate-y-0.5 active:translate-y-0 active:scale-[0.99] transition-all duration-200 flex items-center justify-center gap-2.5 disabled:opacity-70 disabled:cursor-not-allowed disabled:transform-none">
          <span id="btn-login-text">تسجيل الدخول</span>
          <span id="btn-login-icon">` + LucideIcon("arrow-left", "w-[18px] h-[18px]") + `</span>
        </button>
      </form>

      <div class="pt-4 border-t border-slate-100 flex items-center justify-center gap-4 text-xs font-bold text-[#475569]">
        <a href="/" class="hover:text-[#2EC4B6] transition">الصفحة الرئيسية</a>
        <span class="text-slate-300">•</span>
        <a href="/download" class="hover:text-[#FF9F1C] transition">تحميل التطبيق</a>
      </div>
    </div>
  </div>
`
}

func GetAppViewStart() string {
	return `  <!-- MAIN CONSOLE APP -->
  <div id="view-app" class="hidden min-h-screen bg-[#F8FAFC] flex flex-col">
    <div class="flex-1 flex overflow-hidden">
`
}

func GetSidebarDesktop() string {
	return `      <!-- DESKTOP SIDEBAR (EXACTLY 7 TABS) -->
      <aside class="hidden lg:flex flex-col w-64 bg-white border-l border-slate-200/80 p-4 space-y-4 select-none flex-shrink-0">
        <div class="flex items-center gap-3 px-2 py-1">
          <div class="w-10 h-10 rounded-2xl overflow-hidden bg-[#CBF3F0]/50 flex items-center justify-center shadow-sm flex-shrink-0">
            ` + GetVenusLogoSVG("w-10 h-10") + `
          </div>
          <div>
            <span class="font-black text-[#0F172A] text-sm tracking-wide block">فينوس</span>
            <span class="text-[10px] text-[#475569] font-bold block">لوحة التحكم</span>
          </div>
        </div>

        <div class="h-px bg-slate-100 my-1"></div>

        <nav class="flex-1 space-y-1.5 overflow-y-auto no-scrollbar">
          <div class="px-3 pb-1 text-[10px] font-black text-slate-400">أقسام الإدارة</div>
          <button onclick="switchTab('stats')" id="nav-stats" class="nav-tab-btn w-full flex items-center gap-3 px-3.5 py-2.5 rounded-2xl text-xs font-bold text-[#475569] hover:bg-[#CBF3F0]/40">
            <span class="nav-icon text-[#64748B]">` + LucideIcon("layout-dashboard", "w-5 h-5") + `</span><span>الرئيسية</span>
          </button>
          <button onclick="switchTab('users')" id="nav-users" class="nav-tab-btn w-full flex items-center gap-3 px-3.5 py-2.5 rounded-2xl text-xs font-bold text-[#475569] hover:bg-[#CBF3F0]/40">
            <span class="nav-icon text-[#64748B]">` + LucideIcon("users", "w-5 h-5") + `</span><span>المشتركين</span>
          </button>
          <button onclick="switchTab('activation')" id="nav-activation" class="nav-tab-btn w-full flex items-center gap-3 px-3.5 py-2.5 rounded-2xl text-xs font-bold text-[#475569] hover:bg-[#CBF3F0]/40">
            <span class="nav-icon text-[#64748B]">` + LucideIcon("key-round", "w-5 h-5") + `</span><span>الباقات</span>
          </button>
          <button onclick="switchTab('wallet')" id="nav-wallet" class="nav-tab-btn w-full flex items-center gap-3 px-3.5 py-2.5 rounded-2xl text-xs font-bold text-[#475569] hover:bg-[#CBF3F0]/40">
            <span class="nav-icon text-[#64748B]">` + LucideIcon("wallet", "w-5 h-5") + `</span><span>المحافظ</span>
          </button>
          <button onclick="switchTab('cards')" id="nav-cards" class="nav-tab-btn w-full flex items-center justify-between px-3.5 py-2.5 rounded-2xl text-xs font-bold text-[#475569] hover:bg-[#CBF3F0]/40">
            <div class="flex items-center gap-3">
              <span class="nav-icon text-[#64748B]">` + LucideIcon("credit-card", "w-5 h-5") + `</span><span>البطاقات</span>
            </div>
            <span id="badge-radar-low" class="px-2 py-0.5 rounded-full text-[10px] font-black bg-[#FFBF69]/30 text-[#0F172A] border border-[#FF9F1C]/40 hidden">نقص</span>
          </button>
          <button onclick="switchTab('support')" id="nav-support" class="nav-tab-btn w-full flex items-center justify-between px-3.5 py-2.5 rounded-2xl text-xs font-bold text-[#475569] hover:bg-[#CBF3F0]/40">
            <div class="flex items-center gap-3">
              <span class="nav-icon text-[#64748B]">` + LucideIcon("life-buoy", "w-5 h-5") + `</span><span>الدعم والتنبيهات</span>
            </div>
            <span id="badge-open-tickets" class="px-2 py-0.5 rounded-full text-[10px] font-black bg-[#FFBF69]/30 text-[#0F172A] border border-[#FF9F1C]/40 hidden">0</span>
          </button>
          <button onclick="switchTab('appconfig')" id="nav-appconfig" class="nav-tab-btn w-full flex items-center gap-3 px-3.5 py-2.5 rounded-2xl text-xs font-bold text-[#475569] hover:bg-[#CBF3F0]/40">
            <span class="nav-icon text-[#64748B]">` + LucideIcon("sliders-horizontal", "w-5 h-5") + `</span><span>إعدادات المنصة</span>
          </button>
        </nav>

        <div class="space-y-2">
          <div class="flex items-center justify-center gap-3 text-[11px] font-bold text-[#475569]">
            <a href="/" class="hover:text-[#2EC4B6] transition">الصفحة الرئيسية</a>
            <span class="text-slate-300">•</span>
            <a href="/download" class="hover:text-[#FF9F1C] transition">تحميل التطبيق</a>
          </div>
          <div class="p-3 bg-[#CBF3F0]/40 rounded-2xl border border-[#CBF3F0] flex items-center justify-between text-[11px] font-bold text-[#0F172A]">
            <div class="flex items-center gap-2">
              <span class="w-2 h-2 rounded-full bg-[#2EC4B6]"></span>
              <span>الخادم متصل</span>
            </div>
            <span class="text-[10px] font-bold text-[#1FA396]">سيرفر فينوس</span>
          </div>
        </div>
      </aside>
`
}

func GetMobileDrawer() string {
	return `      <!-- MOBILE SIDEBAR BACKDROP & DRAWER (EXACTLY 7 TABS) -->
      <div id="mobile-sidebar-backdrop" onclick="toggleMobileSidebar()" class="fixed inset-0 z-40 bg-slate-900/60 backdrop-blur-sm hidden lg:hidden transition-opacity"></div>
      <aside id="mobile-sidebar" class="fixed inset-y-0 right-0 z-50 w-72 bg-white p-5 flex flex-col space-y-4 shadow-2xl transform translate-x-full transition-transform duration-200 ease-out lg:hidden">
        <div class="flex items-center justify-between pb-2 border-b border-slate-100">
          <div class="flex items-center gap-2.5">
            <div class="w-9 h-9 rounded-xl overflow-hidden bg-[#CBF3F0]/50 flex items-center justify-center flex-shrink-0">
              ` + GetVenusLogoSVG("w-9 h-9") + `
            </div>
            <div>
              <span class="font-black text-[#0F172A] text-sm block leading-tight">فينوس</span>
              <span class="text-[10px] font-bold text-[#475569] block leading-tight">لوحة التحكم</span>
            </div>
          </div>
          <button onclick="toggleMobileSidebar()" aria-label="إغلاق" class="p-2 text-[#64748B] hover:text-[#0F172A] rounded-xl hover:bg-slate-100 transition">` + LucideIcon("x", "w-5 h-5") + `</button>
        </div>
        <nav class="flex-1 space-y-1.5 overflow-y-auto no-scrollbar text-xs font-bold">
          <button onclick="switchTab('stats'); toggleMobileSidebar()" class="w-full text-right px-3.5 py-2.5 rounded-xl hover:bg-[#CBF3F0]/50 text-[#0F172A] flex items-center gap-3 transition">
            <span class="text-[#2EC4B6]">` + LucideIcon("layout-dashboard", "w-5 h-5") + `</span><span>الرئيسية</span>
          </button>
          <button onclick="switchTab('users'); toggleMobileSidebar()" class="w-full text-right px-3.5 py-2.5 rounded-xl hover:bg-[#CBF3F0]/50 text-[#0F172A] flex items-center gap-3 transition">
            <span class="text-[#2EC4B6]">` + LucideIcon("users", "w-5 h-5") + `</span><span>المشتركين</span>
          </button>
          <button onclick="switchTab('activation'); toggleMobileSidebar()" class="w-full text-right px-3.5 py-2.5 rounded-xl hover:bg-[#CBF3F0]/50 text-[#0F172A] flex items-center gap-3 transition">
            <span class="text-[#FF9F1C]">` + LucideIcon("key-round", "w-5 h-5") + `</span><span>الباقات</span>
          </button>
          <button onclick="switchTab('wallet'); toggleMobileSidebar()" class="w-full text-right px-3.5 py-2.5 rounded-xl hover:bg-[#CBF3F0]/50 text-[#0F172A] flex items-center gap-3 transition">
            <span class="text-[#2EC4B6]">` + LucideIcon("wallet", "w-5 h-5") + `</span><span>المحافظ</span>
          </button>
          <button onclick="switchTab('cards'); toggleMobileSidebar()" class="w-full text-right px-3.5 py-2.5 rounded-xl hover:bg-[#CBF3F0]/50 text-[#0F172A] flex items-center gap-3 transition">
            <span class="text-[#2EC4B6]">` + LucideIcon("credit-card", "w-5 h-5") + `</span><span>البطاقات</span>
          </button>
          <button onclick="switchTab('support'); toggleMobileSidebar()" class="w-full text-right px-3.5 py-2.5 rounded-xl hover:bg-[#CBF3F0]/50 text-[#0F172A] flex items-center gap-3 transition">
            <span class="text-[#FF9F1C]">` + LucideIcon("life-buoy", "w-5 h-5") + `</span><span>الدعم والتنبيهات</span>
          </button>
          <button onclick="switchTab('appconfig'); toggleMobileSidebar()" class="w-full text-right px-3.5 py-2.5 rounded-xl hover:bg-[#CBF3F0]/50 text-[#0F172A] flex items-center gap-3 transition">
            <span class="text-[#2EC4B6]">` + LucideIcon("sliders-horizontal", "w-5 h-5") + `</span><span>إعدادات المنصة</span>
          </button>
        </nav>
        <div class="pt-3 border-t border-slate-100 flex items-center justify-center gap-3 text-xs font-bold text-[#475569]">
          <a href="/" class="hover:text-[#2EC4B6] transition">الصفحة الرئيسية</a>
          <span class="text-slate-300">•</span>
          <a href="/download" class="hover:text-[#FF9F1C] transition">تحميل التطبيق</a>
        </div>
      </aside>
`
}

func GetTopHeader() string {
	return `      <!-- MAIN CONTENT WRAPPER -->
      <div class="flex-1 flex flex-col min-w-0 overflow-hidden">
        <header class="bg-white border-b border-slate-200/80 px-4 sm:px-6 py-3 flex items-center justify-between gap-4 z-10 flex-shrink-0">
          <div class="flex items-center gap-3">
            <button onclick="toggleMobileSidebar()" aria-label="القائمة" class="lg:hidden p-2 rounded-xl bg-[#CBF3F0]/50 hover:bg-[#CBF3F0] text-[#0F172A] transition">` + LucideIcon("menu", "w-5 h-5") + `</button>
            <div class="w-8 h-8 rounded-lg lg:hidden overflow-hidden">` + GetVenusLogoSVG("w-8 h-8") + `</div>
            <div class="flex items-center gap-2">
              <span class="w-2.5 h-2.5 rounded-full bg-[#2EC4B6] animate-pulse"></span>
              <span id="current-tab-title" class="text-sm font-black text-[#0F172A]">الرئيسية</span>
            </div>
          </div>

          <div class="flex items-center gap-3 sm:gap-4">
            <div class="hidden sm:flex items-center gap-2 px-3 py-1.5 rounded-2xl bg-[#CBF3F0]/40 border border-[#CBF3F0] text-xs font-bold text-[#0F172A]">
              <span class="text-[#1FA396]">` + LucideIcon("clock", "w-4 h-4") + `</span>
              <span id="baghdad-clock" dir="ltr">—:—:—</span>
              <span>بتوقيت بغداد</span>
            </div>

            <div class="flex items-center gap-2">
              <div class="flex items-center gap-2 pl-2 sm:pl-3 border-l border-slate-100">
                <div class="w-8 h-8 rounded-full bg-[#CBF3F0] text-[#1FA396] flex items-center justify-center">
                  ` + LucideIcon("shield-check", "w-[18px] h-[18px]") + `
                </div>
                <div class="hidden md:block text-right">
                  <span id="admin-name" class="block text-xs font-bold text-[#0F172A] leading-tight">المدير العام</span>
                  <span class="block text-[10px] text-[#FF9F1C] font-bold leading-tight">إدارة المنصة</span>
                </div>
              </div>
              <button onclick="handleLogout()" title="تسجيل الخروج" aria-label="تسجيل الخروج" class="p-2 text-[#64748B] hover:text-[#EF4444] rounded-xl hover:bg-rose-50 transition">
                ` + LucideIcon("log-out", "w-[18px] h-[18px]") + `
              </button>
            </div>
          </div>
        </header>
`
}
