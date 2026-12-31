import React, { useEffect, useRef, useState } from 'react';
import { Check, Loader2, Search, X } from 'lucide-react';

// 1. Toggle Squash
export function SquashToggle({
  checked,
  onChange,
  label,
}: {
  checked: boolean;
  onChange: (next: boolean) => void;
  label?: string;
}) {
  return (
    <button
      type="button"
      role="switch"
      aria-checked={checked}
      aria-label={label}
      className={`squash-toggle ${checked ? 'on' : ''}`}
      onClick={() => onChange(!checked)}
    >
      <span className="squash-thumb" />
    </button>
  );
}

// 2. Hold to Confirm (1.2s progress fill in #D62935)
export function HoldToConfirmButton({
  label,
  onConfirm,
  durationMs = 1200,
  disabled = false,
  icon,
}: {
  label: string;
  onConfirm: () => void;
  durationMs?: number;
  disabled?: boolean;
  icon?: React.ReactNode;
}) {
  const [holding, setHolding] = useState(false);
  const [progress, setProgress] = useState(0);
  const rafRef = useRef<number | null>(null);
  const startRef = useRef<number>(0);

  const stop = () => {
    setHolding(false);
    setProgress(0);
    if (rafRef.current !== null) {
      cancelAnimationFrame(rafRef.current);
      rafRef.current = null;
    }
  };

  const start = () => {
    if (disabled) return;
    setHolding(true);
    startRef.current = performance.now();
    const tick = (now: number) => {
      const pct = Math.min(1, (now - startRef.current) / durationMs);
      setProgress(pct);
      if (pct >= 1) {
        stop();
        onConfirm();
        return;
      }
      rafRef.current = requestAnimationFrame(tick);
    };
    rafRef.current = requestAnimationFrame(tick);
  };

  useEffect(() => stop, []);

  return (
    <button
      type="button"
      disabled={disabled}
      className={`hold-btn ${holding ? 'holding' : ''}`}
      onPointerDown={start}
      onPointerUp={stop}
      onPointerLeave={stop}
      onPointerCancel={stop}
      title="اضغط مطولاً للتأكيد"
    >
      <span
        className="hold-btn-fill"
        style={{ transform: `scaleX(${progress})` }}
      />
      <span className="hold-btn-content">
        {icon}
        <span>{holding ? 'استمر بالضغط...' : label}</span>
      </span>
    </button>
  );
}

// 3. Magnetic Button (<= 6px pull on desktop pointer hover)
export function MagneticButton({
  children,
  className = 'btn btn-primary',
  onClick,
  href,
  target,
  rel,
}: {
  children: React.ReactNode;
  className?: string;
  onClick?: () => void;
  href?: string;
  target?: string;
  rel?: string;
}) {
  const [offset, setOffset] = useState({ x: 0, y: 0 });
  const ref = useRef<HTMLElement | null>(null);

  const onMove = (e: React.PointerEvent) => {
    if (e.pointerType !== 'mouse' || !ref.current) return;
    const rect = ref.current.getBoundingClientRect();
    const dx = (e.clientX - (rect.left + rect.width / 2)) / (rect.width / 2);
    const dy = (e.clientY - (rect.top + rect.height / 2)) / (rect.height / 2);
    setOffset({
      x: Math.max(-6, Math.min(6, dx * 6)),
      y: Math.max(-6, Math.min(6, dy * 6)),
    });
  };
  const reset = () => setOffset({ x: 0, y: 0 });
  const style: React.CSSProperties = {
    transform: `translate3d(${offset.x}px, ${offset.y}px, 0)`,
  };

  if (href) {
    return (
      <a
        ref={ref as React.RefObject<HTMLAnchorElement>}
        href={href}
        target={target}
        rel={rel}
        className={className}
        style={style}
        onPointerMove={onMove}
        onPointerLeave={reset}
      >
        {children}
      </a>
    );
  }
  return (
    <button
      ref={ref as React.RefObject<HTMLButtonElement>}
      type="button"
      className={className}
      style={style}
      onClick={onClick}
      onPointerMove={onMove}
      onPointerLeave={reset}
    >
      {children}
    </button>
  );
}

