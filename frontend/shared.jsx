// shared.jsx — RollDex UI primitives
const { useState: _useS, useEffect: _useE, useRef: _useR } = React;

// ─────────────────────────────────────────────────────────────
// Chip — multi-purpose pill button
// ─────────────────────────────────────────────────────────────
function Chip({ children, active, onClick, glow, tone = 'default', size = 'md', icon, style = {} }) {
  const tones = {
    default: { bg: 'rgba(255,255,255,0.04)', bd: 'rgba(255,255,255,0.08)', fg: '#ededed' },
    gold:    { bg: 'rgba(245,184,39,0.10)',  bd: 'rgba(245,184,39,0.40)',  fg: 'var(--rd-gold)' },
    green:   { bg: 'rgba(57,217,138,0.10)',  bd: 'rgba(57,217,138,0.40)',  fg: 'var(--rd-green)' },
    red:     { bg: 'rgba(255,90,90,0.10)',   bd: 'rgba(255,90,90,0.40)',   fg: 'var(--rd-red)' },
    ghost:   { bg: 'transparent',            bd: 'rgba(255,255,255,0.10)', fg: '#a8a8a8' },
  };
  const t = active ? tones.gold : tones[tone] || tones.default;
  const pad = size === 'sm' ? '5px 10px' : size === 'lg' ? '10px 16px' : '7px 12px';
  return (
    <button
      onClick={onClick}
      style={{
        display: 'inline-flex', alignItems: 'center', gap: 6,
        padding: pad,
        borderRadius: 999,
        border: `1px solid ${t.bd}`,
        background: t.bg,
        color: t.fg,
        fontFamily: 'var(--rd-mono)',
        fontSize: size === 'sm' ? 11 : 12,
        fontWeight: 500,
        letterSpacing: '0.02em',
        cursor: 'pointer',
        transition: 'transform 80ms ease, background 120ms ease',
        boxShadow: glow ? `0 0 0 1px ${t.bd}, 0 0 16px ${t.bd}` : 'none',
        ...style,
      }}
      onMouseDown={e => e.currentTarget.style.transform = 'scale(0.96)'}
      onMouseUp={e => e.currentTarget.style.transform = 'scale(1)'}
      onMouseLeave={e => e.currentTarget.style.transform = 'scale(1)'}
    >
      {icon}
      {children}
    </button>
  );
}

// ─────────────────────────────────────────────────────────────
// Primary action button
// ─────────────────────────────────────────────────────────────
function Btn({ children, onClick, kind = 'primary', icon, full, style = {}, disabled }) {
  const kinds = {
    primary: { bg: 'var(--rd-gold)', fg: '#0a0a0a', bd: 'transparent' },
    ghost:   { bg: 'rgba(255,255,255,0.04)', fg: '#ededed', bd: 'rgba(255,255,255,0.10)' },
    danger:  { bg: 'rgba(255,90,90,0.12)',   fg: 'var(--rd-red)', bd: 'rgba(255,90,90,0.30)' },
  };
  const k = kinds[kind] || kinds.primary;
  return (
    <button
      onClick={onClick}
      disabled={disabled}
      style={{
        display: 'inline-flex', alignItems: 'center', justifyContent: 'center', gap: 8,
        padding: '12px 18px', borderRadius: 12,
        border: `1px solid ${k.bd}`,
        background: k.bg, color: k.fg,
        fontFamily: 'var(--rd-display)', fontSize: 13,
        fontWeight: 600, letterSpacing: '0.04em', textTransform: 'uppercase',
        cursor: disabled ? 'not-allowed' : 'pointer',
        width: full ? '100%' : 'auto',
        opacity: disabled ? 0.4 : 1,
        ...style,
      }}
    >
      {icon}{children}
    </button>
  );
}

