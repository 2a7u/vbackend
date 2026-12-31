package main

// GetVenusLogoSVG returns the inline pure-vector horizontal VENUS wordmark SVG
// matching assets/venus_logo.svg in the unified #2EC4B6 & #FF9F1C palette.
func GetVenusLogoSVG(classAttr string) string {
	return `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 228 56" class="` + classAttr + `" role="img" aria-label="VENUS">
  <defs>
    <linearGradient id="vw-teal" x1="12" y1="8" x2="206" y2="48" gradientUnits="userSpaceOnUse">
      <stop offset="0%" stop-color="#1FA89B"/>
      <stop offset="100%" stop-color="#2EC4B6"/>
    </linearGradient>
  </defs>
  <g fill="none" stroke="url(#vw-teal)" stroke-width="6.4" stroke-linecap="round" stroke-linejoin="round">
    <path d="M 16 14 L 27.6 39.2 Q 31 44.2 34.4 39.2 L 46 14"/>
    <path d="M 83 14 H 66 C 61.5 14 59 16.5 59 21 V 35 C 59 39.5 61.5 42 66 42 H 83"/>
    <path d="M 59 28 H 79"/>
    <path d="M 98 42 V 17.5 C 98 13.8 102.6 12.6 105.0 15.6 L 119.0 40.4 C 121.4 43.4 126 42.2 126 38.5 V 14"/>
    <path d="M 141 14 V 30 C 141 37.2 146.8 42 154 42 C 161.2 42 167 37.2 167 30 V 14"/>
    <path d="M 202.5 18.8 C 200.5 15.4 196.6 13.6 191.8 13.6 C 185.6 13.6 181.2 16.8 181.2 21.4 C 181.2 26.2 185.4 27.6 192.4 28.8 C 199.4 30.0 203.8 31.8 203.8 36.2 C 203.8 40.4 199.2 42.8 192.2 42.8 C 186.6 42.8 182.4 40.8 180.5 37.6"/>
  </g>
  <circle cx="211.5" cy="13.5" r="4.2" fill="#FF9F1C"/>
</svg>`
}

// GetVenusLogoWhiteSVG returns the white horizontal VENUS wordmark SVG for dark surfaces.
func GetVenusLogoWhiteSVG(classAttr string) string {
	return `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 228 56" class="` + classAttr + `" role="img" aria-label="VENUS">
  <g fill="none" stroke="#FFFFFF" stroke-width="6.4" stroke-linecap="round" stroke-linejoin="round">
    <path d="M 16 14 L 27.6 39.2 Q 31 44.2 34.4 39.2 L 46 14"/>
    <path d="M 83 14 H 66 C 61.5 14 59 16.5 59 21 V 35 C 59 39.5 61.5 42 66 42 H 83"/>
    <path d="M 59 28 H 79"/>
    <path d="M 98 42 V 17.5 C 98 13.8 102.6 12.6 105.0 15.6 L 119.0 40.4 C 121.4 43.4 126 42.2 126 38.5 V 14"/>
    <path d="M 141 14 V 30 C 141 37.2 146.8 42 154 42 C 161.2 42 167 37.2 167 30 V 14"/>
    <path d="M 202.5 18.8 C 200.5 15.4 196.6 13.6 191.8 13.6 C 185.6 13.6 181.2 16.8 181.2 21.4 C 181.2 26.2 185.4 27.6 192.4 28.8 C 199.4 30.0 203.8 31.8 203.8 36.2 C 203.8 40.4 199.2 42.8 192.2 42.8 C 186.6 42.8 182.4 40.8 180.5 37.6"/>
  </g>
  <circle cx="211.5" cy="13.5" r="4.2" fill="#FF9F1C"/>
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
        <div class="inline-flex items-center justify-center px-5 py-3 rounded-[20px] bg-white shadow-sm ring-1 ring-[#CBF3F0] mx-auto">
          ` + GetVenusLogoSVG("h-10 w-auto") + `
        </div>
        <div class="space-y-1.5">
          <h1 class="sr-only">فينوس</h1>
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
        <div class="flex flex-col items-start gap-1 px-2 py-1.5">
          ` + GetVenusLogoSVG("h-8 w-auto") + `
          <span class="text-[10px] text-[#475569] font-bold block pr-0.5">لوحة التحكم</span>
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
          <div class="flex flex-col items-start gap-0.5">
            ` + GetVenusLogoSVG("h-7 w-auto") + `
            <span class="text-[10px] font-bold text-[#475569] block leading-tight">لوحة التحكم</span>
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
            <div class="lg:hidden flex items-center">` + GetVenusLogoSVG("h-6 w-auto") + `</div>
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