// 4. Tab Pill Glide
export function GlidingTabBar<T extends string>({
  items,
  active,
  onChange,
}: {
  items: { key: T; label: string }[];
  active: T;
  onChange: (key: T) => void;
}) {
  const barRef = useRef<HTMLDivElement | null>(null);
  const btnRefs = useRef<Record<string, HTMLButtonElement | null>>({});
  const [pill, setPill] = useState({ left: 4, width: 0, ready: false });

  useEffect(() => {
    const bar = barRef.current;
    const el = btnRefs.current[active];
    if (!bar || !el) return;
    setPill({
      left: el.offsetLeft,
      width: el.offsetWidth,
      ready: true,
    });
  }, [active, items.length]);

  return (
    <div ref={barRef} className="glide-bar" role="tablist">
      {pill.ready && (
        <span
          className="glide-pill"
          style={{
            left: 0,
            width: pill.width,
            transform: `translateX(${pill.left}px)`,
          }}
        />
      )}
      {items.map((item) => (
        <button
          key={item.key}
          ref={(el) => {
            btnRefs.current[item.key] = el;
          }}
          type="button"
          role="tab"
          aria-selected={active === item.key}
          className={`glide-item ${active === item.key ? 'active' : ''}`}
          onClick={() => onChange(item.key)}
        >
          {item.label}
        </button>
      ))}
    </div>
  );
}

// 5. Skeleton Handoff
export function SkeletonHandoff({
  loading,
  height = 84,
  children,
}: {
  loading: boolean;
  height?: number;
  children: React.ReactNode;
}) {
  if (loading) {
    return <div className="skeleton-block" style={{ height }} />;
  }
  return <div className="fade-in">{children}</div>;
}

// 6. Button to Progress Morph
export function ProgressMorphButton({
  label,
  successLabel = 'تم الحفظ',
  state,
  onClick,
  className = 'btn btn-primary',
  icon,
  type = 'button',
}: {
  label: string;
  successLabel?: string;
  state: 'idle' | 'loading' | 'success';
  onClick?: () => void;
  className?: string;
  icon?: React.ReactNode;
  type?: 'button' | 'submit';
}) {
  return (
    <button
      type={type}
      disabled={state === 'loading'}
      className={className}
      onClick={onClick}
      style={
        state === 'success'
          ? { background: '#16A34A', color: '#FFFFFF' }
          : undefined
      }
    >
      {state === 'loading' ? (
        <>
          <Loader2 size={16} className="spin" />
          <span>جارٍ التنفيذ...</span>
        </>
      ) : state === 'success' ? (
        <>
          <Check size={16} />
          <span>{successLabel}</span>
        </>
      ) : (
        <>
          {icon}
          <span>{label}</span>
        </>
      )}
    </button>
  );
}

// 7. Origin-Aware Menu
export function OriginAwareMenu({
  trigger,
  items,
}: {
  trigger: React.ReactNode;
  items: { label: string; icon?: React.ReactNode; danger?: boolean; onSelect: () => void }[];
}) {
  const [open, setOpen] = useState(false);
  const wrapRef = useRef<HTMLDivElement | null>(null);

  useEffect(() => {
    if (!open) return;
    const onDoc = (e: MouseEvent) => {
      if (wrapRef.current && !wrapRef.current.contains(e.target as Node)) {
        setOpen(false);
      }
    };
    document.addEventListener('mousedown', onDoc);
    return () => document.removeEventListener('mousedown', onDoc);
  }, [open]);

  return (
    <div ref={wrapRef} className="origin-menu-wrap">
      <div onClick={() => setOpen((v) => !v)}>{trigger}</div>
      {open && (
        <div className="origin-menu-panel" role="menu">
          {items.map((item, idx) => (
            <button
              key={idx}
              type="button"
              className={`origin-menu-item ${item.danger ? 'danger' : ''}`}
              onClick={() => {
                setOpen(false);
                item.onSelect();
              }}
            >
              {item.icon}
              <span>{item.label}</span>
            </button>
          ))}
        </div>
      )}
    </div>
  );
}