// ─────────────────────────────────────────────────────────────
// Sheet — bottom modal sliding up
// ─────────────────────────────────────────────────────────────
function Sheet({ open, onClose, title, children, height = 'auto' }) {
  return (
    <div
      style={{
        position: 'absolute', inset: 0, zIndex: 50,
        pointerEvents: open ? 'auto' : 'none',
      }}
    >
      <div
        onClick={onClose}
        style={{
          position: 'absolute', inset: 0,
          background: 'rgba(0,0,0,0.55)',
          backdropFilter: 'blur(4px)',
          opacity: open ? 1 : 0,
          transition: 'opacity 200ms ease',
        }}
      />
      <div
        style={{
          position: 'absolute', left: 0, right: 0, bottom: 0,
          background: '#141414',
          borderTopLeftRadius: 22, borderTopRightRadius: 22,
          border: '1px solid rgba(255,255,255,0.08)',
          borderBottom: 0,
          maxHeight: '88%',
          height,
          transform: open ? 'translateY(0)' : 'translateY(105%)',
          transition: 'transform 260ms cubic-bezier(.22,.61,.36,1)',
          display: 'flex', flexDirection: 'column',
          overflow: 'hidden',
        }}
      >
        {/* grip */}
        <div style={{ display: 'flex', justifyContent: 'center', padding: '10px 0 4px' }}>
          <div style={{ width: 40, height: 4, borderRadius: 2, background: 'rgba(255,255,255,0.18)' }} />
        </div>
        {title && (
          <div style={{
            padding: '6px 20px 14px',
            display: 'flex', alignItems: 'center', justifyContent: 'space-between',
            borderBottom: '1px solid rgba(255,255,255,0.06)',
          }}>
            <div style={{
              fontFamily: 'var(--rd-display)',
              fontSize: 16, fontWeight: 600, letterSpacing: '0.02em',
            }}>{title}</div>
            <button onClick={onClose} style={{
              background: 'transparent', border: 0, color: '#8a8a8a',
              cursor: 'pointer', padding: 6, display: 'flex',
            }}>
              <Icon name="x" size={18} />
            </button>
          </div>
        )}
        <div style={{ flex: 1, overflow: 'auto' }}>
          {children}
        </div>
      </div>
    </div>
  );
}

// ─────────────────────────────────────────────────────────────
// Mastery slider — 3-state segmented control (Concept / Drilled / Mat Legal)
// ─────────────────────────────────────────────────────────────
function MasterySlider({ value, onChange }) {
  const states = [
    { id: 1, label: 'Concept',   sub: 'Theoretical',   color: '#8a8a8a' },
    { id: 2, label: 'Drilled',   sub: 'Static drill',  color: 'var(--rd-green)' },
    { id: 3, label: 'Mat Legal', sub: 'Live sparring', color: 'var(--rd-gold)' },
  ];
  return (
    <div>
      <div style={{
        position: 'relative',
        display: 'grid', gridTemplateColumns: '1fr 1fr 1fr',
        gap: 4, padding: 4,
        background: '#0c0c0c',
        border: '1px solid rgba(255,255,255,0.06)',
        borderRadius: 14,
      }}>
        {states.map(s => {
          const active = value === s.id;
          const matLegal = active && s.id === 3;
          return (
            <button
              key={s.id}
              onClick={() => onChange(s.id)}
              style={{
                padding: '10px 6px',
                borderRadius: 10,
                border: 0,
                background: active ? (s.id === 3 ? 'rgba(245,184,39,0.14)' : s.id === 2 ? 'rgba(57,217,138,0.12)' : 'rgba(255,255,255,0.06)') : 'transparent',
                boxShadow: matLegal ? '0 0 24px rgba(245,184,39,0.35), inset 0 0 0 1px rgba(245,184,39,0.45)' : 'none',
                color: active ? s.color : '#5a5a5a',
                cursor: 'pointer',
                display: 'flex', flexDirection: 'column', alignItems: 'center', gap: 2,
                fontFamily: 'var(--rd-display)',
                transition: 'all 160ms ease',
              }}
            >
              <span style={{ fontSize: 12, fontWeight: 600, letterSpacing: '0.04em', textTransform: 'uppercase' }}>{s.label}</span>
              <span style={{ fontSize: 9.5, fontFamily: 'var(--rd-mono)', opacity: 0.7 }}>{s.sub}</span>
            </button>
          );
        })}
      </div>
    </div>
  );
}

