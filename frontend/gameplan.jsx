// gameplan.jsx — Branching logic planner (If A -> then B -> else C)
const { useState: useS_GP } = React;

function GameplanCard({ gp, onDelete }) {
  const store = useStore();
  const techA = gp.a.techId ? getTech(gp.a.techId) : null;
  const techC = gp.c.techId ? getTech(gp.c.techId) : null;

  const StepRow = ({ letter, label, tech, color, tone }) => (
    <div style={{ display: 'flex', gap: 10, alignItems: 'flex-start' }}>
      <div style={{
        flexShrink: 0, marginTop: 2,
        width: 26, height: 26, borderRadius: 8,
        background: tone === 'gold' ? 'var(--rd-gold)' : tone === 'red' ? 'rgba(255,90,90,0.14)' : 'rgba(255,255,255,0.05)',
        color: tone === 'gold' ? '#0a0a0a' : tone === 'red' ? 'var(--rd-red)' : '#a8a8a8',
        border: tone === 'red' ? '1px solid rgba(255,90,90,0.30)' : 'none',
        display: 'flex', alignItems: 'center', justifyContent: 'center',
        fontFamily: 'var(--rd-mono)', fontSize: 12, fontWeight: 700,
      }}>{letter}</div>
      <div style={{ flex: 1 }}>
        <div style={{ fontFamily: 'var(--rd-display)', fontSize: 14, color: '#ededed', fontWeight: 500 }}>{label}</div>
        {tech && (
          <div style={{ display: 'inline-flex', alignItems: 'center', gap: 5, marginTop: 4 }}>
            <div style={{ width: 6, height: 6, borderRadius: 999, background: 'var(--rd-gold)' }}/>
            <span style={{ fontFamily: 'var(--rd-mono)', fontSize: 10.5, color: 'var(--rd-gold)', letterSpacing: '0.04em' }}>
              {tech.name}
            </span>
          </div>
        )}
      </div>
    </div>
  );

  return (
    <Card pad={16}>
      <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', marginBottom: 14 }}>
        <div>
          <div style={{ fontFamily: 'var(--rd-mono)', fontSize: 10.5, color: 'var(--rd-gold)', letterSpacing: '0.14em', textTransform: 'uppercase', marginBottom: 3 }}>
            POSITION
          </div>
          <div style={{ fontFamily: 'var(--rd-display)', fontSize: 17, fontWeight: 600, letterSpacing: '-0.005em' }}>{gp.position}</div>
        </div>
        <button onClick={() => onDelete(gp.id)} style={{
          background: 'transparent', border: 0, color: '#4a4a4a',
          cursor: 'pointer', padding: 6, display: 'flex',
        }}>
          <Icon name="trash" size={14}/>
        </button>
      </div>

      <div style={{ display: 'flex', flexDirection: 'column', gap: 12 }}>
        <StepRow letter="A" tone="gold" label={gp.a.label} tech={techA} />
        <div style={{ marginLeft: 12, paddingLeft: 16, borderLeft: '1px dashed rgba(255,255,255,0.14)', paddingTop: 4, paddingBottom: 4 }}>
          <div style={{ fontFamily: 'var(--rd-mono)', fontSize: 10, color: '#5a5a5a', letterSpacing: '0.14em', marginBottom: 8 }}>
            IF…
          </div>
          <StepRow letter="B" tone="ghost" label={gp.b.label} />
        </div>
        <StepRow letter="C" tone="red" label={gp.c.label} tech={techC} />
      </div>
    </Card>
  );
}

const POSITIONS = ['Closed Guard', 'Mount', 'Side Control', 'Back', 'Half Guard', 'Open Guard', 'Turtle', 'Standing'];

