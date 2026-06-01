// app.jsx — RollDex main shell
const { useState: useS_AP, useEffect: useE_AP } = React;

const TWEAK_DEFAULTS = /*EDITMODE-BEGIN*/{
  "accent": "gold",
  "density": "regular",
  "showAlertBanner": true,
  "displayFont": "Space Grotesk",
  "frame": "phone"
}/*EDITMODE-END*/;

const ACCENTS = {
  gold:   { primary: '#f5b827', primaryRgb: '245,184,39',  green: '#39d98a', red: '#ff5a5a' },
  neon:   { primary: '#c8ff36', primaryRgb: '200,255,54',  green: '#39d98a', red: '#ff5a5a' },
  crimson:{ primary: '#ff3d6a', primaryRgb: '255,61,106',  green: '#39d98a', red: '#ff8800' },
  ice:    { primary: '#7ad9ff', primaryRgb: '122,217,255', green: '#39d98a', red: '#ff5a5a' },
};

// Bottom nav
function BottomNav({ tab, setTab, alertCount }) {
  const items = [
    { id: 'tree',     icon: 'tree',  label: 'Skill Tree' },
    { id: 'training', icon: 'note',  label: 'Training' },
    { id: 'gameplan', icon: 'fork',  label: 'Gameplan' },
    { id: 'nemesis',  icon: 'skull', label: 'Nemesis', badge: alertCount },
  ];
  return (
    <div style={{
      position: 'absolute', left: 0, right: 0, bottom: 0,
      background: 'rgba(10,10,10,0.92)',
      backdropFilter: 'blur(20px) saturate(160%)',
      WebkitBackdropFilter: 'blur(20px) saturate(160%)',
      borderTop: '1px solid rgba(255,255,255,0.06)',
      paddingBottom: 14,
      zIndex: 40,
    }}>
      <div style={{ display: 'grid', gridTemplateColumns: 'repeat(4,1fr)' }}>
        {items.map(it => {
          const active = tab === it.id;
          return (
            <button key={it.id} onClick={() => setTab(it.id)} style={{
              background: 'transparent', border: 0, cursor: 'pointer',
              padding: '12px 4px 8px',
              display: 'flex', flexDirection: 'column', alignItems: 'center', gap: 4,
              color: active ? 'var(--rd-gold)' : '#5a5a5a',
              position: 'relative',
              transition: 'color 160ms ease',
            }}>
              {active && (
                <div style={{
                  position: 'absolute', top: 0, left: '30%', right: '30%', height: 2,
                  background: 'var(--rd-gold)',
                  boxShadow: '0 0 8px var(--rd-gold)',
                  borderRadius: 2,
                }}/>
              )}
              <div style={{ position: 'relative' }}>
                <Icon name={it.icon} size={20} stroke={active ? 2 : 1.6}/>
                {it.badge > 0 && (
                  <div style={{
                    position: 'absolute', top: -4, right: -8,
                    minWidth: 14, height: 14, borderRadius: 999,
                    background: 'var(--rd-red)', color: '#0a0a0a',
                    display: 'flex', alignItems: 'center', justifyContent: 'center',
                    fontFamily: 'var(--rd-mono)', fontSize: 9, fontWeight: 700,
                    padding: '0 4px',
                    boxShadow: '0 0 8px rgba(255,90,90,0.6)',
                  }}>{it.badge}</div>
                )}
              </div>
              <div style={{
                fontFamily: 'var(--rd-display)', fontSize: 9.5,
                fontWeight: 600, letterSpacing: '0.10em', textTransform: 'uppercase',
              }}>{it.label}</div>
            </button>
          );
        })}
      </div>
    </div>
  );
}

