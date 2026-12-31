package main

// BuildLandingHTML generates the embedded public landing page for v.urukiq.com (GET /).
// Strictly follows the unified VENUS POS 5-color palette:
// #2EC4B6 (Light Sea Green), #CBF3F0 (Frozen Water), #FFFFFF (White),
// #FF9F1C (Amber Glow), #FFBF69 (Honey Bronze), with #0F172A / #475569 text.
func BuildLandingHTML() string {
	return `<!DOCTYPE html>
<html lang="ar" dir="rtl" class="scroll-smooth">
<head>
  <meta charset="UTF-8">
  <meta name="viewport" content="width=device-width, initial-scale=1.0">
  <title>فينوس — VENUS POS | نظام نقاط البيع والمحافظ الرقمية الأذكى في العراق</title>
  <meta name="description" content="نظام نقاط البيع والمحافظ الرقمية الأذكى في العراق: بيع الشرائح، البطاقات الرقمية المشفرة، الديون والأقساط مع تذكير واتساب، الطباعة الحرارية، والمحفظة مع زين كاش.">
  <meta name="theme-color" content="#2EC4B6">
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
              DEFAULT: '#2EC4B6',
              dark: '#1FA396',
              light: '#CBF3F0',
              surface: '#FFFFFF',
              accent: '#FF9F1C',
              accentDark: '#E58A0B',
              bronze: '#FFBF69',
            }
          },
          fontFamily: { sans: ['Cairo', 'sans-serif'] }
        }
      }
    }
  </script>
  <style>
    * { font-family: 'Cairo', sans-serif; }
    .hero-grid {
      background-image: radial-gradient(rgba(46, 196, 182, 0.18) 1px, transparent 1px);
      background-size: 24px 24px;
    }
  </style>
</head>
<body class="bg-white text-[#0F172A] antialiased selection:bg-[#CBF3F0] selection:text-[#0F172A]">

  <!-- STICKY NAVBAR -->
  <header class="sticky top-0 z-40 bg-white/90 backdrop-blur-lg border-b border-[#CBF3F0]">
    <div class="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 h-[72px] flex items-center justify-between gap-4">
      <a href="/" class="flex items-center gap-3 group">
        <div class="w-11 h-11 rounded-2xl bg-white ring-1 ring-[#CBF3F0] shadow-sm p-0.5 flex-shrink-0 group-hover:scale-105 transition-transform">
          ` + GetVenusLogoSVG("w-full h-full") + `
        </div>
        <div class="leading-tight">
          <span class="block text-base sm:text-lg font-black text-[#0F172A]">فينوس</span>
          <span class="block text-[10px] font-extrabold tracking-widest text-[#1FA396]">VENUS POS</span>
        </div>
      </a>

      <nav class="hidden md:flex items-center gap-7 text-sm font-bold text-[#475569]">
        <a href="#features" class="hover:text-[#2EC4B6] transition-colors">المميزات</a>
        <a href="#pricing" class="hover:text-[#2EC4B6] transition-colors">الباقات والأسعار</a>
        <a href="/download" class="hover:text-[#FF9F1C] transition-colors">تحميل التطبيق</a>
        <a href="https://wa.me/9647874500747" target="_blank" rel="noopener" class="hover:text-[#2EC4B6] transition-colors">الدعم الفني</a>
      </nav>

      <div class="hidden sm:flex items-center gap-2.5">
        <a href="/download" class="px-4 py-2 rounded-xl bg-[#FF9F1C] hover:bg-[#E58A0B] text-white text-xs sm:text-sm font-extrabold shadow-sm shadow-[#FF9F1C]/25 transition flex items-center gap-2">
          ` + LucideIcon("download", "w-[18px] h-[18px]") + `
          <span>تحميل التطبيق</span>
        </a>
        <a href="/console" class="px-4 py-2 rounded-xl bg-[#CBF3F0]/60 hover:bg-[#CBF3F0] text-[#0F172A] border border-[#2EC4B6]/30 text-xs sm:text-sm font-extrabold transition flex items-center gap-2">
          <span class="text-[#1FA396]">` + LucideIcon("shield-check", "w-[18px] h-[18px]") + `</span>
          <span>لوحة الإدارة</span>
        </a>
      </div>

      <button type="button" onclick="toggleMobileNav()" aria-label="القائمة" class="md:hidden p-2.5 rounded-xl bg-[#CBF3F0]/50 text-[#0F172A] hover:bg-[#CBF3F0] transition">
        <span id="mobile-menu-icon">` + LucideIcon("menu", "w-5 h-5") + `</span>
      </button>
    </div>

    <!-- Mobile Menu -->
    <div id="mobile-nav" class="hidden md:hidden border-t border-[#CBF3F0] bg-white px-4 py-4 space-y-2.5 shadow-lg">
      <a href="#features" onclick="toggleMobileNav()" class="block px-4 py-2.5 rounded-xl text-sm font-bold text-[#475569] hover:bg-[#CBF3F0]/40">المميزات</a>
      <a href="#pricing" onclick="toggleMobileNav()" class="block px-4 py-2.5 rounded-xl text-sm font-bold text-[#475569] hover:bg-[#CBF3F0]/40">الباقات والأسعار</a>
      <a href="/download" class="block px-4 py-2.5 rounded-xl text-sm font-extrabold bg-[#FF9F1C] text-white text-center">تحميل التطبيق (APK)</a>
      <a href="/console" class="block px-4 py-2.5 rounded-xl text-sm font-extrabold bg-[#2EC4B6] text-white text-center">دخول لوحة الإدارة</a>
    </div>
  </header>

  <!-- HERO SECTION -->
  <section class="relative overflow-hidden bg-white hero-grid">
    <div class="pointer-events-none absolute -top-24 -right-24 w-[420px] h-[420px] rounded-full bg-[#CBF3F0]/70 blur-3xl"></div>
    <div class="pointer-events-none absolute bottom-0 -left-24 w-[380px] h-[380px] rounded-full bg-[#FFBF69]/25 blur-3xl"></div>

    <div class="relative max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 py-14 sm:py-20 lg:py-24">
      <div class="grid lg:grid-cols-12 gap-12 items-center">
        <!-- Right Column: Headline & CTAs -->
        <div class="lg:col-span-7 space-y-7 text-center lg:text-right">
          <div class="inline-flex items-center gap-2.5 px-4 py-1.5 rounded-full bg-[#CBF3F0]/70 border border-[#2EC4B6]/30 text-[#0F172A] text-xs font-extrabold">
            <span class="w-2 h-2 rounded-full bg-[#2EC4B6] animate-pulse"></span>
            <span>منصة فينوس المتكاملة لنقاط البيع والتجار في العراق</span>
          </div>

          <h1 class="text-3xl sm:text-5xl lg:text-[54px] font-black text-[#0F172A] leading-[1.22] tracking-tight">
            نظام نقاط البيع
            <span class="text-[#2EC4B6]">والمحافظ الرقمية</span>
            الأذكى في العراق
          </h1>

          <p class="text-base sm:text-lg font-medium text-[#475569] leading-relaxed max-w-2xl mx-auto lg:mx-0">
            أدِر مبيعات الشرائح، خزنة البطاقات الرقمية المشفرة، الديون والأقساط، الطباعة الحرارية، ومحفظتك المالية عبر زين كاش من تطبيق واحد سريع وآمن مع مزامنة لحظية.
          </p>

          <div class="flex flex-col sm:flex-row items-center justify-center lg:justify-start gap-3.5 pt-2">
            <a href="/download" class="w-full sm:w-auto px-7 py-4 rounded-2xl bg-[#FF9F1C] hover:bg-[#E58A0B] text-white font-black text-sm sm:text-base shadow-lg shadow-[#FF9F1C]/25 hover:-translate-y-0.5 transition-all flex items-center justify-center gap-2.5">
              ` + LucideIcon("download", "w-[18px] h-[18px]") + `
              <span>تحميل التطبيق</span>
            </a>
            <a href="/console" class="w-full sm:w-auto px-7 py-4 rounded-2xl bg-[#2EC4B6] hover:bg-[#1FA396] text-white font-black text-sm sm:text-base shadow-lg shadow-[#2EC4B6]/25 hover:-translate-y-0.5 transition-all flex items-center justify-center gap-2.5">
              ` + LucideIcon("layout-dashboard", "w-[18px] h-[18px]") + `
              <span>دخول لوحة الإدارة</span>
            </a>
          </div>

          <div class="flex flex-wrap items-center justify-center lg:justify-start gap-x-6 gap-y-2 pt-3 text-xs sm:text-sm font-bold text-[#475569]">
            <span class="inline-flex items-center gap-2"><span class="text-[#2EC4B6]">` + LucideIcon("check-circle", "w-4 h-4") + `</span>يعمل باللغة العربية بالكامل</span>
            <span class="inline-flex items-center gap-2"><span class="text-[#2EC4B6]">` + LucideIcon("check-circle", "w-4 h-4") + `</span>أسعار بالدينار العراقي (د.ع)</span>
            <span class="inline-flex items-center gap-2"><span class="text-[#FF9F1C]">` + LucideIcon("check-circle", "w-4 h-4") + `</span>دعم فني مباشر عبر واتساب</span>
          </div>
        </div>

        <!-- Left Column: Live POS Capability Showcase Card -->
        <div class="lg:col-span-5">
          <div class="bg-white rounded-[32px] border border-[#CBF3F0] shadow-[0_24px_60px_-15px_rgba(46,196,182,0.22)] p-6 sm:p-7 space-y-5">
            <div class="flex items-center justify-between border-b border-slate-100 pb-4">
              <div class="flex items-center gap-3">
                <div class="w-12 h-12 rounded-2xl bg-[#CBF3F0]/50 p-1 flex-shrink-0">
                  ` + GetVenusLogoSVG("w-full h-full") + `
                </div>
                <div>
                  <h2 class="font-black text-[#0F172A] text-base">VENUS POS</h2>
                  <p class="text-xs font-semibold text-[#475569]">لوحة نقطة بيع ذكية ومحمية</p>
                </div>
              </div>
              <span class="inline-flex items-center gap-1.5 px-3 py-1 rounded-full bg-[#CBF3F0] text-[#0F172A] text-[11px] font-black">
                <span class="w-1.5 h-1.5 rounded-full bg-[#1FA396]"></span>
                مباشر
              </span>
            </div>

            <div class="space-y-3">
              <div class="flex items-center justify-between gap-3 p-3.5 rounded-2xl bg-[#CBF3F0]/30 border border-[#CBF3F0]">
                <div class="flex items-center gap-3">
                  <div class="w-10 h-10 rounded-xl bg-[#2EC4B6] text-white flex items-center justify-center flex-shrink-0">
                    ` + LucideIcon("credit-card", "w-5 h-5") + `
                  </div>
                  <div>
                    <div class="text-sm font-extrabold text-[#0F172A]">بيع شريحة + مسح الباركود</div>
                    <div class="text-[11px] font-semibold text-[#475569]">حساب تلقائي للتكلفة والربح الصافي</div>
                  </div>
                </div>
                <span class="text-[#1FA396]">` + LucideIcon("chevron-left", "w-4 h-4") + `</span>
              </div>

              <div class="flex items-center justify-between gap-3 p-3.5 rounded-2xl bg-[#FFBF69]/20 border border-[#FFBF69]/60">
                <div class="flex items-center gap-3">
                  <div class="w-10 h-10 rounded-xl bg-[#FF9F1C] text-white flex items-center justify-center flex-shrink-0">
                    ` + LucideIcon("key-round", "w-5 h-5") + `
                  </div>
                  <div>
                    <div class="text-sm font-extrabold text-[#0F172A]">سحب بطاقة رقمية مشفرة</div>
                    <div class="text-[11px] font-semibold text-[#475569]">خزنة ذرية تمنع التكرار وتدعم الطباعة</div>
                  </div>
                </div>
                <span class="text-[#E58A0B]">` + LucideIcon("chevron-left", "w-4 h-4") + `</span>
              </div>

              <div class="flex items-center justify-between gap-3 p-3.5 rounded-2xl bg-slate-50 border border-slate-200/80">
                <div class="flex items-center gap-3">
                  <div class="w-10 h-10 rounded-xl bg-[#2EC4B6]/15 text-[#1FA396] flex items-center justify-center flex-shrink-0">
                    ` + LucideIcon("wallet", "w-5 h-5") + `
                  </div>
                  <div>
                    <div class="text-sm font-extrabold text-[#0F172A]">دفع وتغذية زين كاش</div>
                    <div class="text-[11px] font-semibold text-[#475569]">عزل صارم بين المحفظة والاشتراكات</div>
                  </div>
                </div>
                <span class="text-slate-400">` + LucideIcon("chevron-left", "w-4 h-4") + `</span>
              </div>

              <div class="flex items-center justify-between gap-3 p-3.5 rounded-2xl bg-slate-50 border border-slate-200/80">
                <div class="flex items-center gap-3">
                  <div class="w-10 h-10 rounded-xl bg-[#FFBF69]/35 text-[#B45309] flex items-center justify-center flex-shrink-0">
                    ` + LucideIcon("message-circle", "w-5 h-5") + `
                  </div>
                  <div>
                    <div class="text-sm font-extrabold text-[#0F172A]">تذكير ديون واتساب</div>
                    <div class="text-[11px] font-semibold text-[#475569]">جدولة الأقساط ومشاركة وصل التسديد كصورة</div>
                  </div>
                </div>
                <span class="text-slate-400">` + LucideIcon("chevron-left", "w-4 h-4") + `</span>
              </div>
            </div>

            <div class="grid grid-cols-3 gap-2.5 pt-2 text-center">
              <div class="p-3 rounded-2xl bg-[#CBF3F0]/35 border border-[#CBF3F0]">
                <div class="text-lg font-black text-[#0F172A]">24/7</div>
                <div class="text-[10px] font-bold text-[#475569]">مزامنة سحابية</div>
              </div>
              <div class="p-3 rounded-2xl bg-[#FFBF69]/20 border border-[#FFBF69]/50">
                <div class="text-lg font-black text-[#0F172A]">IQD</div>
                <div class="text-[10px] font-bold text-[#475569]">دقة مالية صحيحة</div>
              </div>
              <div class="p-3 rounded-2xl bg-[#CBF3F0]/35 border border-[#CBF3F0]">
                <div class="text-lg font-black text-[#0F172A]">SSL</div>
                <div class="text-[10px] font-bold text-[#475569]">حماية وتشفير</div>
              </div>
            </div>
          </div>
        </div>
      </div>
    </div>
  </section>

  <!-- CORE FEATURES GRID -->
  <section id="features" class="py-16 sm:py-24 bg-[#F8FAFC] border-y border-slate-100">
    <div class="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 space-y-12">
      <div class="text-center max-w-2xl mx-auto space-y-3">
        <span class="inline-flex items-center gap-2 px-3.5 py-1 rounded-full bg-[#CBF3F0] text-[#0F172A] text-xs font-extrabold">
          <span class="text-[#1FA396]">` + LucideIcon("sparkles", "w-4 h-4") + `</span>
          مميزات تشغيلية حقيقية
        </span>
        <h2 class="text-2xl sm:text-4xl font-black text-[#0F172A]">كل ما تحتاجه نقطة البيع في مكان واحد</h2>
        <p class="text-sm sm:text-base font-medium text-[#475569]">
          أدوات عملية مصممة خصيصاً لوكلاء الاتصالات ومحلات الهواتف ونقاط البيع العراقية.
        </p>
      </div>

      <div class="grid sm:grid-cols-2 lg:grid-cols-3 gap-6">
        <div class="bg-white rounded-3xl p-6 border border-slate-200/80 hover:border-[#2EC4B6] shadow-sm hover:shadow-md transition space-y-4">
          <div class="w-12 h-12 rounded-2xl bg-[#CBF3F0] text-[#1FA396] flex items-center justify-center">
            ` + LucideIcon("credit-card", "w-6 h-6") + `
          </div>
          <h3 class="text-lg font-black text-[#0F172A]">بيع الشرائح وإدارة المخزون</h3>
          <p class="text-sm font-medium text-[#475569] leading-relaxed">
            إدخال دفعات الشرائح عبر مسح الباركود بالكاميرا، تتبع الحالة والمخزون، وحساب صافي الأرباح والعمولات تلقائياً في كل عملية بيع.
          </p>
        </div>

        <div class="bg-white rounded-3xl p-6 border border-slate-200/80 hover:border-[#FF9F1C] shadow-sm hover:shadow-md transition space-y-4">
          <div class="w-12 h-12 rounded-2xl bg-[#FFBF69]/35 text-[#E58A0B] flex items-center justify-center">
            ` + LucideIcon("lock", "w-6 h-6") + `
          </div>
          <h3 class="text-lg font-black text-[#0F172A]">البطاقات الرقمية المشفرة</h3>
          <p class="text-sm font-medium text-[#475569] leading-relaxed">
            خزنة آمنة لكروت الاتصالات والإنترنت الضوئي والألعاب بتشفير كامل وسحب ذري يضمن عدم تكرار أي كود بين المشتركين.
          </p>
        </div>

        <div class="bg-white rounded-3xl p-6 border border-slate-200/80 hover:border-[#2EC4B6] shadow-sm hover:shadow-md transition space-y-4">
          <div class="w-12 h-12 rounded-2xl bg-[#CBF3F0] text-[#1FA396] flex items-center justify-center">
            ` + LucideIcon("receipt-text", "w-6 h-6") + `
          </div>
          <h3 class="text-lg font-black text-[#0F172A]">الديون والأقساط مع تذكير واتساب</h3>
          <p class="text-sm font-medium text-[#475569] leading-relaxed">
            إنشاء عقود بيع بالأقساط، تسجيل الدفعات بدقة، إصدار وصل تسديد رقمي كصورة قابلة للحفظ والمشاركة، وإرسال تذكير مباشر للعميل عبر واتساب.
          </p>
        </div>

        <div class="bg-white rounded-3xl p-6 border border-slate-200/80 hover:border-[#FF9F1C] shadow-sm hover:shadow-md transition space-y-4">
          <div class="w-12 h-12 rounded-2xl bg-[#FFBF69]/35 text-[#E58A0B] flex items-center justify-center">
            ` + LucideIcon("printer", "w-6 h-6") + `
          </div>
          <h3 class="text-lg font-black text-[#0F172A]">طباعة الوصولات الحرارية</h3>
          <p class="text-sm font-medium text-[#475569] leading-relaxed">
            ربط مباشر مع الطابعات الحرارية اللاسلكية، استوديو تخصيص ترويسة وتذييل الوصل باسم المحل، وطباعة تقارير الإغلاق اليومية.
          </p>
        </div>

        <div class="bg-white rounded-3xl p-6 border border-slate-200/80 hover:border-[#2EC4B6] shadow-sm hover:shadow-md transition space-y-4">
          <div class="w-12 h-12 rounded-2xl bg-[#CBF3F0] text-[#1FA396] flex items-center justify-center">
            ` + LucideIcon("wallet", "w-6 h-6") + `
          </div>
          <h3 class="text-lg font-black text-[#0F172A]">المحفظة المالية وزين كاش</h3>
          <p class="text-sm font-medium text-[#475569] leading-relaxed">
            دفتر أستاذ مزدوج القيد لكل حركة مالية، تغذية فورية للمحفظة وتفعيل الباقات عبر زين كاش مع عزل كامل ومنع التكرار.
          </p>
        </div>

        <div class="bg-white rounded-3xl p-6 border border-slate-200/80 hover:border-[#FF9F1C] shadow-sm hover:shadow-md transition space-y-4">
          <div class="w-12 h-12 rounded-2xl bg-[#FFBF69]/35 text-[#E58A0B] flex items-center justify-center">
            ` + LucideIcon("upload-cloud", "w-6 h-6") + `
          </div>
          <h3 class="text-lg font-black text-[#0F172A]">مزامنة فورية ونسخ احتياطي</h3>
          <p class="text-sm font-medium text-[#475569] leading-relaxed">
            تحديثات لحظية، حفظ محلي سريع، وتصدير تقارير شاملة ونسخ احتياطي كامل بضغطة زر.
          </p>
        </div>
      </div>
    </div>
  </section>

  <!-- PRICING SECTION (Hydrated from GET /api/subscriptions/plans) -->
  <section id="pricing" class="py-16 sm:py-24 bg-white">
    <div class="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 space-y-12">
      <div class="text-center max-w-2xl mx-auto space-y-3">
        <span class="inline-flex items-center gap-2 px-3.5 py-1 rounded-full bg-[#FFBF69]/35 text-[#0F172A] text-xs font-extrabold">
          <span class="text-[#FF9F1C]">` + LucideIcon("crown", "w-4 h-4") + `</span>
          باقات اشتراك مرنة وواضحة
        </span>
        <h2 class="text-2xl sm:text-4xl font-black text-[#0F172A]">اختر الباقة المناسبة لنقطة بيعك</h2>
        <p class="text-sm sm:text-base font-medium text-[#475569]">
          جميع الباقات بالدينار العراقي وتشمل المزامنة السحابية والتحديثات المستمرة والدعم الفني.
        </p>
      </div>

      <div id="pricing-grid" class="grid md:grid-cols-3 gap-6 lg:gap-8 items-stretch">
        <!-- Pre-rendered fallback cards synced with live DB defaults -->
        <div class="rounded-3xl border border-slate-200 bg-white p-7 flex flex-col justify-between shadow-sm">
          <div class="space-y-4">
            <div class="flex items-center justify-between">
              <h3 class="text-xl font-black text-[#0F172A]">سوبر اقتصادي</h3>
              <span class="px-3 py-1 rounded-full text-[11px] font-extrabold bg-[#CBF3F0] text-[#0F172A]">الأوفر</span>
            </div>
            <div class="flex items-baseline gap-1.5">
              <span class="text-3xl font-black text-[#2EC4B6]">15,000 د.ع</span>
            </div>
            <p class="text-xs font-bold text-[#475569]">المدة: 30 يوم</p>
            <ul class="space-y-2.5 text-sm font-semibold text-[#475569] pt-3 border-t border-slate-100">
              <li class="flex items-center gap-2"><span class="text-[#2EC4B6]">` + LucideIcon("check", "w-4 h-4") + `</span><span>بيع الشرائح والبطاقات الرقمية</span></li>
              <li class="flex items-center gap-2"><span class="text-[#2EC4B6]">` + LucideIcon("check", "w-4 h-4") + `</span><span>إدارة الديون والأقساط</span></li>
              <li class="flex items-center gap-2"><span class="text-[#2EC4B6]">` + LucideIcon("check", "w-4 h-4") + `</span><span>الطباعة الحرارية والمزامنة الفورية</span></li>
            </ul>
          </div>
          <a href="/download" class="mt-7 w-full py-3 rounded-2xl bg-[#CBF3F0]/70 hover:bg-[#2EC4B6] text-[#0F172A] hover:text-white font-extrabold text-sm text-center transition">ابدأ الآن</a>
        </div>

        <div class="rounded-3xl border-2 border-[#FF9F1C] bg-white p-7 flex flex-col justify-between shadow-xl shadow-[#FF9F1C]/10 relative">
          <div class="space-y-4">
            <div class="flex items-center justify-between">
              <h3 class="text-xl font-black text-[#0F172A]">بلص</h3>
              <span class="px-3 py-1 rounded-full text-[11px] font-extrabold bg-[#FF9F1C] text-white">الأكثر شعبية</span>
            </div>
            <div class="flex items-baseline gap-1.5">
              <span class="text-3xl font-black text-[#FF9F1C]">55,000 د.ع</span>
            </div>
            <p class="text-xs font-bold text-[#475569]">المدة: 180 يوم</p>
            <ul class="space-y-2.5 text-sm font-semibold text-[#475569] pt-3 border-t border-slate-100">
              <li class="flex items-center gap-2"><span class="text-[#FF9F1C]">` + LucideIcon("check", "w-4 h-4") + `</span><span>كافة مميزات الباقة الاقتصادية</span></li>
              <li class="flex items-center gap-2"><span class="text-[#FF9F1C]">` + LucideIcon("check", "w-4 h-4") + `</span><span>نسخ احتياطي وتصدير تقارير متقدم</span></li>
              <li class="flex items-center gap-2"><span class="text-[#FF9F1C]">` + LucideIcon("check", "w-4 h-4") + `</span><span>أولوية الدعم الفني عبر واتساب</span></li>
            </ul>
          </div>
          <a href="/download" class="mt-7 w-full py-3 rounded-2xl bg-[#FF9F1C] hover:bg-[#E58A0B] text-white font-extrabold text-sm text-center shadow-md shadow-[#FF9F1C]/20 transition">حمّل واشترك</a>
        </div>

        <div class="rounded-3xl border border-[#CBF3F0] bg-[#CBF3F0]/20 p-7 flex flex-col justify-between shadow-sm">
          <div class="space-y-4">
            <div class="flex items-center justify-between">
              <h3 class="text-xl font-black text-[#0F172A]">أعمال</h3>
              <span class="px-3 py-1 rounded-full text-[11px] font-extrabold bg-[#2EC4B6] text-white">أفضل قيمة</span>
            </div>
            <div class="flex items-baseline gap-1.5">
              <span class="text-3xl font-black text-[#0F172A]">125,000 د.ع</span>
            </div>
            <p class="text-xs font-bold text-[#475569]">المدة: 365 يوم</p>
            <ul class="space-y-2.5 text-sm font-semibold text-[#475569] pt-3 border-t border-[#CBF3F0]">
              <li class="flex items-center gap-2"><span class="text-[#1FA396]">` + LucideIcon("check", "w-4 h-4") + `</span><span>تشغيل كامل لمدة سنة بأقل تكلفة</span></li>
              <li class="flex items-center gap-2"><span class="text-[#1FA396]">` + LucideIcon("check", "w-4 h-4") + `</span><span>محفظة رقمية وإدارة مالية شاملة</span></li>
              <li class="flex items-center gap-2"><span class="text-[#1FA396]">` + LucideIcon("check", "w-4 h-4") + `</span><span>دعم مخصص لنقاط البيع الكبيرة</span></li>
            </ul>
          </div>
          <a href="/download" class="mt-7 w-full py-3 rounded-2xl bg-[#2EC4B6] hover:bg-[#1FA396] text-white font-extrabold text-sm text-center transition">اختيار الباقة السنوية</a>
        </div>
      </div>

      <p id="pricing-sync-note" class="text-center text-xs font-semibold text-[#475569]">
        يمكنك تفعيل الاشتراك مباشرة من داخل التطبيق عبر زين كاش أو رمز التفعيل.
      </p>
    </div>
  </section>

  <!-- CTA STRIP -->
  <section class="py-12 px-4 sm:px-6 lg:px-8">
    <div class="max-w-6xl mx-auto rounded-[32px] bg-[#2EC4B6] p-8 sm:p-12 text-white shadow-xl shadow-[#2EC4B6]/20 relative overflow-hidden">
      <div class="pointer-events-none absolute -top-16 -left-16 w-64 h-64 rounded-full bg-[#FFBF69]/25 blur-2xl"></div>
      <div class="relative flex flex-col lg:flex-row items-center justify-between gap-6 text-center lg:text-right">
        <div class="space-y-2">
          <h2 class="text-2xl sm:text-3xl font-black">جاهز لتطوير نقطة بيعك اليوم؟</h2>
          <p class="text-sm sm:text-base font-medium text-white/90">حمّل تطبيق فينوس على هاتف الأندرويد وابدأ البيع والتنظيم خلال دقائق.</p>
        </div>
        <div class="flex flex-col sm:flex-row items-center gap-3 w-full lg:w-auto">
          <a href="/download" class="w-full sm:w-auto px-6 py-3.5 rounded-2xl bg-[#FF9F1C] hover:bg-[#E58A0B] text-white font-black text-sm shadow-lg transition flex items-center justify-center gap-2">
            ` + LucideIcon("download", "w-[18px] h-[18px]") + `
            <span>تحميل التطبيق للأندرويد</span>
          </a>
          <a href="https://wa.me/9647874500747" target="_blank" rel="noopener" class="w-full sm:w-auto px-6 py-3.5 rounded-2xl bg-white hover:bg-[#CBF3F0] text-[#0F172A] font-black text-sm transition flex items-center justify-center gap-2">
            <span class="text-[#1FA396]">` + LucideIcon("message-circle", "w-[18px] h-[18px]") + `</span>
            <span>تواصل واتساب</span>
          </a>
        </div>
      </div>
    </div>
  </section>

  <!-- FOOTER -->
  <footer class="bg-[#0F172A] text-white pt-14 pb-8 mt-8">
    <div class="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8">
      <div class="grid sm:grid-cols-2 lg:grid-cols-4 gap-8 pb-10 border-b border-white/10">
        <div class="space-y-4 lg:col-span-2">
          <div class="flex items-center gap-3">
            <div class="w-11 h-11 rounded-2xl bg-white p-0.5">
              ` + GetVenusLogoSVG("w-full h-full") + `
            </div>
            <div>
              <div class="font-black text-lg leading-tight">فينوس — VENUS POS</div>
              <div class="text-xs font-bold text-[#2EC4B6]">urukiq.com</div>
            </div>
          </div>
          <p class="text-sm text-slate-300 max-w-md leading-relaxed">
            منصة نقاط البيع والمحافظ الرقمية المصممة لنقاط البيع ووكلاء الاتصالات في العراق مع حماية عالية ومزامنة لحظية.
          </p>
        </div>

        <div class="space-y-3">
          <h4 class="font-black text-sm text-[#FFBF69]">روابط سريعة</h4>
          <ul class="space-y-2 text-sm text-slate-300 font-semibold">
            <li><a href="/" class="hover:text-[#2EC4B6] transition">الصفحة الرئيسية</a></li>
            <li><a href="/download" class="hover:text-[#FF9F1C] transition">مركز تحميل التطبيق</a></li>
            <li><a href="/console" class="hover:text-[#2EC4B6] transition">دخول لوحة الإدارة</a></li>
            <li><a href="#pricing" class="hover:text-[#2EC4B6] transition">الباقات والأسعار</a></li>
          </ul>
        </div>

        <div class="space-y-3">
          <h4 class="font-black text-sm text-[#FFBF69]">الدعم والتواصل</h4>
          <ul class="space-y-2.5 text-sm text-slate-300 font-semibold">
            <li>
              <a href="https://wa.me/9647874500747" target="_blank" rel="noopener" class="inline-flex items-center gap-2 hover:text-[#2EC4B6] transition" dir="ltr">
                <span class="text-[#2EC4B6]">` + LucideIcon("message-circle", "w-4 h-4") + `</span>
                <span>+964 787 450 0747</span>
              </a>
            </li>
            <li>
              <span class="inline-flex items-center gap-2 text-slate-400">
                <span class="text-[#2EC4B6]">` + LucideIcon("globe", "w-4 h-4") + `</span>
                <span>v.urukiq.com</span>
              </span>
            </li>
          </ul>
        </div>
      </div>

      <div class="pt-6 flex flex-col sm:flex-row items-center justify-between gap-3 text-xs font-semibold text-slate-400">
        <span>© 2026 VENUS POS — جميع الحقوق محفوظة لـ urukiq.com</span>
        <span class="text-[#CBF3F0]/80">مدعوم بمحرك Go و PostgreSQL</span>
      </div>
    </div>
  </footer>

  <script>
    function toggleMobileNav() {
      const nav = document.getElementById('mobile-nav');
      const icon = document.getElementById('mobile-menu-icon');
      if (!nav) return;
      const hidden = nav.classList.toggle('hidden');
      if (icon) icon.innerHTML = hidden ? ` + "`" + LucideIcon("menu", "w-5 h-5") + "`" + ` : ` + "`" + LucideIcon("x", "w-5 h-5") + "`" + `;
    }

    function escapeHtml(str) {
      if (str === undefined || str === null) return '';
      return String(str)
        .replace(/&/g, '&amp;')
        .replace(/</g, '&lt;')
        .replace(/>/g, '&gt;')
        .replace(/"/g, '&quot;')
        .replace(/'/g, '&#39;');
    }

    function formatIQD(amount) {
      const n = Math.round(Number(amount) || 0);
      return n.toLocaleString('en-US') + ' د.ع';
    }

    async function hydrateLivePlans() {
      try {
        const res = await fetch('/api/subscriptions/plans', { headers: { 'Accept': 'application/json' } });
        if (!res.ok) return;
        const data = await res.json();
        if (!data || !Array.isArray(data.plans) || data.plans.length === 0) return;

        const grid = document.getElementById('pricing-grid');
        if (!grid) return;

        const perksByKey = {
          super_economy: ['بيع الشرائح والبطاقات الرقمية', 'إدارة الديون والأقساط', 'الطباعة الحرارية والمزامنة الفورية'],
          plus: ['كافة مميزات الباقة الاقتصادية', 'نسخ احتياطي وتصدير تقارير متقدم', 'أولوية الدعم الفني عبر واتساب'],
          business: ['تشغيل كامل لمدة سنة بأقل تكلفة', 'محفظة رقمية وإدارة مالية شاملة', 'دعم مخصص لنقاط البيع الكبيرة']
        };

        grid.innerHTML = data.plans.map((p, idx) => {
          const isPopular = p.plan_key === 'plus' || (data.plans.length === 3 && idx === 1);
          const isAnnual = p.plan_key === 'business' || Number(p.duration_days) >= 360;
          const discount = Math.round(Number(p.discount_percent) || 0);
          const price = Math.round(Number(p.price_iqd) || 0);
          const orig = Math.round(Number(p.original_price_iqd) || 0);
          const days = Math.round(Number(p.duration_days) || 30);
          const perks = perksByKey[p.plan_key] || ['كافة مميزات نظام VENUS POS', 'مزامنة سحابية فورية', 'دعم فني عبر واتساب'];

          const cardClass = isPopular
            ? 'rounded-3xl border-2 border-[#FF9F1C] bg-white p-7 flex flex-col justify-between shadow-xl shadow-[#FF9F1C]/10 relative'
            : (isAnnual
              ? 'rounded-3xl border border-[#CBF3F0] bg-[#CBF3F0]/20 p-7 flex flex-col justify-between shadow-sm'
              : 'rounded-3xl border border-slate-200 bg-white p-7 flex flex-col justify-between shadow-sm');

          const badgeClass = isPopular
            ? 'bg-[#FF9F1C] text-white'
            : (isAnnual ? 'bg-[#2EC4B6] text-white' : 'bg-[#CBF3F0] text-[#0F172A]');

          const priceClass = isPopular ? 'text-[#FF9F1C]' : (isAnnual ? 'text-[#0F172A]' : 'text-[#2EC4B6]');
          const checkClass = isPopular ? 'text-[#FF9F1C]' : (isAnnual ? 'text-[#1FA396]' : 'text-[#2EC4B6]');
          const btnClass = isPopular
            ? 'bg-[#FF9F1C] hover:bg-[#E58A0B] text-white shadow-md shadow-[#FF9F1C]/20'
            : (isAnnual
              ? 'bg-[#2EC4B6] hover:bg-[#1FA396] text-white'
              : 'bg-[#CBF3F0]/70 hover:bg-[#2EC4B6] text-[#0F172A] hover:text-white');

          const badgeText = escapeHtml(p.badge_text || (discount > 0 ? ('خصم ' + discount + '%') : 'متاحة'));
          const origHtml = (discount > 0 && orig > price)
            ? '<span class="text-sm font-bold text-slate-400 line-through">' + formatIQD(orig) + '</span>'
            : '';
          const discBadge = discount > 0
            ? '<span class="px-2 py-0.5 rounded-lg bg-[#FFBF69]/40 text-[#0F172A] text-[10px] font-black">-' + discount + '%</span>'
            : '';

          return '<div class="' + cardClass + '">' +
            '<div class="space-y-4">' +
              '<div class="flex items-center justify-between gap-2">' +
                '<h3 class="text-xl font-black text-[#0F172A]">' + escapeHtml(p.title) + '</h3>' +
                '<span class="px-3 py-1 rounded-full text-[11px] font-extrabold ' + badgeClass + '">' + badgeText + '</span>' +
              '</div>' +
              '<div class="flex items-baseline flex-wrap gap-2">' +
                '<span class="text-3xl font-black ' + priceClass + '">' + formatIQD(price) + '</span>' +
                origHtml + discBadge +
              '</div>' +
              '<p class="text-xs font-bold text-[#475569]">المدة: ' + days + ' يوم</p>' +
              '<ul class="space-y-2.5 text-sm font-semibold text-[#475569] pt-3 border-t ' + (isAnnual ? 'border-[#CBF3F0]' : 'border-slate-100') + '">' +
                perks.map(pk => '<li class="flex items-center gap-2"><span class="' + checkClass + '">' + ` + "`" + LucideIcon("check", "w-4 h-4") + "`" + ` + '</span><span>' + escapeHtml(pk) + '</span></li>').join('') +
              '</ul>' +
            '</div>' +
            '<a href="/download" class="mt-7 w-full py-3 rounded-2xl font-extrabold text-sm text-center transition ' + btnClass + '">ابدأ الآن</a>' +
          '</div>';
        }).join('');
      } catch (e) {
        // Keep pre-rendered default cards cleanly if API is unreachable
      }
    }

    hydrateLivePlans();
  </script>
</body>
</html>
`
}