// ─────────────────────────────────────────────────────────────
// Progress meter — small horizontal bar for branch nodes
// ─────────────────────────────────────────────────────────────
function ProgressMeter({ done, drilled, total, height = 4 }) {
  const pctDone = total ? (done / total) * 100 : 0;
  const pctDrilled = total ? (drilled / total) * 100 : 0;
  return (
    <div style={{
      width: '100%', height, borderRadius: 999,
      background: 'rgba(255,255,255,0.06)', overflow: 'hidden',
      position: 'relative',
    }}>
      <div style={{
        position: 'absolute', inset: 0, width: pctDrilled + '%',
        background: 'var(--rd-green)', opacity: 0.35,
      }} />
      <div style={{
        position: 'absolute', inset: 0, width: pctDone + '%',
        background: 'var(--rd-gold)',
      }} />
    </div>
  );
}

// ─────────────────────────────────────────────────────────────
// Icon — lucide-style minimal stroke icons
// ─────────────────────────────────────────────────────────────
function Icon({ name, size = 16, color = 'currentColor', stroke = 1.75 }) {
  const props = {
    width: size, height: size, viewBox: '0 0 24 24', fill: 'none',
    stroke: color, strokeWidth: stroke, strokeLinecap: 'round', strokeLinejoin: 'round',
  };
  switch (name) {
    case 'tree':       return (<svg {...props}><circle cx="12" cy="4" r="2"/><circle cx="6" cy="12" r="2"/><circle cx="18" cy="12" r="2"/><circle cx="9" cy="20" r="2"/><circle cx="15" cy="20" r="2"/><path d="M12 6v3M11 11l-3 0M13 11l3 0M7 14l1 4M17 14l-1 4"/></svg>);
    case 'book':       return (<svg {...props}><path d="M4 19.5A2.5 2.5 0 0 1 6.5 17H20V3H6.5A2.5 2.5 0 0 0 4 5.5v14z"/><path d="M4 19.5A2.5 2.5 0 0 0 6.5 22H20v-5"/></svg>);
    case 'target':     return (<svg {...props}><circle cx="12" cy="12" r="9"/><circle cx="12" cy="12" r="5"/><circle cx="12" cy="12" r="1.5" fill="currentColor"/></svg>);
    case 'skull':      return (<svg {...props}><path d="M5 13a7 7 0 0 1 14 0v3a2 2 0 0 1-2 2h-1v3h-2v-3h-4v3H8v-3H7a2 2 0 0 1-2-2v-3z"/><circle cx="9" cy="13" r="1.5" fill="currentColor"/><circle cx="15" cy="13" r="1.5" fill="currentColor"/></svg>);
    case 'x':          return (<svg {...props}><path d="M18 6L6 18M6 6l12 12"/></svg>);
    case 'plus':       return (<svg {...props}><path d="M12 5v14M5 12h14"/></svg>);
    case 'check':      return (<svg {...props}><path d="M5 12l5 5L20 7"/></svg>);
    case 'chevron':    return (<svg {...props}><path d="M9 6l6 6-6 6"/></svg>);
    case 'arrowleft':  return (<svg {...props}><path d="M19 12H5M12 19l-7-7 7-7"/></svg>);
    case 'play':       return (<svg {...props}><polygon points="6,4 20,12 6,20" fill="currentColor" stroke="none"/></svg>);
    case 'youtube':    return (<svg {...props}><rect x="2" y="5" width="20" height="14" rx="3"/><polygon points="10,9 16,12 10,15" fill="currentColor" stroke="none"/></svg>);
    case 'flame':      return (<svg {...props}><path d="M12 2c1 4 5 6 5 11a5 5 0 0 1-10 0c0-3 2-4 2-7 1 2 3 2 3 -4z"/></svg>);
    case 'shield':     return (<svg {...props}><path d="M12 22s8-3 8-12V5l-8-3-8 3v5c0 9 8 12 8 12z"/></svg>);
    case 'zap':        return (<svg {...props}><polygon points="13,2 4,14 11,14 10,22 20,10 13,10" /></svg>);
    case 'alert':      return (<svg {...props}><path d="M12 3l10 18H2L12 3z"/><path d="M12 10v5M12 18v.5"/></svg>);
    case 'trophy':     return (<svg {...props}><path d="M8 3h8v4a4 4 0 0 1-8 0V3z"/><path d="M16 5h3v2a3 3 0 0 1-3 3M8 5H5v2a3 3 0 0 0 3 3"/><path d="M10 14h4v3h-4zM8 21h8M9 17h6v4H9z"/></svg>);
    case 'lock':       return (<svg {...props}><rect x="4" y="11" width="16" height="10" rx="2"/><path d="M8 11V7a4 4 0 0 1 8 0v4"/></svg>);
    case 'edit':       return (<svg {...props}><path d="M12 20h9M16.5 3.5a2.1 2.1 0 1 1 3 3L7 19l-4 1 1-4L16.5 3.5z"/></svg>);
    case 'note':       return (<svg {...props}><path d="M14 3H6a2 2 0 0 0-2 2v14a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2V9l-6-6z"/><path d="M14 3v6h6M8 13h8M8 17h5"/></svg>);
    case 'calendar':   return (<svg {...props}><rect x="3" y="5" width="18" height="16" rx="2"/><path d="M16 3v4M8 3v4M3 11h18"/></svg>);
    case 'fork':       return (<svg {...props}><circle cx="6" cy="4" r="2"/><circle cx="6" cy="20" r="2"/><circle cx="18" cy="12" r="2"/><path d="M6 6v4a2 2 0 0 0 2 2h8M6 14v4"/></svg>);
    case 'dot':        return (<svg {...props}><circle cx="12" cy="12" r="3" fill="currentColor" stroke="none"/></svg>);
    case 'flag':       return (<svg {...props}><path d="M4 22V4M4 4h12l-2 4 2 4H4"/></svg>);
    case 'trash':      return (<svg {...props}><path d="M3 6h18M8 6V4a2 2 0 0 1 2-2h4a2 2 0 0 1 2 2v2M6 6l1 14a2 2 0 0 0 2 2h6a2 2 0 0 0 2-2l1-14"/></svg>);
    default: return null;
  }
}

