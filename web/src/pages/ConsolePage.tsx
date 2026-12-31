import React, { useCallback, useEffect, useState } from 'react';
import {
  Bell,
  CloudUpload,
  CreditCard,
  Crown,
  Download,
  Home,
  Lock,
  LogOut,
  Menu,
  MoreVertical,
  Plus,
  Settings,
  Trash2,
  Unlock,
  Users,
  Wallet,
  X,
} from 'lucide-react';
import { apiRequest, formatDate, formatIQD, formatNum, getToken, setToken } from '../lib/api';
import {
  ExpandableSearch,
  GlidingTabBar,
  HoldToConfirmButton,
  OriginAwareMenu,
  ProgressMorphButton,
  SkeletonHandoff,
  SquashToggle,
} from '../components/MicroInteractions';

type TabKey = 'home' | 'users' | 'plans' | 'wallets' | 'cards' | 'support' | 'settings';

const NAV_ITEMS: { key: TabKey; label: string; icon: typeof Home }[] = [
  { key: 'home', label: 'الرئيسية', icon: Home },
  { key: 'users', label: 'المشتركين', icon: Users },
  { key: 'plans', label: 'الباقات', icon: Crown },
  { key: 'wallets', label: 'المحافظ', icon: Wallet },
  { key: 'cards', label: 'البطاقات', icon: CreditCard },
  { key: 'support', label: 'الدعم والتنبيهات', icon: Bell },
  { key: 'settings', label: 'إعدادات المنصة', icon: Settings },
];

