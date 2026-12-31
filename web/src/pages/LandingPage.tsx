import { useEffect, useState } from 'react';
import {
  CheckCircle2,
  CreditCard,
  Download,
  Lock,
  MessageCircle,
  Printer,
  RefreshCw,
  ShieldCheck,
  Smartphone,
  Wallet,
} from 'lucide-react';
import { apiRequest, formatIQD } from '../lib/api';
import {
  GlidingTabBar,
  LiquidHeartButton,
  MagneticButton,
  SkeletonHandoff,
  VelocityTiltCard,
} from '../components/MicroInteractions';

interface Plan {
  plan_key: string;
  name_ar: string;
  duration_days: number;
  price_iqd: number;
  badge_ar: string;
  features_ar: string[];
}

const FALLBACK_PLANS: Plan[] = [
  {
    plan_key: 'super_economy',
    name_ar: 'سوبر اقتصادي',
    duration_days: 30,
    price_iqd: 15000,
    badge_ar: 'شهري',
    features_ar: [
      'إدارة الديون والأقساط غير المحدودة',
      'بيع الخطوط والمخزون والمصاريف اليومية',
      'مزامنة سحابية آمنة وطباعة حرارية',
    ],
  },
  {
    plan_key: 'plus',
    name_ar: 'بلص',
    duration_days: 180,
    price_iqd: 55000,
    badge_ar: 'الأكثر طلباً',
    features_ar: [
      'جميع مزايا الباقة الاقتصادية',
      'خصم كبير لمدة 6 أشهر كاملة',
      'أولوية في الدعم الفني والتحديثات',
    ],
  },
  {
    plan_key: 'business',
    name_ar: 'أعمال',
    duration_days: 365,
    price_iqd: 125000,
    badge_ar: 'سنوي مميز',
    features_ar: [
      'جميع مزايا بلص لمدة سنة كاملة',
      'تقارير أرباح ومصاريف تفصيلية',
      'دعم مباشر وتكامل كامل مع خزنة البطاقات',
    ],
  },
];

const FEATURES = [
  {
    icon: Smartphone,
    title: 'بيع الخطوط متعدد الشركات',
    desc: 'زين العراق، آسياسيل، وكورك مع حاسبة ربح فورية وخط أمان ومخزون ICCID بالباركود.',
  },
  {
    icon: CreditCard,
    title: 'خزنة البطاقات المشفرة',
    desc: 'تشفير كامل لرموز البطاقات بتقنية AES-256-GCM وحماية ذرية ضد الخصم أو البيع المزدوج.',
  },
  {
    icon: Wallet,
    title: 'الديون والأقساط والواتساب',
    desc: 'حفظ محلي وسحابي غير قابل للفقدان مع تذكير واتساب بضغطة واحدة وسجل دفعات موثق.',
  },
  {
    icon: Printer,
    title: 'طباعة حرارية عربية نقية',
    desc: 'رسم الوصولات كصورة أحادية اللون 58mm و 80mm دون مشاكل تقطع الحروف العربية.',
  },
  {
    icon: ShieldCheck,
    title: 'المحفظة وبوابة زين كاش',
    desc: 'فصل صارم بين شحن المحفظة وتفعيل الاشتراك مع سجل مالي غير قابل للتعديل.',
  },
  {
    icon: RefreshCw,
    title: 'مزامنة فورية ونسخ ليلي',
    desc: 'عمل كامل دون إنترنت مع نسخ احتياطي ليلي تلقائي إلى تخزين سحابي معزول.',
  },
];