// ─────────────────────────────────────────────────────────────
// Section header
// ─────────────────────────────────────────────────────────────
function SectionHeader({ children, sub, right }) {
  return (
    <div style={{ display: 'flex', alignItems: 'flex-end', justifyContent: 'space-between', marginBottom: 10 }}>
      <div>
        <div style={{
          fontFamily: 'var(--rd-display)', fontSize: 11, fontWeight: 600,
          color: '#5a5a5a', letterSpacing: '0.14em', textTransform: 'uppercase',
        }}>{children}</div>
        {sub && <div style={{ fontFamily: 'var(--rd-mono)', fontSize: 11, color: '#6a6a6a', marginTop: 4 }}>{sub}</div>}
      </div>
      {right}
    </div>
  );
}

// ─────────────────────────────────────────────────────────────
// Card surface
// ─────────────────────────────────────────────────────────────
function Card({ children, style = {}, onClick, pad = 16 }) {
  return (
    <div onClick={onClick} style={{
      background: '#141414',
      border: '1px solid rgba(255,255,255,0.06)',
      borderRadius: 16,
      padding: pad,
      cursor: onClick ? 'pointer' : 'default',
      ...style,
    }}>{children}</div>
  );
}

Object.assign(window, { Chip, Btn, Sheet, MasterySlider, ProgressMeter, Icon, SectionHeader, Card });