// 8. Search Expand
export function ExpandableSearch({
  value,
  onChange,
  placeholder = 'ابحث...',
}: {
  value: string;
  onChange: (next: string) => void;
  placeholder?: string;
}) {
  const [open, setOpen] = useState(Boolean(value));
  const inputRef = useRef<HTMLInputElement | null>(null);

  const toggle = () => {
    setOpen(true);
    setTimeout(() => inputRef.current?.focus(), 60);
  };

  return (
    <div
      className={`expand-search ${open ? 'open' : ''}`}
      style={{ width: open ? 240 : 40 }}
    >
      <button
        type="button"
        onClick={toggle}
        aria-label="بحث"
        style={{
          width: 38,
          height: 38,
          border: 'none',
          background: 'transparent',
          display: 'inline-flex',
          alignItems: 'center',
          justifyContent: 'center',
          cursor: 'pointer',
          flexShrink: 0,
          color: '#031A31',
        }}
      >
        <Search size={17} />
      </button>
      {open && (
        <>
          <input
            ref={inputRef}
            className="expand-search-input"
            value={value}
            onChange={(e) => onChange(e.target.value)}
            placeholder={placeholder}
          />
          <button
            type="button"
            aria-label="مسح"
            onClick={() => {
              onChange('');
              setOpen(false);
            }}
            style={{
              width: 30,
              height: 30,
              border: 'none',
              background: 'transparent',
              display: 'inline-flex',
              alignItems: 'center',
              justifyContent: 'center',
              cursor: 'pointer',
              flexShrink: 0,
              color: '#64748B',
            }}
          >
            <X size={15} />
          </button>
        </>
      )}
    </div>
  );
}

// 9. Velocity Tilt (<= 5deg on desktop pointer)
export function VelocityTiltCard({
  children,
  className = '',
  style,
}: {
  children: React.ReactNode;
  className?: string;
  style?: React.CSSProperties;
}) {
  const [tilt, setTilt] = useState({ rx: 0, ry: 0 });
  const ref = useRef<HTMLDivElement | null>(null);

  const onMove = (e: React.PointerEvent) => {
    if (e.pointerType !== 'mouse' || !ref.current) return;
    const r = ref.current.getBoundingClientRect();
    const px = (e.clientX - (r.left + r.width / 2)) / (r.width / 2);
    const py = (e.clientY - (r.top + r.height / 2)) / (r.height / 2);
    setTilt({
      rx: Math.max(-5, Math.min(5, -py * 5)),
      ry: Math.max(-5, Math.min(5, px * 5)),
    });
  };
  const reset = () => setTilt({ rx: 0, ry: 0 });

  return (
    <div
      ref={ref}
      className={className}
      style={{
        ...style,
        transform: `perspective(900px) rotateX(${tilt.rx}deg) rotateY(${tilt.ry}deg)`,
        transition:
          tilt.rx === 0 && tilt.ry === 0
            ? 'transform 260ms cubic-bezier(.22,1,.36,1)'
            : 'transform 80ms ease-out',
      }}
      onPointerMove={onMove}
      onPointerLeave={reset}
    >
      {children}
    </div>
  );
}

// 10. Liquid Heart (SVG liquid fill burst in #D62935)
export function LiquidHeartButton({
  active,
  onToggle,
  label = 'تثبيت في المفضلة',
}: {
  active: boolean;
  onToggle: () => void;
  label?: string;
}) {
  const [pop, setPop] = useState(false);

  const handleClick = () => {
    setPop(true);
    onToggle();
    setTimeout(() => setPop(false), 240);
  };

  return (
    <button
      type="button"
      aria-label={label}
      aria-pressed={active}
      className={`heart-btn ${active ? 'active' : ''} ${pop ? 'pop' : ''}`}
      onClick={handleClick}
      title={label}
    >
      <svg width="18" height="18" viewBox="0 0 24 24" aria-hidden="true">
        <path
          d="M12 21.35l-1.45-1.32C5.4 15.36 2 12.28 2 8.5 2 5.42 4.42 3 7.5 3c1.74 0 3.41.81 4.5 2.09C13.09 3.81 14.76 3 16.5 3 19.58 3 22 5.42 22 8.5c0 3.78-3.4 6.86-8.55 11.54L12 21.35z"
          fill={active ? '#D62935' : 'none'}
          stroke={active ? '#D62935' : '#031A31'}
          strokeWidth="2"
          strokeLinejoin="round"
        />
      </svg>
    </button>
  );
}
