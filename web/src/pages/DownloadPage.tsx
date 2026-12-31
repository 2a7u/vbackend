import { useEffect, useState } from 'react';
import { ArrowRight, Check, Copy, Download, ShieldCheck, Smartphone } from 'lucide-react';
import { apiRequest, formatDate } from '../lib/api';
import { MagneticButton, SkeletonHandoff } from '../components/MicroInteractions';

interface ReleaseMeta {
  version: string;
  build: string;
  release_date: string;
  arm64_url: string;
  arm32_url: string;
  arm64_size: string;
  arm64_sha256: string;
  changelog: string[];
}

export default function DownloadPage() {
  const [release, setRelease] = useState<ReleaseMeta | null>(null);
  const [loading, setLoading] = useState(true);
  const [copied, setCopied] = useState(false);

  useEffect(() => {
    apiRequest<ReleaseMeta>('/api/v2/app-release')
      .then((d) => setRelease(d))
      .catch(() =>
        setRelease({
          version: '2.1.0',
          build: '11',
          release_date: '2026-12-31',
          arm64_url: 'https://dl.urukiq.com/v2.1.0/venus-pos-v2.1.0-arm64-v8a.apk',
          arm32_url: '',
          arm64_size: '30.3 MB',
          arm64_sha256: '',
          changelog: [
            'ترقية فاخرة لواجهات الديون والبطاقات والخطوط والإعدادات بتصميم مصرفي متكامل',
            'تحكم عن بُعد كامل من لوحة الإدارة (إظهار/إخفاء الشركات والوحدات وإشعار مباشر)',
            'حساب تلقائي للأقساط الشهرية مع تقريب إلى 250 د.ع وتسجيل خروج فوري',
            'إصلاح شامل لماسح الباركود برسائل عربية واضحة وزر فلاش وإدخال يدوي',
          ],
        }),
      )
      .finally(() => setLoading(false));
  }, []);

  const copyHash = () => {
    if (!release?.arm64_sha256) return;
    navigator.clipboard?.writeText(release.arm64_sha256).then(() => {
      setCopied(true);
      setTimeout(() => setCopied(false), 1800);
    });
  };

  return (
    <div>
      <header className="top-nav">
        <div className="container top-nav-inner">
          <a href="/" style={{ display: 'flex', alignItems: 'center', gap: 10 }}>
            <img src="/assets/venus_logo.svg" alt="VENUS" height={28} />
          </a>
          <a href="/" className="btn btn-secondary btn-sm">
            <ArrowRight size={15} />
            <span>العودة للرئيسية</span>
          </a>
        </div>
      </header>

      <main className="container" style={{ padding: '42px 20px 64px', maxWidth: 860 }}>
        <div style={{ textAlign: 'center', marginBottom: 28 }}>
          <span className="badge badge-navy" style={{ marginBottom: 10 }}>مركز التحميل الرسمي</span>
          <h1 style={{ margin: '0 0 8px', fontSize: 30, fontWeight: 900 }}>تحميل تطبيق فينوس للأندرويد</h1>
          <p style={{ margin: 0, color: 'var(--text-muted)', fontSize: 14.5 }}>
            اختر النسخة المناسبة لهاتفك واستمتع بسرعة عالية ومزامنة فورية آمنة.
          </p>
        </div>

        <SkeletonHandoff loading={loading} height={290}>
          {release && (
            <div className="hairline-card" style={{ padding: 26, marginBottom: 20 }}>
              <div style={{ display: 'flex', flexWrap: 'wrap', justifyContent: 'space-between', alignItems: 'center', gap: 14, marginBottom: 20 }}>
                <div style={{ display: 'flex', alignItems: 'center', gap: 12 }}>
                  <div
                    style={{
                      width: 52,
                      height: 52,
                      borderRadius: 16,
                      background: 'var(--navy)',
                      color: '#FFFFFF',
                      display: 'flex',
                      alignItems: 'center',
                      justifyContent: 'center',
                    }}
                  >
                    <Smartphone size={26} />
                  </div>
                  <div>
                    <div className="tabular" style={{ fontSize: 19, fontWeight: 900 }}>
                      الإصدار {release.version} (بناء {release.build})
                    </div>
                    <div style={{ fontSize: 13, color: 'var(--text-subtle)' }}>
                      تاريخ الإصدار: {formatDate(release.release_date)} · الحجم: <span className="ltr-field">{release.arm64_size}</span>
                    </div>
                  </div>
                </div>
                <span className="badge badge-green">
                  <ShieldCheck size={14} />
                  <span>نسخة رسمية موقعة</span>
                </span>
              </div>

              <div style={{ display: 'flex', flexWrap: 'wrap', gap: 12, marginBottom: 20 }}>
                <MagneticButton href={release.arm64_url} className="btn btn-accent">
                  <Download size={18} />
                  <span>تحميل للأجهزة الحديثة (64 بت)</span>
                </MagneticButton>
                {release.arm32_url && (
                  <a href={release.arm32_url} className="btn btn-outline">
                    <Download size={16} />
                    <span>نسخة الأجهزة الأقدم (32 بت)</span>
                  </a>
                )}
              </div>

              {release.arm64_sha256 && (
                <div
                  style={{
                    background: 'var(--canvas)',
                    border: '1px solid var(--border)',
                    borderRadius: 12,
                    padding: '10px 12px',
                    display: 'flex',
                    alignItems: 'center',
                    justifyContent: 'space-between',
                    gap: 10,
                    marginBottom: 18,
                  }}
                >
                  <code className="ltr-field" style={{ fontSize: 11.5, color: 'var(--text-muted)', wordBreak: 'break-all' }}>
                    SHA-256: {release.arm64_sha256}
                  </code>
                  <button type="button" className="btn btn-secondary btn-sm" onClick={copyHash}>
                    {copied ? <Check size={14} /> : <Copy size={14} />}
                    <span>{copied ? 'تم النسخ' : 'نسخ'}</span>
                  </button>
                </div>
              )}

              <div>
                <h3 style={{ margin: '0 0 10px', fontSize: 15, fontWeight: 800 }}>أبرز تحديثات هذا الإصدار</h3>
                <ul style={{ margin: 0, paddingRight: 18, display: 'flex', flexDirection: 'column', gap: 6, fontSize: 13.5, color: 'var(--text-muted)' }}>
                  {release.changelog.map((item) => (
                    <li key={item}>{item}</li>
                  ))}
                </ul>
              </div>
            </div>
          )}
        </SkeletonHandoff>

        <div className="grid-3">
          {[
            { n: '1', title: 'تحميل الملف', desc: 'اضغط زر التحميل المباشر وانتظر اكتمال ملف التثبيت على هاتفك.' },
            { n: '2', title: 'السماح بالتثبيت', desc: 'فعّل خيار التثبيت من هذا المصدر عند ظهور تنبيه النظام.' },
            { n: '3', title: 'تسجيل الدخول', desc: 'سجّل دخولك أو أنشئ حساباً جديداً لتبدأ بفترة تجريبية مجانية لمدة 7 أيام.' },
          ].map((step) => (
            <div key={step.n} className="hairline-card" style={{ padding: 18 }}>
              <div
                style={{
                  width: 30,
                  height: 30,
                  borderRadius: 9,
                  background: 'var(--glacier-tint)',
                  color: 'var(--navy)',
                  fontWeight: 900,
                  display: 'flex',
                  alignItems: 'center',
                  justifyContent: 'center',
                  marginBottom: 10,
                }}
              >
                {step.n}
              </div>
              <h4 style={{ margin: '0 0 4px', fontSize: 14.5, fontWeight: 800 }}>{step.title}</h4>
              <p style={{ margin: 0, fontSize: 12.5, color: 'var(--text-muted)', lineHeight: 1.55 }}>{step.desc}</p>
            </div>
          ))}
        </div>
      </main>
    </div>
  );
}