export default function LandingPage() {
  const [plans, setPlans] = useState<Plan[]>(FALLBACK_PLANS);
  const [loadingPlans, setLoadingPlans] = useState(true);
  const [sectionTab, setSectionTab] = useState<'features' | 'security'>('features');
  const [loved, setLoved] = useState(false);

  useEffect(() => {
    apiRequest<{ plans: Plan[] }>('/api/v2/subscriptions/plans')
      .then((d) => {
        if (d?.plans?.length) setPlans(d.plans);
      })
      .catch(() => {})
      .finally(() => setLoadingPlans(false));
  }, []);

  return (
    <div>
      <header className="top-nav">
        <div className="container top-nav-inner">
          <a href="/" style={{ display: 'flex', alignItems: 'center', gap: 10 }}>
            <img src="/assets/venus_logo.svg" alt="VENUS" height={28} />
          </a>
          <nav className="nav-links">
            <a href="#features" className="nav-link">المزايا</a>
            <a href="#pricing" className="nav-link">الباقات</a>
            <a href="/download" className="nav-link">مركز التحميل</a>
            <a href="/console" className="btn btn-primary btn-sm">دخول لوحة الإدارة</a>
          </nav>
        </div>
      </header>

      <main>
        <section className="hero-section">
          <div className="container hero-grid">
            <div>
              <span className="badge badge-navy" style={{ marginBottom: 14 }}>
                نظام نقاط البيع والمحافظ الرقمية في العراق
              </span>
              <h1
                style={{
                  fontSize: 'clamp(28px, 4.2vw, 44px)',
                  fontWeight: 900,
                  lineHeight: 1.25,
                  margin: '0 0 16px',
                  color: 'var(--navy)',
                }}
              >
                إدارة متجرك، خطوطك، بطاقاتك، وديونك بدقة مصرفية
              </h1>
              <p
                style={{
                  fontSize: 16,
                  color: 'var(--text-muted)',
                  lineHeight: 1.7,
                  margin: '0 0 26px',
                  maxWidth: 560,
                }}
              >
                منصة متكاملة صُممت لمكاتب الاتصالات والمحافظ الرقمية في العراق. عمل فوري حتى عند انقطاع الإنترنت، تشفير كامل للبطاقات، وطباعة حرارية عربية واضحة.
              </p>
              <div style={{ display: 'flex', flexWrap: 'wrap', gap: 12, alignItems: 'center' }}>
                <MagneticButton href="/download" className="btn btn-accent">
                  <Download size={18} />
                  <span>تحميل التطبيق</span>
                </MagneticButton>
                <MagneticButton href="/console" className="btn btn-primary">
                  <Lock size={17} />
                  <span>دخول لوحة الإدارة</span>
                </MagneticButton>
                <LiquidHeartButton
                  active={loved}
                  onToggle={() => setLoved((v) => !v)}
                  label="أعجبني النظام"
                />
              </div>
            </div>

            <VelocityTiltCard className="hero-showcase">
              <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', marginBottom: 18 }}>
                <img src="/assets/venus_logo_white.svg" alt="VENUS" height={24} />
                <span className="badge" style={{ background: 'rgba(139,185,217,0.2)', color: '#fff' }}>
                  متزامن سحابياً
                </span>
              </div>
              <div style={{ fontSize: 12.5, color: '#CCE0F0', marginBottom: 4 }}>صافي أرباح اليوم</div>
              <div className="tabular" style={{ fontSize: 32, fontWeight: 900, marginBottom: 18 }}>
                {formatIQD(185000)}
              </div>
              <div style={{ display: 'grid', gridTemplateColumns: '1fr 1fr', gap: 10 }}>
                <div style={{ background: 'rgba(255,255,255,0.08)', borderRadius: 14, padding: 12 }}>
                  <div style={{ fontSize: 11.5, color: '#CCE0F0' }}>الخطوط الجاهزة</div>
                  <div className="tabular" style={{ fontSize: 20, fontWeight: 800 }}>48 خط</div>
                </div>
                <div style={{ background: 'rgba(255,255,255,0.08)', borderRadius: 14, padding: 12 }}>
                  <div style={{ fontSize: 11.5, color: '#CCE0F0' }}>نسبة التحصيل</div>
                  <div className="tabular" style={{ fontSize: 20, fontWeight: 800 }}>92%</div>
                </div>
              </div>
            </VelocityTiltCard>
          </div>
        </section>

        <section id="features" style={{ padding: '32px 0 48px' }}>
          <div className="container">
            <div style={{ display: 'flex', flexWrap: 'wrap', justifyContent: 'space-between', alignItems: 'center', gap: 12, marginBottom: 22 }}>
              <h2 style={{ margin: 0, fontSize: 24, fontWeight: 900 }}>كل ما يحتاجه متجرك في مكان واحد</h2>
              <GlidingTabBar
                items={[
                  { key: 'features', label: 'المزايا التشغيلية' },
                  { key: 'security', label: 'الأمان وحماية البيانات' },
                ]}
                active={sectionTab}
                onChange={setSectionTab}
              />
            </div>

            {sectionTab === 'features' ? (
              <div className="grid-3">
                {FEATURES.map((f) => {
                  const Icon = f.icon;
                  return (
                    <div key={f.title} className="hairline-card" style={{ padding: 20 }}>
                      <div
                        style={{
                          width: 42,
                          height: 42,
                          borderRadius: 12,
                          background: 'var(--glacier-tint)',
                          color: 'var(--navy)',
                          display: 'flex',
                          alignItems: 'center',
                          justifyContent: 'center',
                          marginBottom: 14,
                        }}
                      >
                        <Icon size={20} />
                      </div>
                      <h3 style={{ margin: '0 0 6px', fontSize: 15.5, fontWeight: 800 }}>{f.title}</h3>
                      <p style={{ margin: 0, fontSize: 13.5, color: 'var(--text-muted)', lineHeight: 1.6 }}>{f.desc}</p>
                    </div>
                  );
                })}
              </div>
            ) : (
              <div className="grid-3">
                {[
                  { title: 'حذف ناعم فقط', desc: 'لا يتم مسح أي سجل دين أو بيع أو مصروف نهائياً من قاعدة البيانات.' },
                  { title: 'منع الخصم المزدوج', desc: 'معاملات ذرية محمية بمعرف فريد لكل طلب شراء أو دفعة.' },
                  { title: 'نسخ احتياطي ليلي مشفر', desc: 'لقطات مضغوطة يومياً الساعة 03:00 صباحاً بتوقيت بغداد مع التحقق ببصمة SHA-256.' },
                ].map((s) => (
                  <div key={s.title} className="hairline-card" style={{ padding: 20 }}>
                    <ShieldCheck size={22} color="#031A31" style={{ marginBottom: 10 }} />
                    <h3 style={{ margin: '0 0 6px', fontSize: 15.5, fontWeight: 800 }}>{s.title}</h3>
                    <p style={{ margin: 0, fontSize: 13.5, color: 'var(--text-muted)', lineHeight: 1.6 }}>{s.desc}</p>
                  </div>
                ))}
              </div>
            )}
          </div>
        </section>

        <section id="pricing" style={{ padding: '24px 0 64px' }}>
          <div className="container">
            <h2 style={{ margin: '0 0 8px', fontSize: 24, fontWeight: 900, textAlign: 'center' }}>باقات الاشتراك الرسمية</h2>
            <p style={{ margin: '0 0 28px', color: 'var(--text-muted)', textAlign: 'center', fontSize: 14 }}>
              تبدأ كل حسابات المتاجر الجديدة بفترة تجريبية مجانية لمدة 7 أيام.
            </p>
            <SkeletonHandoff loading={loadingPlans} height={240}>
              <div className="grid-3">
                {plans.map((p) => (
                  <VelocityTiltCard
                    key={p.plan_key}
                    className="hairline-card"
                    style={{
                      padding: 24,
                      display: 'flex',
                      flexDirection: 'column',
                      border: p.plan_key === 'plus' ? '1.8px solid #031A31' : undefined,
                    }}
                  >
                    <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', marginBottom: 10 }}>
                      <h3 style={{ margin: 0, fontSize: 18, fontWeight: 900 }}>{p.name_ar}</h3>
                      <span className={`badge ${p.plan_key === 'plus' ? 'badge-red' : 'badge-navy'}`}>
                        {p.badge_ar}
                      </span>
                    </div>
                    <div className="tabular" style={{ fontSize: 28, fontWeight: 900, marginBottom: 4 }}>
                      {formatIQD(p.price_iqd)}
                    </div>
                    <div style={{ fontSize: 12.5, color: 'var(--text-subtle)', marginBottom: 16 }}>
                      لمدة {p.duration_days} يوم
                    </div>
                    <div style={{ display: 'flex', flexDirection: 'column', gap: 9, flex: 1, marginBottom: 20 }}>
                      {p.features_ar.map((f) => (
                        <div key={f} style={{ display: 'flex', gap: 8, alignItems: 'flex-start', fontSize: 13 }}>
                          <CheckCircle2 size={16} color="#16A34A" style={{ flexShrink: 0, marginTop: 2 }} />
                          <span>{f}</span>
                        </div>
                      ))}
                    </div>
                    <MagneticButton href="/download" className="btn btn-primary" >
                      ابدأ الآن
                    </MagneticButton>
                  </VelocityTiltCard>
                ))}
              </div>
            </SkeletonHandoff>
          </div>
        </section>
      </main>

      <footer style={{ borderTop: '1px solid var(--hairline)', background: '#FFFFFF', padding: '24px 0' }}>
        <div className="container" style={{ display: 'flex', flexWrap: 'wrap', justifyContent: 'space-between', alignItems: 'center', gap: 12 }}>
          <div style={{ display: 'flex', alignItems: 'center', gap: 10 }}>
            <img src="/assets/venus_logo.svg" alt="VENUS" height={22} />
            <span style={{ fontSize: 12.5, color: 'var(--text-subtle)' }}>© 2026 جميع الحقوق محفوظة — أوروك للتقنية</span>
          </div>
          <div style={{ display: 'flex', gap: 14, alignItems: 'center', fontSize: 13 }}>
            <a
              href="https://wa.me/9647874500747"
              target="_blank"
              rel="noreferrer"
              className="btn btn-secondary btn-sm"
            >
              <MessageCircle size={15} />
              <span className="ltr-field">+964 787 450 0747</span>
            </a>
            <a href="/download" className="nav-link">التحميل</a>
            <a href="/console" className="nav-link">لوحة الإدارة</a>
          </div>
        </div>
      </footer>
    </div>
  );
}