function NewGameplanSheet({ open, onClose }) {
  const store = useStore();
  const [position, setPosition] = useS_GP(POSITIONS[0]);
  const [a, setA] = useS_GP({ label: '', techId: null });
  const [b, setB] = useS_GP({ label: '' });
  const [c, setC] = useS_GP({ label: '', techId: null });
  const [pickerFor, setPickerFor] = useS_GP(null); // 'a' | 'c'

  const reset = () => {
    setPosition(POSITIONS[0]);
    setA({ label: '', techId: null });
    setB({ label: '' });
    setC({ label: '', techId: null });
  };

  const canSubmit = a.label.trim() && b.label.trim() && c.label.trim();

  const submit = () => {
    store.addGameplan({ position, a, b, c });
    reset();
    onClose();
  };

  const TechAttach = ({ value, onChange, slot }) => (
    <button onClick={() => setPickerFor(slot)} style={{
      display: 'inline-flex', alignItems: 'center', gap: 5,
      padding: '5px 9px', borderRadius: 8,
      background: value ? 'rgba(245,184,39,0.10)' : 'rgba(255,255,255,0.04)',
      border: `1px solid ${value ? 'rgba(245,184,39,0.30)' : 'rgba(255,255,255,0.08)'}`,
      color: value ? 'var(--rd-gold)' : '#7a7a7a',
      fontFamily: 'var(--rd-mono)', fontSize: 11,
      cursor: 'pointer',
    }}>
      <Icon name={value ? 'zap' : 'plus'} size={11}/>
      {value ? getTech(value)?.name : 'Link technique'}
    </button>
  );

  return (
    <Sheet open={open} onClose={onClose} title="NEW GAMEPLAN">
      <div style={{ padding: '12px 20px 24px', display: 'flex', flexDirection: 'column', gap: 18 }}>
        <div>
          <div style={{ fontFamily: 'var(--rd-display)', fontSize: 11, fontWeight: 600, color: '#5a5a5a', letterSpacing: '0.14em', textTransform: 'uppercase', marginBottom: 8 }}>
            POSITION
          </div>
          <div style={{ display: 'flex', flexWrap: 'wrap', gap: 6 }}>
            {POSITIONS.map(p => (
              <Chip key={p} size="sm" active={position === p} onClick={() => setPosition(p)}>{p}</Chip>
            ))}
          </div>
        </div>

        {[
          { key: 'a', state: a, setter: setA, letter: 'A', tone: 'gold', label: 'PRIMARY ATTACK', ph: 'e.g. Hip Bump Sweep', hasTech: true },
          { key: 'b', state: b, setter: setB, letter: 'B', tone: 'ghost', label: 'COUNTER REACTION', ph: 'If opponent posts far arm…', hasTech: false },
          { key: 'c', state: c, setter: setC, letter: 'C', tone: 'red', label: 'CHAIN FINISH', ph: '…transition to Kimura', hasTech: true },
        ].map(row => (
          <div key={row.key}>
            <div style={{ display: 'flex', alignItems: 'center', gap: 8, marginBottom: 8 }}>
              <div style={{
                width: 22, height: 22, borderRadius: 6,
                background: row.tone === 'gold' ? 'var(--rd-gold)' : row.tone === 'red' ? 'rgba(255,90,90,0.14)' : 'rgba(255,255,255,0.06)',
                color: row.tone === 'gold' ? '#0a0a0a' : row.tone === 'red' ? 'var(--rd-red)' : '#a8a8a8',
                display: 'flex', alignItems: 'center', justifyContent: 'center',
                fontFamily: 'var(--rd-mono)', fontSize: 11, fontWeight: 700,
              }}>{row.letter}</div>
              <div style={{ fontFamily: 'var(--rd-display)', fontSize: 11, fontWeight: 600, color: '#5a5a5a', letterSpacing: '0.14em' }}>
                {row.label}
              </div>
            </div>
            <input
              value={row.state.label}
              onChange={e => row.setter({ ...row.state, label: e.target.value })}
              placeholder={row.ph}
              style={{
                width: '100%', padding: '10px 12px',
                background: '#0c0c0c', border: '1px solid rgba(255,255,255,0.08)',
                borderRadius: 10, color: '#ededed',
                fontFamily: 'var(--rd-mono)', fontSize: 13, outline: 'none',
                boxSizing: 'border-box',
                marginBottom: row.hasTech ? 8 : 0,
              }}
            />
            {row.hasTech && (
              <TechAttach value={row.state.techId} slot={row.key} />
            )}
          </div>
        ))}

        <Btn full onClick={submit} disabled={!canSubmit} icon={<Icon name="check" size={16}/>}>
          SAVE GAMEPLAN
        </Btn>
      </div>

      {/* Tech picker overlay */}
      <Sheet open={!!pickerFor} onClose={() => setPickerFor(null)} title="LINK TECHNIQUE">
        <div style={{ padding: '12px 20px 24px', display: 'flex', flexDirection: 'column', gap: 6 }}>
          {store.techniques.map(t => (
            <button key={t.id} onClick={() => {
              if (pickerFor === 'a') setA({ ...a, techId: t.id, label: a.label || t.name });
              if (pickerFor === 'c') setC({ ...c, techId: t.id, label: c.label || t.name });
              setPickerFor(null);
            }} style={{
              padding: '10px 12px', borderRadius: 10,
              background: '#0e0e0e', border: '1px solid rgba(255,255,255,0.06)',
              color: '#ededed', cursor: 'pointer', textAlign: 'left',
              display: 'flex', alignItems: 'center', gap: 10,
            }}>
              <div style={{ width: 8, height: 8, borderRadius: 999, background: masteryColor(store.techMastery[t.id] || 0) }}/>
              <div style={{ flex: 1 }}>
                <div style={{ fontFamily: 'var(--rd-display)', fontSize: 14, fontWeight: 600 }}>{t.name}</div>
                <div style={{ fontFamily: 'var(--rd-mono)', fontSize: 10.5, color: '#7a7a7a' }}>
                  {store.branches.find(b => b.id === t.branch)?.name}
                </div>
              </div>
            </button>
          ))}
        </div>
      </Sheet>
    </Sheet>
  );
}