// App header
function AppHeader({ tab }) {
  const titles = { tree: 'RollDex', training: 'RollDex', gameplan: 'RollDex', nemesis: 'RollDex' };
  return (
    <div style={{
      padding: '14px 16px 10px',
      display: 'flex', alignItems: 'center', justifyContent: 'space-between',
      borderBottom: '1px solid rgba(255,255,255,0.04)',
    }}>
      <div style={{ display: 'flex', alignItems: 'center', gap: 8 }}>
        <div style={{
          width: 26, height: 26, borderRadius: 7,
          background: 'var(--rd-gold)',
          display: 'flex', alignItems: 'center', justifyContent: 'center',
          boxShadow: '0 0 16px rgba(245,184,39,0.35)',
          position: 'relative',
        }}>
          {/* Logo glyph: stylized "R" knot */}
          <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="#0a0a0a" strokeWidth="2.4" strokeLinecap="round" strokeLinejoin="round">
            <path d="M5 4v16M5 4h7a4 4 0 0 1 0 8H5M12 12l6 8"/>
          </svg>
        </div>
        <div>
          <div style={{
            fontFamily: 'var(--rd-display)', fontSize: 16, fontWeight: 700,
            letterSpacing: '0.02em', color: '#ededed',
          }}>ROLLDEX</div>
        </div>
      </div>
      <div style={{ display: 'flex', alignItems: 'center', gap: 4 }}>
        <div style={{
          padding: '4px 9px', borderRadius: 999,
          background: 'rgba(245,184,39,0.10)',
          border: '1px solid rgba(245,184,39,0.30)',
          color: 'var(--rd-gold)',
          fontFamily: 'var(--rd-mono)', fontSize: 10, fontWeight: 600,
          letterSpacing: '0.06em', display: 'inline-flex', alignItems: 'center', gap: 4,
        }}>
          <Icon name="flame" size={11}/> 6 DAY
        </div>
      </div>
    </div>
  );
}

// Toast / flash
function Flash() {
  const store = useStore();
  if (!store.flash) return null;
  const { msg, tone } = store.flash;
  const isCelebrate = tone === 'celebrate';
  return (
    <div style={{
      position: 'absolute', top: 64, left: 16, right: 16, zIndex: 60,
      pointerEvents: 'none',
    }}>
      <div style={{
        padding: isCelebrate ? '14px 16px' : '10px 14px',
        borderRadius: 12,
        background: isCelebrate
          ? 'linear-gradient(90deg, rgba(245,184,39,0.92), rgba(245,184,39,0.82))'
          : tone === 'gold' ? 'rgba(245,184,39,0.92)' : 'rgba(57,217,138,0.92)',
        color: '#0a0a0a',
        boxShadow: isCelebrate
          ? '0 8px 32px rgba(245,184,39,0.45), 0 0 0 1px rgba(245,184,39,0.5)'
          : '0 4px 16px rgba(0,0,0,0.4)',
        animation: 'rd-pop 220ms cubic-bezier(.16,1,.3,1)',
        display: 'flex', alignItems: 'center', gap: 8,
      }}>
        <Icon name={isCelebrate ? 'trophy' : 'check'} size={isCelebrate ? 18 : 14} stroke={2.4} color="#0a0a0a"/>
        <div style={{
          fontFamily: 'var(--rd-display)',
          fontSize: isCelebrate ? 14 : 12.5, fontWeight: 700,
          letterSpacing: isCelebrate ? '0.06em' : '0.02em',
          textTransform: isCelebrate ? 'uppercase' : 'none',
        }}>{msg}</div>
      </div>
    </div>
  );
}

// Global nemesis alert pinned banner (shows when not on nemesis tab)
function GlobalAlertBar({ onTap }) {
  const store = useStore();
  if (store.alerts.length === 0) return null;
  return (
    <button onClick={onTap} style={{
      width: '100%', padding: '8px 16px',
      background: 'rgba(255,90,90,0.06)',
      border: 0,
      borderBottom: '1px solid rgba(255,90,90,0.20)',
      color: 'var(--rd-red)',
      display: 'flex', alignItems: 'center', justifyContent: 'space-between', gap: 8,
      cursor: 'pointer',
    }}>
      <div style={{ display: 'flex', alignItems: 'center', gap: 8 }}>
        <Icon name="alert" size={13} stroke={2.2}/>
        <span style={{ fontFamily: 'var(--rd-display)', fontSize: 11, fontWeight: 700, letterSpacing: '0.14em' }}>
          NEMESIS ALERT · {store.alerts.length}
        </span>
      </div>
      <Icon name="chevron" size={13}/>
    </button>
  );
}

