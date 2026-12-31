package main

// GetVenusLogoSVG returns the inline custom geometric VENUS POS SVG logo
// in the unified Light Sea Green (#2EC4B6) & Amber Glow (#FF9F1C) palette.
func GetVenusLogoSVG(classAttr string) string {
	return `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 512 512" class="` + classAttr + `" aria-label="VENUS POS">
  <defs>
    <linearGradient id="vbg" x1="0" y1="0" x2="512" y2="512" gradientUnits="userSpaceOnUse">
      <stop offset="0%" stop-color="#FFFFFF"/>
      <stop offset="100%" stop-color="#CBF3F0"/>
    </linearGradient>
    <linearGradient id="vsea" x1="112" y1="128" x2="268" y2="396" gradientUnits="userSpaceOnUse">
      <stop offset="0%" stop-color="#2EC4B6"/>
      <stop offset="100%" stop-color="#1FA396"/>
    </linearGradient>
    <linearGradient id="vamb" x1="256" y1="396" x2="392" y2="128" gradientUnits="userSpaceOnUse">
      <stop offset="0%" stop-color="#FF9F1C"/>
      <stop offset="100%" stop-color="#FFBF69"/>
    </linearGradient>
  </defs>
  <rect x="20" y="20" width="472" height="472" rx="112" ry="112" fill="url(#vbg)" stroke="#2EC4B6" stroke-opacity="0.30" stroke-width="10"/>
  <path d="M256 380 L368 144" fill="none" stroke="url(#vamb)" stroke-width="64" stroke-linecap="round" stroke-linejoin="round"/>
  <path d="M132 144 L256 380" fill="none" stroke="url(#vsea)" stroke-width="64" stroke-linecap="round" stroke-linejoin="round"/>
  <path d="M398 92 A46 46 0 0 1 444 138" fill="none" stroke="#FFBF69" stroke-width="11" stroke-linecap="round"/>
  <path d="M398 66 A72 72 0 0 1 470 138" fill="none" stroke="#2EC4B6" stroke-width="9" stroke-linecap="round" stroke-opacity="0.82"/>
  <path d="M368 88 L379 119 L410 130 L379 141 L368 172 L357 141 L326 130 L357 119 Z" fill="#FF9F1C"/>
  <circle cx="368" cy="130" r="8" fill="#FFFFFF"/>
</svg>`
}