export default function ConsolePage() {
  const [authed, setAuthed] = useState(Boolean(getToken()));
  const [loginId, setLoginId] = useState('');
  const [loginPw, setLoginPw] = useState('');
  const [loginState, setLoginState] = useState<'idle' | 'loading' | 'success'>('idle');
  const [toast, setToast] = useState<{ msg: string; error?: boolean } | null>(null);

  const [tab, setTab] = useState<TabKey>('home');
  const [drawerOpen, setDrawerOpen] = useState(false);

  // Shared live data
  const [loading, setLoading] = useState(false);
  const [stats, setStats] = useState<any>(null);
  const [users, setUsers] = useState<any[]>([]);
  const [userFilter, setUserFilter] = useState('all');
  const [userSearch, setUserSearch] = useState('');
  const [plans, setPlans] = useState<any[]>([]);
  const [codes, setCodes] = useState<any[]>([]);
  const [wallets, setWallets] = useState<any[]>([]);
  const [cards, setCards] = useState<any[]>([]);
  const [tickets, setTickets] = useState<any[]>([]);
  const [announcements, setAnnouncements] = useState<any[]>([]);
  const [cfg, setCfg] = useState<any>(null);
  const [backupsInfo, setBackupsInfo] = useState<any>(null);

  // Form states
  const [codePlan, setCodePlan] = useState('super_economy');
  const [codeCount, setCodeCount] = useState(5);
  const [genState, setGenState] = useState<'idle' | 'loading' | 'success'>('idle');
  const [saveState, setSaveState] = useState<'idle' | 'loading' | 'success'>('idle');
  const [backupState, setBackupState] = useState<'idle' | 'loading' | 'success'>('idle');
  const [newCardTitle, setNewCardTitle] = useState('');
  const [newCardCat, setNewCardCat] = useState('اتصالات');
  const [newCardCost, setNewCardCost] = useState('4850');
  const [newCardSell, setNewCardSell] = useState('5000');
  const [voucherCardId, setVoucherCardId] = useState('');
  const [voucherPinsText, setVoucherPinsText] = useState('');
  const [uploadState, setUploadState] = useState<'idle' | 'loading' | 'success'>('idle');
  const [annTitle, setAnnTitle] = useState('');
  const [annBody, setAnnBody] = useState('');

  const showToast = (msg: string, error = false) => {
    setToast({ msg, error });
    setTimeout(() => setToast(null), 3200);
  };

  const loadTab = useCallback(async (activeTab: TabKey) => {
    if (!getToken()) return;
    setLoading(true);
    try {
      if (activeTab === 'home') {
        setStats(await apiRequest('/api/v2/admin/stats'));
      } else if (activeTab === 'users') {
        const q = new URLSearchParams();
        if (userFilter !== 'all') q.set('filter', userFilter);
        if (userSearch.trim()) q.set('q', userSearch.trim());
        const d = await apiRequest<{ users: any[] }>(`/api/v2/admin/users?${q.toString()}`);
        setUsers(d.users || []);
      } else if (activeTab === 'plans') {
        const [p, c] = await Promise.all([
          apiRequest<{ plans: any[] }>('/api/v2/admin/plans'),
          apiRequest<{ codes: any[] }>('/api/v2/admin/activation-codes'),
        ]);
        setPlans(p.plans || []);
        setCodes(c.codes || []);
      } else if (activeTab === 'wallets') {
        const d = await apiRequest<{ wallets: any[] }>('/api/v2/admin/wallets');
        setWallets(d.wallets || []);
      } else if (activeTab === 'cards') {
        const d = await apiRequest<{ cards: any[] }>('/api/v2/admin/cards');
        setCards(d.cards || []);
      } else if (activeTab === 'support') {
        const [t, a] = await Promise.all([
          apiRequest<{ tickets: any[] }>('/api/v2/admin/tickets'),
          apiRequest<{ announcements: any[] }>('/api/v2/admin/announcements'),
        ]);
        setTickets(t.tickets || []);
        setAnnouncements(a.announcements || []);
      } else if (activeTab === 'settings') {
        const [cf, bk] = await Promise.all([
          apiRequest('/api/v2/admin/config'),
          apiRequest('/api/v2/admin/backups/r2').catch(() => null),
        ]);
        setCfg(cf);
        setBackupsInfo(bk);
      }
    } catch (err: any) {
      if (String(err?.message).includes('مديري') || String(err?.message).includes('الجلسة')) {
        setToken(null);
        setAuthed(false);
      }
      showToast(err?.message || 'تعذر تحميل البيانات', true);
    } finally {
      setLoading(false);
    }
  }, [userFilter, userSearch]);

  useEffect(() => {
    if (authed) loadTab(tab);
  }, [authed, tab, loadTab]);

  const handleLogin = async (e: React.FormEvent) => {
    e.preventDefault();
    setLoginState('loading');
    try {
      const data = await apiRequest<{ token: string; user: any }>('/api/v2/auth/login', {
        method: 'POST',
        body: JSON.stringify({ identifier: loginId.trim(), password: loginPw }),
      });
      if (!['admin', 'superadmin'].includes(data.user?.role)) {
        throw new Error('الدخول مصرح لمديري المنصة فقط');
      }
      setToken(data.token);
      setLoginState('success');
      setTimeout(() => {
        setAuthed(true);
        setLoginState('idle');
      }, 280);
    } catch (err: any) {
      setLoginState('idle');
      showToast(err?.message || 'فشل تسجيل الدخول', true);
    }
  };

  if (!authed) {
    return (
      <div style={{ minHeight: '100vh', display: 'flex', alignItems: 'center', justifyContent: 'center', padding: 20 }}>
        <form onSubmit={handleLogin} className="hairline-card" style={{ width: '100%', maxWidth: 420, padding: 28 }}>
          <div style={{ textAlign: 'center', marginBottom: 22 }}>
            <img src="/assets/venus_logo.svg" alt="VENUS" height={32} style={{ marginBottom: 10 }} />
            <h1 style={{ margin: '0 0 4px', fontSize: 20, fontWeight: 900 }}>لوحة إدارة فينوس</h1>
            <p style={{ margin: 0, fontSize: 13, color: 'var(--text-subtle)' }}>تسجيل دخول الإدارة التنفيذية</p>
          </div>
          <div style={{ marginBottom: 14 }}>
            <label className="field-label">البريد الإلكتروني أو رقم الهاتف</label>
            <input
              className="input ltr-field"
              value={loginId}
              onChange={(e) => setLoginId(e.target.value)}
              placeholder="admin@example.com"
              required
            />
          </div>
          <div style={{ marginBottom: 18 }}>
            <label className="field-label">كلمة المرور</label>
            <input
              className="input ltr-field"
              type="password"
              value={loginPw}
              onChange={(e) => setLoginPw(e.target.value)}
              required
            />
          </div>
          <ProgressMorphButton
            type="submit"
            label="تسجيل الدخول"
            successLabel="تم التحقق"
            state={loginState}
            className="btn btn-primary"
          />
          {toast && (
            <div style={{ marginTop: 12, fontSize: 12.5, fontWeight: 700, color: toast.error ? 'var(--red)' : 'var(--green)', textAlign: 'center' }}>
              {toast.msg}
            </div>
          )}
        </form>
      </div>
    );
  }

  const runAction = async (fn: () => Promise<void>, okMsg: string) => {
    try {
      await fn();
      showToast(okMsg);
      await loadTab(tab);
    } catch (err: any) {
      showToast(err?.message || 'حدث خطأ', true);
    }
  };

  const renderHome = () => (
    <SkeletonHandoff loading={loading} height={180}>
      <div className="grid-4" style={{ marginBottom: 18 }}>
        {[
          { label: 'إجمالي المشتركين', val: formatNum(stats?.total_subscribers || 0) },
          { label: 'الاشتراكات الفعالة', val: formatNum(stats?.active_subscriptions || 0) },
          { label: 'إجمالي أرصدة المحافظ', val: formatIQD(stats?.total_wallet_balance || 0) },
          { label: 'أرباح اليوم', val: formatIQD(stats?.today_profit || 0) },
        ].map((k) => (
          <div key={k.label} className="hairline-card" style={{ padding: 18 }}>
            <div style={{ fontSize: 12, color: 'var(--text-subtle)', marginBottom: 6 }}>{k.label}</div>
            <div className="tabular" style={{ fontSize: 22, fontWeight: 900, color: 'var(--navy)' }}>{k.val}</div>
          </div>
        ))}
      </div>
      <div className="hairline-card" style={{ padding: 18 }}>
        <h3 style={{ margin: '0 0 12px', fontSize: 15, fontWeight: 800 }}>أحدث المشتركين المسجلين</h3>
        <div className="table-wrap desktop-table">
          <table className="data-table">
            <thead>
              <tr>
                <th>المشترك</th>
                <th>المتجر</th>
                <th>الهاتف</th>
                <th>الباقة</th>
                <th>الرصيد</th>
                <th>التسجيل</th>
              </tr>
            </thead>
            <tbody>
              {(stats?.recent_subscribers || []).map((u: any) => (
                <tr key={u.id}>
                  <td style={{ fontWeight: 700 }}>{u.full_name}</td>
                  <td>{u.shop_name}</td>
                  <td className="ltr-field tabular">{u.phone}</td>
                  <td><span className="badge badge-navy">{u.plan_key}</span></td>
                  <td className="tabular" style={{ fontWeight: 700 }}>{formatIQD(u.wallet_balance)}</td>
                  <td className="tabular">{formatDate(u.created_at)}</td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
        <div className="mobile-cards">
          {(stats?.recent_subscribers || []).map((u: any) => (
            <div key={u.id} style={{ padding: 12, border: '1px solid var(--hairline)', borderRadius: 12 }}>
              <div style={{ display: 'flex', justifyContent: 'space-between', fontWeight: 800 }}>
                <span>{u.full_name}</span>
                <span className="tabular">{formatIQD(u.wallet_balance)}</span>
              </div>
              <div style={{ fontSize: 12, color: 'var(--text-subtle)' }}>{u.shop_name} · <span className="ltr-field">{u.phone}</span></div>
            </div>
          ))}
        </div>
      </div>
    </SkeletonHandoff>
  );

  const renderUsers = () => (
    <div>
      <div style={{ display: 'flex', flexWrap: 'wrap', justifyContent: 'space-between', alignItems: 'center', gap: 10, marginBottom: 14 }}>
        <GlidingTabBar
          items={[
            { key: 'all', label: 'الكل' },
            { key: 'subscribers', label: 'المشتركين' },
            { key: 'active', label: 'الفعالة' },
            { key: 'locked', label: 'مقفولة' },
          ]}
          active={userFilter}
          onChange={setUserFilter}
        />
        <div style={{ display: 'flex', gap: 8, alignItems: 'center' }}>
          <ExpandableSearch value={userSearch} onChange={setUserSearch} placeholder="ابحث بالاسم أو الهاتف..." />
          <a
            href={`/api/v2/admin/users/export?token=${encodeURIComponent(getToken() || '')}`}
            className="btn btn-secondary btn-sm"
          >
            <Download size={15} />
            <span>تصدير البيانات</span>
          </a>
        </div>
      </div>

      <SkeletonHandoff loading={loading} height={220}>
        <div className="hairline-card" style={{ padding: 16 }}>
          <div className="table-wrap desktop-table">
            <table className="data-table">
              <thead>
                <tr>
                  <th>المشترك</th>
                  <th>الهاتف</th>
                  <th>الباقة</th>
                  <th>الرصيد</th>
                  <th>الحالة</th>
                  <th>الإجراءات</th>
                </tr>
              </thead>
              <tbody>
                {users.map((u) => (
                  <tr key={u.id}>
                    <td>
                      <div style={{ fontWeight: 700 }}>{u.full_name}</div>
                      <div style={{ fontSize: 11.5, color: 'var(--text-subtle)' }}>{u.shop_name}</div>
                    </td>
                    <td className="ltr-field tabular">{u.phone}</td>
                    <td><span className="badge badge-navy">{u.plan_key}</span></td>
                    <td className="tabular" style={{ fontWeight: 700 }}>{formatIQD(u.wallet_balance)}</td>
                    <td>
                      <span className={`badge ${u.is_active ? 'badge-green' : 'badge-red'}`}>
                        {u.is_active ? 'فعال' : 'موقوف'}
                      </span>
                    </td>
                    <td>
                      <div style={{ display: 'flex', gap: 6, alignItems: 'center' }}>
                        <OriginAwareMenu
                          trigger={
                            <button type="button" className="btn btn-outline btn-sm" aria-label="إجراءات">
                              <MoreVertical size={14} />
                            </button>
                          }
                          items={[
                            {
                              label: u.device_locked ? 'فك قفل الجهاز' : 'قفل الجهاز',
                              icon: u.device_locked ? <Unlock size={14} /> : <Lock size={14} />,
                              onSelect: () =>
                                runAction(
                                  () =>
                                    apiRequest(`/api/v2/admin/users/${u.id}/device-lock`, {
                                      method: 'POST',
                                      body: JSON.stringify({ locked: !u.device_locked, clear_device: u.device_locked }),
                                    }).then(() => {}),
                                  u.device_locked ? 'تم فك قفل الجهاز' : 'تم قفل الجهاز',
                                ),
                            },
                            {
                              label: 'تمديد 30 يوماً',
                              icon: <Plus size={14} />,
                              onSelect: () =>
                                runAction(
                                  () =>
                                    apiRequest(`/api/v2/admin/users/${u.id}`, {
                                      method: 'PUT',
                                      body: JSON.stringify({ extend_days: 30 }),
                                    }).then(() => {}),
                                  'تم تمديد الاشتراك 30 يوماً',
                                ),
                            },
                          ]}
                        />
                        <HoldToConfirmButton
                          label="أرشفة"
                          icon={<Trash2 size={13} />}
                          onConfirm={() =>
                            runAction(
                              () => apiRequest(`/api/v2/admin/users/${u.id}`, { method: 'DELETE' }).then(() => {}),
                              'تمت أرشفة المشترك بأمان',
                            )
                          }
                        />
                      </div>
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
          <div className="mobile-cards">
            {users.map((u) => (
              <div key={u.id} style={{ padding: 14, border: '1px solid var(--hairline)', borderRadius: 14 }}>
                <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', marginBottom: 4 }}>
                  <strong style={{ fontSize: 14 }}>{u.full_name}</strong>
                  <span className="tabular" style={{ fontWeight: 800 }}>{formatIQD(u.wallet_balance)}</span>
                </div>
                <div style={{ fontSize: 12, color: 'var(--text-subtle)', marginBottom: 10 }}>
                  {u.shop_name} · <span className="ltr-field">{u.phone}</span>
                </div>
                <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', gap: 8 }}>
                  <span className={`badge ${u.is_active ? 'badge-green' : 'badge-red'}`}>
                    {u.is_active ? 'فعال' : 'موقوف'}
                  </span>
                  <HoldToConfirmButton
                    label="أرشفة"
                    icon={<Trash2 size={13} />}
                    onConfirm={() =>
                      runAction(
                        () => apiRequest(`/api/v2/admin/users/${u.id}`, { method: 'DELETE' }).then(() => {}),
                        'تمت أرشفة المشترك بأمان',
                      )
                    }
                  />
                </div>
              </div>
            ))}
          </div>
        </div>
      </SkeletonHandoff>
    </div>
  );

  const renderPlans = () => (
    <div style={{ display: 'flex', flexDirection: 'column', gap: 18 }}>
      <div className="grid-3">
        {plans.map((p) => (
          <div key={p.plan_key} className="hairline-card" style={{ padding: 18 }}>
            <div style={{ display: 'flex', justifyContent: 'space-between', marginBottom: 6 }}>
              <strong>{p.name_ar}</strong>
              <span className="badge badge-navy">{p.badge_ar}</span>
            </div>
            <div className="tabular" style={{ fontSize: 22, fontWeight: 900 }}>{formatIQD(p.price_iqd)}</div>
            <div style={{ fontSize: 12, color: 'var(--text-subtle)' }}>{p.duration_days} يوم</div>
          </div>
        ))}
      </div>
      <div className="hairline-card" style={{ padding: 18 }}>
        <h3 style={{ margin: '0 0 12px', fontSize: 15, fontWeight: 800 }}>توليد دفعة أكواد تفعيل</h3>
        <div style={{ display: 'flex', flexWrap: 'wrap', gap: 10, alignItems: 'end', marginBottom: 16 }}>
          <div style={{ minWidth: 180 }}>
            <label className="field-label">الباقة</label>
            <select className="select" value={codePlan} onChange={(e) => setCodePlan(e.target.value)}>
              {plans.map((p) => (
                <option key={p.plan_key} value={p.plan_key}>{p.name_ar}</option>
              ))}
            </select>
          </div>
          <div style={{ width: 120 }}>
            <label className="field-label">العدد</label>
            <input className="input ltr-field tabular" type="number" min={1} max={100} value={codeCount} onChange={(e) => setCodeCount(Number(e.target.value))} />
          </div>
          <ProgressMorphButton
            label="توليد الأكواد"
            successLabel="تم التوليد"
            state={genState}
            onClick={async () => {
              setGenState('loading');
              try {
                await apiRequest('/api/v2/admin/activation-codes', {
                  method: 'POST',
                  body: JSON.stringify({ plan_key: codePlan, count: codeCount }),
                });
                setGenState('success');
                showToast('تم توليد أكواد التفعيل بنجاح');
                await loadTab('plans');
                setTimeout(() => setGenState('idle'), 1400);
              } catch (err: any) {
                setGenState('idle');
                showToast(err?.message || 'تعذر التوليد', true);
              }
            }}
          />
        </div>
        <div className="table-wrap">
          <table className="data-table">
            <thead>
              <tr>
                <th>الكود</th>
                <th>الباقة</th>
                <th>المدة</th>
                <th>الحالة</th>
              </tr>
            </thead>
            <tbody>
              {codes.slice(0, 20).map((c) => (
                <tr key={c.id}>
                  <td className="ltr-field tabular" style={{ fontWeight: 700 }}>{c.code}</td>
                  <td>{c.plan_key}</td>
                  <td className="tabular">{c.duration_days} يوم</td>
                  <td><span className={`badge ${c.redeemed ? 'badge-red' : 'badge-green'}`}>{c.redeemed ? 'مستخدم' : 'متاح'}</span></td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      </div>
    </div>
  );

  const renderWallets = () => (
    <div className="hairline-card" style={{ padding: 18 }}>
      <h3 style={{ margin: '0 0 14px', fontSize: 15, fontWeight: 800 }}>محافظ المشتركين الحقيقية</h3>
      <div className="table-wrap desktop-table">
        <table className="data-table">
          <thead>
            <tr>
              <th>المشترك</th>
              <th>المتجر</th>
              <th>الرصيد</th>
              <th>إجراء سريع</th>
            </tr>
          </thead>
          <tbody>
            {wallets.map((w) => (
              <tr key={w.user_id}>
                <td style={{ fontWeight: 700 }}>{w.full_name}</td>
                <td>{w.shop_name}</td>
                <td className="tabular" style={{ fontWeight: 800 }}>{formatIQD(w.wallet_balance)}</td>
                <td>
                  <div style={{ display: 'flex', gap: 8 }}>
                    <button
                      type="button"
                      className="btn btn-secondary btn-sm"
                      onClick={() =>
                        runAction(
                          () =>
                            apiRequest(`/api/v2/admin/wallets/${w.user_id}/adjust`, {
                              method: 'POST',
                              body: JSON.stringify({ direction: 'credit', amount: 10000, note: 'إضافة سريعة 10,000' }),
                            }).then(() => {}),
                          'تمت إضافة 10,000 د.ع بنجاح',
                        )
                      }
                    >
                      +10,000 د.ع
                    </button>
                    <HoldToConfirmButton
                      label="خصم 10,000"
                      onConfirm={() =>
                        runAction(
                          () =>
                            apiRequest(`/api/v2/admin/wallets/${w.user_id}/adjust`, {
                              method: 'POST',
                              body: JSON.stringify({ direction: 'debit', amount: 10000, note: 'خصم يدوي موثق' }),
                            }).then(() => {}),
                          'تم خصم 10,000 د.ع بأمان',
                        )
                      }
                    />
                  </div>
                </td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>
      <div className="mobile-cards">
        {wallets.map((w) => (
          <div key={w.user_id} style={{ padding: 14, border: '1px solid var(--hairline)', borderRadius: 12 }}>
            <div style={{ display: 'flex', justifyContent: 'space-between', marginBottom: 8 }}>
              <strong>{w.full_name}</strong>
              <span className="tabular" style={{ fontWeight: 800 }}>{formatIQD(w.wallet_balance)}</span>
            </div>
            <div style={{ display: 'flex', gap: 8 }}>
              <button
                type="button"
                className="btn btn-secondary btn-sm"
                onClick={() =>
                  runAction(
                    () =>
                      apiRequest(`/api/v2/admin/wallets/${w.user_id}/adjust`, {
                        method: 'POST',
                        body: JSON.stringify({ direction: 'credit', amount: 10000 }),
                      }).then(() => {}),
                    'تمت الإضافة بنجاح',
                  )
                }
              >
                +10,000
              </button>
              <HoldToConfirmButton
                label="خصم 10,000"
                onConfirm={() =>
                  runAction(
                    () =>
                      apiRequest(`/api/v2/admin/wallets/${w.user_id}/adjust`, {
                        method: 'POST',
                        body: JSON.stringify({ direction: 'debit', amount: 10000 }),
                      }).then(() => {}),
                    'تم الخصم بنجاح',
                  )
                }
              />
            </div>
          </div>
        ))}
      </div>
    </div>
  );

  const renderCards = () => (
    <div style={{ display: 'flex', flexDirection: 'column', gap: 18 }}>
      <div className="hairline-card" style={{ padding: 18 }}>
        <h3 style={{ margin: '0 0 12px', fontSize: 15, fontWeight: 800 }}>إضافة بطاقة رقمية جديدة</h3>
        <div className="grid-4" style={{ alignItems: 'end' }}>
          <div>
            <label className="field-label">اسم البطاقة</label>
            <input className="input" value={newCardTitle} onChange={(e) => setNewCardTitle(e.target.value)} placeholder="زين العراق 5,000" />
          </div>
          <div>
            <label className="field-label">القسم</label>
            <select className="select" value={newCardCat} onChange={(e) => setNewCardCat(e.target.value)}>
              {['اتصالات', 'ألعاب', 'منصات الألعاب', 'المتاجر الرقمية', 'التسوق', 'موسيقى وأفلام', 'بطاقات أخرى'].map((c) => (
                <option key={c} value={c}>{c}</option>
              ))}
            </select>
          </div>
          <div>
            <label className="field-label">سعر الجملة / البيع</label>
            <div style={{ display: 'flex', gap: 6 }}>
              <input className="input ltr-field tabular" value={newCardCost} onChange={(e) => setNewCardCost(e.target.value)} />
              <input className="input ltr-field tabular" value={newCardSell} onChange={(e) => setNewCardSell(e.target.value)} />
            </div>
          </div>
          <button
            type="button"
            className="btn btn-primary"
            onClick={() =>
              runAction(
                () =>
                  apiRequest('/api/v2/admin/cards', {
                    method: 'POST',
                    body: JSON.stringify({
                      title: newCardTitle,
                      category: newCardCat,
                      provider_key: 'generic',
                      wholesale_price: Number(newCardCost),
                      retail_price: Number(newCardSell),
                      is_popular: true,
                    }),
                  }).then(() => setNewCardTitle('')),
                'تمت إضافة البطاقة للكتالوج',
              )
            }
          >
            إضافة البطاقة
          </button>
        </div>
      </div>

      <div className="hairline-card" style={{ padding: 18 }}>
        <h3 style={{ margin: '0 0 12px', fontSize: 15, fontWeight: 800 }}>رفع رموز مشفرة إلى الخزنة (تلقائي AES-256-GCM)</h3>
        <div style={{ display: 'grid', gap: 10, maxWidth: 620 }}>
          <select className="select" value={voucherCardId} onChange={(e) => setVoucherCardId(e.target.value)}>
            <option value="">اختر البطاقة...</option>
            {cards.map((c) => (
              <option key={c.id} value={c.id}>{c.title} (متاح: {c.available_stock})</option>
            ))}
          </select>
          <textarea
            className="textarea ltr-field"
            rows={4}
            placeholder="أدخل رمزاً في كل سطر (مثال: 1234-5678-9012)"
            value={voucherPinsText}
            onChange={(e) => setVoucherPinsText(e.target.value)}
          />
          <div>
            <ProgressMorphButton
              label="تشفير ورفع الرموز"
              successLabel="تم التشفير والحفظ"
              state={uploadState}
              onClick={async () => {
                const pins = voucherPinsText.split('\n').map((s) => s.trim()).filter(Boolean);
                if (!voucherCardId || pins.length === 0) {
                  showToast('اختر البطاقة وأدخل رمزاً واحداً على الأقل', true);
                  return;
                }
                setUploadState('loading');
                try {
                  await apiRequest('/api/v2/admin/vouchers/upload', {
                    method: 'POST',
                    body: JSON.stringify({
                      card_id: Number(voucherCardId),
                      vouchers: pins.map((pin) => ({ pin })),
                    }),
                  });
                  setVoucherPinsText('');
                  setUploadState('success');
                  showToast(`تم تشفير ورفع ${pins.length} رمز`);
                  await loadTab('cards');
                  setTimeout(() => setUploadState('idle'), 1400);
                } catch (err: any) {
                  setUploadState('idle');
                  showToast(err?.message || 'فشل الرفع', true);
                }
              }}
            />
          </div>
        </div>
      </div>
    </div>
  );

  const renderSupport = () => (
    <div style={{ display: 'flex', flexDirection: 'column', gap: 18 }}>
      <div className="hairline-card" style={{ padding: 18 }}>
        <h3 style={{ margin: '0 0 12px', fontSize: 15, fontWeight: 800 }}>نشر تنبيه عام للمشتركين</h3>
        <div style={{ display: 'grid', gap: 10, maxWidth: 620 }}>
          <input className="input" placeholder="عنوان التنبيه" value={annTitle} onChange={(e) => setAnnTitle(e.target.value)} />
          <textarea className="textarea" rows={3} placeholder="نص التنبيه..." value={annBody} onChange={(e) => setAnnBody(e.target.value)} />
          <div>
            <button
              type="button"
              className="btn btn-primary"
              onClick={() =>
                runAction(
                  () =>
                    apiRequest('/api/v2/admin/announcements', {
                      method: 'POST',
                      body: JSON.stringify({ title: annTitle, body: annBody, target_audience: 'all' }),
                    }).then(() => {
                      setAnnTitle('');
                      setAnnBody('');
                    }),
                  'تم نشر التنبيه بنجاح',
                )
              }
            >
              نشر التنبيه
            </button>
          </div>
        </div>
      </div>
      <div className="hairline-card" style={{ padding: 18 }}>
        <h3 style={{ margin: '0 0 12px', fontSize: 15, fontWeight: 800 }}>تذاكر الدعم الفني ({tickets.length})</h3>
        {tickets.length === 0 ? (
          <p style={{ color: 'var(--text-subtle)', margin: 0 }}>لا توجد تذاكر دعم مفتوحة حالياً.</p>
        ) : (
          tickets.map((t) => (
            <div key={t.id} style={{ padding: 12, border: '1px solid var(--hairline)', borderRadius: 12, marginBottom: 8 }}>
              <div style={{ display: 'flex', justifyContent: 'space-between', marginBottom: 4 }}>
                <strong>{t.subject} — {t.shop_name}</strong>
                <span className={`badge ${t.status === 'open' ? 'badge-red' : 'badge-green'}`}>{t.status === 'open' ? 'مفتوحة' : 'مجاب عليها'}</span>
              </div>
              <p style={{ margin: 0, fontSize: 13, color: 'var(--text-muted)' }}>{t.message}</p>
            </div>
          ))
        )}
      </div>
      {announcements.length > 0 && (
        <div className="hairline-card" style={{ padding: 18 }}>
          <h3 style={{ margin: '0 0 10px', fontSize: 15, fontWeight: 800 }}>التنبيهات المنشورة</h3>
          {announcements.map((a) => (
            <div key={a.id} style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', padding: '10px 0', borderBottom: '1px solid var(--hairline)' }}>
              <div>
                <strong>{a.title}</strong>
                <div style={{ fontSize: 12.5, color: 'var(--text-muted)' }}>{a.body}</div>
              </div>
              <HoldToConfirmButton
                label="حذف"
                onConfirm={() =>
                  runAction(
                    () => apiRequest(`/api/v2/admin/announcements/${a.id}`, { method: 'DELETE' }).then(() => {}),
                    'تم حذف التنبيه',
                  )
                }
              />
            </div>
          ))}
        </div>
      )}
    </div>
  );

  const renderSettings = () => (
    <SkeletonHandoff loading={loading || !cfg} height={240}>
      {cfg && (
        <div style={{ display: 'flex', flexDirection: 'column', gap: 18 }}>
          <div className="hairline-card" style={{ padding: 20 }}>
            <h3 style={{ margin: '0 0 16px', fontSize: 15.5, fontWeight: 800 }}>خصائص النظام</h3>
            <div style={{ display: 'flex', flexDirection: 'column', gap: 14, maxWidth: 640 }}>
              <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center' }}>
                <span style={{ fontWeight: 700, fontSize: 14 }}>وضع الصيانة</span>
                <SquashToggle
                  checked={Boolean(cfg.maintenance_mode)}
                  label="وضع الصيانة"
                  onChange={(v) => setCfg({ ...cfg, maintenance_mode: v })}
                />
              </div>
              <div>
                <label className="field-label">رسالة الصيانة</label>
                <input
                  className="input"
                  value={typeof cfg.maintenance_message === 'string' ? cfg.maintenance_message : ''}
                  onChange={(e) => setCfg({ ...cfg, maintenance_message: e.target.value })}
                  placeholder="النظام تحت الصيانة الدورية..."
                />
              </div>
              <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center' }}>
                <span style={{ fontWeight: 700, fontSize: 14 }}>تفعيل قسم البطاقات الرقمية</span>
                <SquashToggle
                  checked={Boolean(cfg.feature_cards_enabled)}
                  label="تفعيل قسم البطاقات"
                  onChange={(v) => setCfg({ ...cfg, feature_cards_enabled: v })}
                />
              </div>
              <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center' }}>
                <span style={{ fontWeight: 700, fontSize: 14 }}>تفعيل بوابة زين كاش</span>
                <SquashToggle
                  checked={Boolean(cfg.feature_zaincash_enabled)}
                  label="تفعيل بوابة زين كاش"
                  onChange={(v) => setCfg({ ...cfg, feature_zaincash_enabled: v })}
                />
              </div>
              <div>
                <label className="field-label">الحد الأدنى للإصدار الإجباري</label>
                <input
                  className="input ltr-field tabular"
                  value={cfg.force_update_min_version || ''}
                  onChange={(e) => setCfg({ ...cfg, force_update_min_version: e.target.value })}
                />
              </div>
              <div>
                <label className="field-label">رابط التحميل المباشر</label>
                <input
                  className="input ltr-field"
                  value={cfg.download_url || ''}
                  onChange={(e) => setCfg({ ...cfg, download_url: e.target.value })}
                />
              </div>
              <div>
                <ProgressMorphButton
                  label="حفظ الخصائص"
                  successLabel="تم الحفظ بنجاح"
                  state={saveState}
                  onClick={async () => {
                    setSaveState('loading');
                    try {
                      const updated = await apiRequest('/api/v2/admin/config', {
                        method: 'PUT',
                        body: JSON.stringify(cfg),
                      });
                      setCfg(updated);
                      setSaveState('success');
                      showToast('تم حفظ خصائص النظام بنجاح');
                      setTimeout(() => setSaveState('idle'), 1400);
                    } catch (err: any) {
                      setSaveState('idle');
                      showToast(err?.message || 'تعذر الحفظ', true);
                    }
                  }}
                />
              </div>
            </div>
          </div>

          <div className="hairline-card" style={{ padding: 20 }}>
            <div style={{ display: 'flex', flexWrap: 'wrap', justifyContent: 'space-between', alignItems: 'center', gap: 12 }}>
              <div>
                <h3 style={{ margin: '0 0 4px', fontSize: 15.5, fontWeight: 800 }}>النسخ الاحتياطي الليلي التلقائي</h3>
                <p style={{ margin: 0, fontSize: 13, color: 'var(--text-muted)' }}>
                  حالة الربط السحابي: {backupsInfo?.configured ? 'متصل وجاهز (حفظ لمدة 30 يوماً)' : 'غير مهيأ في متغيرات البيئة'}
                </p>
              </div>
              <ProgressMorphButton
                label="تشغيل نسخة الآن"
                successLabel="تم الرفع"
                icon={<CloudUpload size={16} />}
                state={backupState}
                onClick={async () => {
                  setBackupState('loading');
                  try {
                    await apiRequest('/api/v2/admin/backups/run-nightly', { method: 'POST' });
                    setBackupState('success');
                    showToast('تم رفع النسخة الاحتياطية بنجاح');
                    setTimeout(() => setBackupState('idle'), 1600);
                  } catch (err: any) {
                    setBackupState('idle');
                    showToast(err?.message || 'تعذر تشغيل النسخة', true);
                  }
                }}
              />
            </div>
          </div>
        </div>
      )}
    </SkeletonHandoff>
  );

  return (
    <div className="console-layout">
      <aside className={`console-sidebar ${drawerOpen ? 'open' : ''}`}>
        <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', padding: '4px 8px 18px' }}>
          <img src="/assets/venus_logo_white.svg" alt="VENUS" height={24} />
          <button
            type="button"
            className="mobile-menu-btn"
            style={{ background: 'transparent', border: 'none', color: '#fff', cursor: 'pointer' }}
            onClick={() => setDrawerOpen(false)}
          >
            <X size={20} />
          </button>
        </div>

        {NAV_ITEMS.map((item) => {
          const Icon = item.icon;
          return (
            <button
              key={item.key}
              type="button"
              className={`console-nav-btn ${tab === item.key ? 'active' : ''}`}
              onClick={() => {
                setTab(item.key);
                setDrawerOpen(false);
              }}
            >
              <Icon size={18} />
              <span>{item.label}</span>
            </button>
          );
        })}

        <div style={{ flex: 1 }} />
        <button
          type="button"
          className="console-nav-btn"
          style={{ color: '#FCA5A5' }}
          onClick={() => {
            setToken(null);
            setAuthed(false);
          }}
        >
          <LogOut size={18} />
          <span>تسجيل الخروج</span>
        </button>
      </aside>

      <div className="console-main">
        <header className="console-topbar">
          <div style={{ display: 'flex', alignItems: 'center', gap: 10 }}>
            <button
              type="button"
              className="btn btn-outline btn-sm mobile-menu-btn"
              onClick={() => setDrawerOpen(true)}
              aria-label="القائمة"
            >
              <Menu size={18} />
            </button>
            <h2 style={{ margin: 0, fontSize: 17, fontWeight: 900 }}>
              {NAV_ITEMS.find((i) => i.key === tab)?.label}
            </h2>
          </div>
          <a href="/" className="btn btn-secondary btn-sm">عرض الموقع</a>
        </header>

        <main className="console-content">
          {tab === 'home' && renderHome()}
          {tab === 'users' && renderUsers()}
          {tab === 'plans' && renderPlans()}
          {tab === 'wallets' && renderWallets()}
          {tab === 'cards' && renderCards()}
          {tab === 'support' && renderSupport()}
          {tab === 'settings' && renderSettings()}
        </main>
      </div>

      {toast && (
        <div
          className="toast-banner"
          style={{ background: toast.error ? 'var(--red)' : 'var(--navy)' }}
        >
          {toast.msg}
        </div>
      )}
    </div>
  );
}