// Phone shell (custom — no fake iOS chrome)
function PhoneShell({ children }) {
  const W = 392, H = 800;
  return (
    <div style={{
      position: 'relative',
      width: W, height: H,
      borderRadius: 44,
      background: '#0a0a0a',
      border: '1px solid rgba(255,255,255,0.10)',
      boxShadow: `
        0 0 0 8px #050505,
        0 0 0 9px rgba(255,255,255,0.04),
        0 40px 120px -20px rgba(0,0,0,0.6),
        0 20px 60px -20px rgba(245,184,39,0.05)
      `,
      overflow: 'hidden',
    }}>
      {/* notch */}
      <div style={{
        position: 'absolute', top: 12, left: '50%', transform: 'translateX(-50%)',
        width: 112, height: 28, borderRadius: 999,
        background: '#000',
        zIndex: 100,
      }}/>
      {/* time / status bar */}
      <div style={{
        position: 'absolute', top: 14, left: 0, right: 0,
        display: 'flex', justifyContent: 'space-between', padding: '0 28px',
        fontFamily: 'var(--rd-mono)', fontSize: 12, color: '#a8a8a8', zIndex: 99,
      }}>
        <span>20:47</span>
        <span style={{ width: 112 }}/>
        <span style={{ display: 'inline-flex', gap: 4, alignItems: 'center' }}>
          <span style={{ width: 14, height: 8, border: '1.5px solid #a8a8a8', borderRadius: 2, position: 'relative' }}>
            <span style={{ position: 'absolute', inset: 1, background: 'var(--rd-gold)', borderRadius: 1, width: '70%' }}/>
          </span>
        </span>
      </div>
      <div style={{ position: 'absolute', inset: 0, paddingTop: 52, display: 'flex', flexDirection: 'column' }}>
        {children}
      </div>
    </div>
  );
}

// Main app
function App() {
  const store = useStoreImpl();
  const [t, setTweak] = useTweaks(TWEAK_DEFAULTS);
  const [tab, setTab] = useS_AP('tree');

  const accent = ACCENTS[t.accent] || ACCENTS.gold;

  // apply CSS vars
  useE_AP(() => {
    const root = document.documentElement;
    root.style.setProperty('--rd-gold', accent.primary);
    root.style.setProperty('--rd-gold-rgb', accent.primaryRgb);
    root.style.setProperty('--rd-green', accent.green);
    root.style.setProperty('--rd-red', accent.red);
    root.style.setProperty('--rd-display', `'${t.displayFont}', 'Space Grotesk', system-ui, sans-serif`);
  }, [t.accent, t.displayFont, accent]);

  const Content = () => {
    if (tab === 'tree') return <SkillTreeModule/>;
    if (tab === 'training') return <TrainingModule/>;
    if (tab === 'gameplan') return <GameplanModule/>;
    if (tab === 'nemesis') return <NemesisModule/>;
    return null;
  };

  const scrollRef = React.useRef(null);
  useE_AP(() => {
    // scroll content back to top on tab change
    if (scrollRef.current) scrollRef.current.scrollTop = 0;
  }, [tab]);

  return (
    <StoreCtx.Provider value={store}>
      <div style={{
        minHeight: '100vh', width: '100%',
        display: 'flex', alignItems: 'center', justifyContent: 'center',
        background: `
          radial-gradient(60% 50% at 20% 10%, rgba(245,184,39,0.04), transparent 60%),
          radial-gradient(40% 40% at 90% 90%, rgba(255,90,90,0.03), transparent 60%),
          #050505
        `,
        padding: '40px 24px',
        boxSizing: 'border-box',
        fontFamily: 'system-ui, -apple-system, "SF Pro Text", Helvetica, sans-serif',
        color: '#ededed',
      }}>
        <PhoneShell>
          <AppHeader tab={tab}/>
          {t.showAlertBanner && tab !== 'nemesis' && (
            <GlobalAlertBar onTap={() => setTab('nemesis')} />
          )}
          <Flash/>
          <div ref={scrollRef} style={{
            flex: 1, overflowY: 'auto', overflowX: 'hidden',
            paddingBottom: 70,
          }}>
            <Content/>
          </div>
          <BottomNav tab={tab} setTab={setTab} alertCount={store.alerts.length}/>
        </PhoneShell>

        <TweaksPanel>
          <TweakSection label="Aesthetic"/>
          <TweakColor
            label="Accent"
            value={accent.primary}
            options={['#f5b827', '#c8ff36', '#ff3d6a', '#7ad9ff']}
            onChange={(v) => {
              const found = Object.entries(ACCENTS).find(([_, a]) => a.primary === v);
              if (found) setTweak('accent', found[0]);
            }}
          />
          <TweakSelect
            label="Display font"
            value={t.displayFont}
            options={['Space Grotesk', 'Geist', 'IBM Plex Sans', 'JetBrains Mono', 'Bebas Neue']}
            onChange={(v) => setTweak('displayFont', v)}
          />
          <TweakToggle
            label="Global alert banner"
            value={t.showAlertBanner}
            onChange={(v) => setTweak('showAlertBanner', v)}
          />
        </TweaksPanel>
      </div>
    </StoreCtx.Provider>
  );
}

// Mount
ReactDOM.createRoot(document.getElementById('root')).render(<App/>);