func GetHead() string {
	return `<!DOCTYPE html>
<html lang="ar" dir="rtl">
<head>
  <meta charset="UTF-8">
  <meta name="viewport" content="width=device-width, initial-scale=1.0, maximum-scale=1.0, user-scalable=no">
  <title>فينوس — لوحة التحكم</title>
  <link rel="icon" type="image/png" href="/assets/appicon.png">
  
  <!-- Fonts -->
  <link rel="preconnect" href="https://fonts.googleapis.com">
  <link rel="preconnect" href="https://fonts.gstatic.com" crossorigin>
  <link href="https://fonts.googleapis.com/css2?family=Cairo:wght@400;500;600;700;800;900&display=swap" rel="stylesheet">
  
  <!-- FontAwesome Icons -->
  <link rel="stylesheet" href="https://cdnjs.cloudflare.com/ajax/libs/font-awesome/6.5.1/css/all.min.css">
  
  <!-- Tailwind CSS via CDN -->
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
    ::-webkit-scrollbar-track { background: #f8fafc; }
    ::-webkit-scrollbar-thumb { background: #cbd5e1; border-radius: 9999px; }
    ::-webkit-scrollbar-thumb:hover { background: #2EC4B6; }
    .modal-backdrop { background-color: rgba(15, 23, 42, 0.55); backdrop-filter: blur(4px); }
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
    <!-- Unified Palette Ambient Background -->
    <div class="pointer-events-none fixed inset-0 overflow-hidden">
      <div class="absolute -top-32 -right-32 w-96 h-96 rounded-full bg-[#CBF3F0]/70 blur-3xl"></div>
      <div class="absolute -bottom-32 -left-32 w-96 h-96 rounded-full bg-[#FFBF69]/25 blur-3xl"></div>
    </div>

    <div class="relative w-full max-w-[420px] bg-white/95 backdrop-blur-xl rounded-[28px] shadow-[0_24px_60px_-15px_rgba(46,196,182,0.18),0_4px_20px_-4px_rgba(15,23,42,0.06)] border border-[#CBF3F0] ring-1 ring-slate-200/70 p-8 sm:p-10 space-y-7">
      <!-- Brand Header -->
      <div class="text-center space-y-3">
        <div class="inline-flex items-center justify-center w-20 h-20 rounded-[22px] bg-white p-1 shadow-lg shadow-[#2EC4B6]/15 ring-1 ring-[#CBF3F0] mx-auto">
          ` + GetVenusLogoSVG("w-full h-full") + `
        </div>
        <div class="space-y-1.5">
          <h1 class="text-2xl sm:text-[26px] font-black text-slate-900 tracking-tight">فينوس</h1>
          <div>
            <span class="inline-flex items-center gap-1.5 px-3 py-1 rounded-full bg-[#CBF3F0]/70 border border-[#2EC4B6]/30 text-slate-900 text-xs font-bold">
              <span class="w-1.5 h-1.5 rounded-full bg-[#2EC4B6]"></span>
              <span>لوحة التحكم</span>
            </span>
          </div>
        </div>
      </div>

      <div id="login-error" class="hidden p-3.5 rounded-2xl bg-rose-50 border border-rose-200/80 text-rose-700 text-xs font-bold text-center"></div>

      <form onsubmit="handleLogin(event)" class="space-y-4">
        <div class="group">
          <label for="login-email" class="block text-[13px] font-bold text-slate-700 mb-2">البريد الإلكتروني</label>
          <div class="relative">
            <span class="absolute inset-y-0 right-0 flex items-center pr-4 text-slate-400 group-focus-within:text-[#2EC4B6] transition-colors pointer-events-none">
              <i class="fa-regular fa-envelope text-sm"></i>
            </span>
            <input type="email" id="login-email" required autocomplete="email" placeholder="البريد الإلكتروني" class="w-full pr-11 pl-4 py-3.5 bg-slate-50/80 hover:bg-slate-50 focus:bg-white border border-slate-200/90 rounded-2xl text-sm font-semibold text-slate-900 placeholder:text-slate-400 placeholder:font-medium outline-none focus:border-[#2EC4B6] focus:ring-4 focus:ring-[#CBF3F0] transition-all duration-200">
          </div>
        </div>

        <div class="group">
          <label for="login-password" class="block text-[13px] font-bold text-slate-700 mb-2">كلمة المرور</label>
          <div class="relative">
            <span class="absolute inset-y-0 right-0 flex items-center pr-4 text-slate-400 group-focus-within:text-[#2EC4B6] transition-colors pointer-events-none">
              <i class="fa-solid fa-lock text-sm"></i>
            </span>
            <input type="password" id="login-password" required autocomplete="current-password" placeholder="••••••••" class="w-full pr-11 pl-11 py-3.5 bg-slate-50/80 hover:bg-slate-50 focus:bg-white border border-slate-200/90 rounded-2xl text-sm font-semibold text-slate-900 placeholder:text-slate-400 outline-none focus:border-[#2EC4B6] focus:ring-4 focus:ring-[#CBF3F0] transition-all duration-200">
            <button type="button" onclick="toggleLoginPassword()" aria-label="إظهار كلمة المرور" class="absolute inset-y-0 left-0 flex items-center pl-4 text-slate-400 hover:text-slate-600 transition-colors focus:outline-none">
              <i id="login-password-eye" class="fa-regular fa-eye text-sm"></i>
            </button>
          </div>
        </div>

        <button type="submit" id="btn-login" class="w-full py-3.5 mt-2 bg-[#2EC4B6] hover:bg-[#1FA396] text-white rounded-2xl font-extrabold text-sm shadow-lg shadow-[#2EC4B6]/25 hover:shadow-xl hover:shadow-[#2EC4B6]/30 hover:-translate-y-0.5 active:translate-y-0 active:scale-[0.99] transition-all duration-200 flex items-center justify-center gap-2.5 disabled:opacity-70 disabled:cursor-not-allowed disabled:transform-none">
          <span id="btn-login-text">تسجيل الدخول</span>
          <i id="btn-login-icon" class="fa-solid fa-arrow-left text-xs"></i>
        </button>
      </form>

      <div class="pt-4 border-t border-slate-100 flex items-center justify-center gap-4 text-xs font-bold text-slate-500">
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
	return `      <!-- DESKTOP SIDEBAR -->
      <aside class="hidden lg:flex flex-col w-64 bg-white border-l border-slate-200/80 p-4 space-y-4 select-none flex-shrink-0">
        <!-- Logo & Brand Header -->
        <div class="flex items-center gap-3 px-2 py-1">
          <div class="w-10 h-10 rounded-2xl overflow-hidden bg-[#CBF3F0]/50 flex items-center justify-center shadow-sm flex-shrink-0">
            ` + GetVenusLogoSVG("w-10 h-10") + `
          </div>
          <div>
            <span class="font-black text-slate-900 text-sm tracking-wide block">فينوس</span>
            <span class="text-[10px] text-slate-500 font-bold block">لوحة التحكم</span>
          </div>
        </div>

        <div class="h-px bg-slate-100 my-1"></div>

        <!-- Navigation Tabs Container (7 Clean Tabs) -->
        <nav class="flex-1 space-y-1.5 overflow-y-auto pr-1">
          <div class="px-3 pb-1 text-[10px] font-black text-slate-400 uppercase tracking-wider">أقسام الإدارة</div>
          <button onclick="switchTab('stats')" id="nav-stats" class="nav-tab-btn w-full flex items-center gap-3 px-3.5 py-2.5 rounded-2xl text-xs font-bold text-slate-600 hover:bg-[#CBF3F0]/40 transition">
            <i class="fa-solid fa-chart-pie w-4 text-center text-slate-400"></i><span>الرئيسية</span>
          </button>
          <button onclick="switchTab('users')" id="nav-users" class="nav-tab-btn w-full flex items-center gap-3 px-3.5 py-2.5 rounded-2xl text-xs font-bold text-slate-600 hover:bg-[#CBF3F0]/40 transition">
            <i class="fa-solid fa-users w-4 text-center text-slate-400"></i><span>المشتركين</span>
          </button>
          <button onclick="switchTab('activation')" id="nav-activation" class="nav-tab-btn w-full flex items-center gap-3 px-3.5 py-2.5 rounded-2xl text-xs font-bold text-slate-600 hover:bg-[#CBF3F0]/40 transition">
            <i class="fa-solid fa-crown w-4 text-center text-slate-400"></i><span>الباقات</span>
          </button>
          <button onclick="switchTab('wallet')" id="nav-wallet" class="nav-tab-btn w-full flex items-center gap-3 px-3.5 py-2.5 rounded-2xl text-xs font-bold text-slate-600 hover:bg-[#CBF3F0]/40 transition">
            <i class="fa-solid fa-wallet w-4 text-center text-slate-400"></i><span>المحافظ</span>
          </button>
          <button onclick="switchTab('cards')" id="nav-cards" class="nav-tab-btn w-full flex items-center justify-between px-3.5 py-2.5 rounded-2xl text-xs font-bold text-slate-600 hover:bg-[#CBF3F0]/40 transition">
            <div class="flex items-center gap-3">
              <i class="fa-solid fa-sim-card w-4 text-center text-slate-400"></i><span>البطاقات</span>
            </div>
            <span id="badge-radar-low" class="px-2 py-0.5 rounded-full text-[10px] font-black bg-[#FFBF69]/30 text-slate-900 border border-[#FF9F1C]/40 hidden">نقص</span>
          </button>
          <button onclick="switchTab('support')" id="nav-support" class="nav-tab-btn w-full flex items-center justify-between px-3.5 py-2.5 rounded-2xl text-xs font-bold text-slate-600 hover:bg-[#CBF3F0]/40 transition">
            <div class="flex items-center gap-3">
              <i class="fa-solid fa-headset w-4 text-center text-slate-400"></i><span>الدعم والتنبيهات</span>
            </div>
            <span id="badge-open-tickets" class="px-2 py-0.5 rounded-full text-[10px] font-black bg-[#FFBF69]/30 text-slate-900 border border-[#FF9F1C]/40 hidden">0</span>
          </button>
          <button onclick="switchTab('appconfig')" id="nav-appconfig" class="nav-tab-btn w-full flex items-center gap-3 px-3.5 py-2.5 rounded-2xl text-xs font-bold text-slate-600 hover:bg-[#CBF3F0]/40 transition">
            <i class="fa-solid fa-sliders w-4 text-center text-slate-400"></i><span>إعدادات المنصة</span>
          </button>
        </nav>

        <!-- System Pill Footer -->
        <div class="space-y-2">
          <div class="flex items-center justify-center gap-3 text-[11px] font-bold text-slate-500">
            <a href="/" class="hover:text-[#2EC4B6] transition">الصفحة الرئيسية</a>
            <span class="text-slate-300">•</span>
            <a href="/download" class="hover:text-[#FF9F1C] transition">تحميل التطبيق</a>
          </div>
          <div class="p-3 bg-[#CBF3F0]/40 rounded-2xl border border-[#CBF3F0] flex items-center justify-between text-[11px] font-bold text-slate-700">
            <div class="flex items-center gap-2">
              <span class="w-2 h-2 rounded-full bg-[#2EC4B6]"></span>
              <span>السيرفر متصل</span>
            </div>
            <span class="text-[10px] font-mono font-black text-[#1FA396]">PG + Go</span>
          </div>
        </div>
      </aside>
`
}

func GetMobileDrawer() string {
	return `      <!-- MOBILE SIDEBAR BACKDROP & DRAWER -->
      <div id="mobile-sidebar-backdrop" onclick="toggleMobileSidebar()" class="fixed inset-0 z-40 bg-slate-900/60 backdrop-blur-sm hidden lg:hidden"></div>
      <aside id="mobile-sidebar" class="fixed inset-y-0 right-0 z-50 w-72 bg-white p-5 flex flex-col space-y-4 shadow-2xl transform translate-x-full transition-transform duration-300 lg:hidden">
        <div class="flex items-center justify-between pb-2 border-b border-slate-100">
          <div class="flex items-center gap-2">
            <div class="w-9 h-9 rounded-xl overflow-hidden bg-[#CBF3F0]/50 flex items-center justify-center flex-shrink-0">
              ` + GetVenusLogoSVG("w-9 h-9") + `
            </div>
            <span class="font-black text-slate-900 text-sm">فينوس</span>
          </div>
          <button onclick="toggleMobileSidebar()" class="p-2 text-slate-400 hover:text-slate-600"><i class="fa-solid fa-xmark text-lg"></i></button>
        </div>
        <nav class="flex-1 space-y-1.5 overflow-y-auto pr-1 text-xs font-bold">
          <button onclick="switchTab('stats'); toggleMobileSidebar()" class="w-full text-right px-3.5 py-2.5 rounded-xl hover:bg-[#CBF3F0]/50 text-slate-700 flex items-center gap-3">
            <i class="fa-solid fa-chart-pie w-4 text-[#2EC4B6]"></i><span>الرئيسية</span>
          </button>
          <button onclick="switchTab('users'); toggleMobileSidebar()" class="w-full text-right px-3.5 py-2.5 rounded-xl hover:bg-[#CBF3F0]/50 text-slate-700 flex items-center gap-3">
            <i class="fa-solid fa-users w-4 text-[#2EC4B6]"></i><span>المشتركين</span>
          </button>
          <button onclick="switchTab('activation'); toggleMobileSidebar()" class="w-full text-right px-3.5 py-2.5 rounded-xl hover:bg-[#CBF3F0]/50 text-slate-700 flex items-center gap-3">
            <i class="fa-solid fa-crown w-4 text-[#FF9F1C]"></i><span>الباقات</span>
          </button>
          <button onclick="switchTab('wallet'); toggleMobileSidebar()" class="w-full text-right px-3.5 py-2.5 rounded-xl hover:bg-[#CBF3F0]/50 text-slate-700 flex items-center gap-3">
            <i class="fa-solid fa-wallet w-4 text-[#2EC4B6]"></i><span>المحافظ</span>
          </button>
          <button onclick="switchTab('cards'); toggleMobileSidebar()" class="w-full text-right px-3.5 py-2.5 rounded-xl hover:bg-[#CBF3F0]/50 text-slate-700 flex items-center gap-3">
            <i class="fa-solid fa-sim-card w-4 text-[#2EC4B6]"></i><span>البطاقات</span>
          </button>
          <button onclick="switchTab('support'); toggleMobileSidebar()" class="w-full text-right px-3.5 py-2.5 rounded-xl hover:bg-[#CBF3F0]/50 text-slate-700 flex items-center gap-3">
            <i class="fa-solid fa-headset w-4 text-[#FF9F1C]"></i><span>الدعم والتنبيهات</span>
          </button>
          <button onclick="switchTab('appconfig'); toggleMobileSidebar()" class="w-full text-right px-3.5 py-2.5 rounded-xl hover:bg-[#CBF3F0]/50 text-slate-700 flex items-center gap-3">
            <i class="fa-solid fa-sliders w-4 text-[#2EC4B6]"></i><span>إعدادات المنصة</span>
          </button>
        </nav>
      </aside>
`
}

func GetTopHeader() string {
	return `      <!-- MAIN CONTENT WRAPPER -->
      <div class="flex-1 flex flex-col min-w-0 overflow-hidden">
        <!-- TOP NAVBAR -->
        <header class="bg-white border-b border-slate-200/80 px-4 sm:px-6 py-3 flex items-center justify-between gap-4 z-10 flex-shrink-0">
          <div class="flex items-center gap-3">
            <button onclick="toggleMobileSidebar()" class="lg:hidden p-2 rounded-xl bg-[#CBF3F0]/50 hover:bg-[#CBF3F0] text-slate-700"><i class="fa-solid fa-bars text-sm"></i></button>
            <div class="w-8 h-8 rounded-lg lg:hidden overflow-hidden">` + GetVenusLogoSVG("w-8 h-8") + `</div>
            <div class="flex items-center gap-2">
              <span class="w-2.5 h-2.5 rounded-full bg-[#2EC4B6] animate-pulse"></span>
              <span id="current-tab-title" class="text-sm font-black text-slate-900">الرئيسية</span>
            </div>
          </div>

          <!-- Top Navigation Right Info -->
          <div class="flex items-center gap-3 sm:gap-4">
            <!-- Baghdad Clock -->
            <div class="hidden sm:flex items-center gap-2 px-3 py-1.5 rounded-2xl bg-[#CBF3F0]/40 border border-[#CBF3F0] text-xs font-bold text-slate-700">
              <i class="fa-regular fa-clock text-[#1FA396] text-xs"></i>
              <span id="baghdad-clock">—:—:— بتوقيت بغداد</span>
            </div>

            <!-- Admin Profile & Logout -->
            <div class="flex items-center gap-2">
              <div class="flex items-center gap-2 pl-2 sm:pl-3 border-l border-slate-100">
                <div class="w-8 h-8 rounded-full bg-[#CBF3F0] text-[#1FA396] flex items-center justify-center font-black text-xs">
                  <i class="fa-solid fa-user-shield"></i>
                </div>
                <div class="hidden md:block text-right">
                  <span id="admin-name" class="block text-xs font-bold text-slate-900 leading-tight">المدير العام</span>
                  <span class="block text-[10px] text-[#FF9F1C] font-bold leading-tight">SuperAdmin</span>
                </div>
              </div>
              <button onclick="handleLogout()" title="تسجيل الخروج" class="p-2 text-slate-400 hover:text-rose-600 rounded-xl hover:bg-rose-50 transition">
                <i class="fa-solid fa-arrow-right-from-bracket text-sm"></i>
              </button>
            </div>
          </div>
        </header>
`
}