function GameplanModule() {
  const store = useStore();
  const [open, setOpen] = useS_GP(false);

  return (
    <div style={{ padding: '8px 16px 100px' }}>
      <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', marginBottom: 14 }}>
        <div>
          <div style={{ fontFamily: 'var(--rd-display)', fontSize: 22, fontWeight: 600, letterSpacing: '-0.01em' }}>Gameplan</div>
          <div style={{ fontFamily: 'var(--rd-mono)', fontSize: 11, color: '#6a6a6a', marginTop: 2, letterSpacing: '0.04em' }}>
            Branching logic for live rolling
          </div>
        </div>
        <button onClick={() => setOpen(true)} style={{
          width: 44, height: 44, borderRadius: 14,
          background: 'var(--rd-gold)', color: '#0a0a0a',
          border: 0, cursor: 'pointer',
          display: 'flex', alignItems: 'center', justifyContent: 'center',
          boxShadow: '0 0 24px rgba(245,184,39,0.30)',
        }}>
          <Icon name="plus" size={20} stroke={2.5}/>
        </button>
      </div>

      {/* Anti-panic banner */}
      <div style={{
        padding: '12px 14px', borderRadius: 12,
        background: 'rgba(245,184,39,0.06)',
        border: '1px solid rgba(245,184,39,0.20)',
        marginBottom: 14,
        display: 'flex', alignItems: 'flex-start', gap: 10,
      }}>
        <Icon name="zap" size={16} color="var(--rd-gold)"/>
        <div>
          <div style={{ fontFamily: 'var(--rd-display)', fontSize: 12, fontWeight: 600, color: 'var(--rd-gold)', letterSpacing: '0.04em', textTransform: 'uppercase' }}>
            Decision Tree, Not Improv
          </div>
          <div style={{ fontFamily: 'var(--rd-mono)', fontSize: 11, color: '#a8a8a8', marginTop: 3, lineHeight: 1.4 }}>
            Pre-load 3-step chains so live rolling becomes pattern-matching, not panic.
          </div>
        </div>
      </div>

      <SectionHeader>ACTIVE PLANS · {store.gameplans.length}</SectionHeader>
      <div style={{ display: 'flex', flexDirection: 'column', gap: 10 }}>
        {store.gameplans.map(gp => <GameplanCard key={gp.id} gp={gp} onDelete={store.deleteGameplan} />)}
        {store.gameplans.length === 0 && (
          <div style={{
            padding: 24, textAlign: 'center', borderRadius: 12,
            border: '1px dashed rgba(255,255,255,0.08)',
            fontFamily: 'var(--rd-mono)', fontSize: 12, color: '#5a5a5a',
          }}>No gameplans yet. Hit + to build one.</div>
        )}
      </div>

      <NewGameplanSheet open={open} onClose={() => setOpen(false)} />
    </div>
  );
}

Object.assign(window, { GameplanModule });
