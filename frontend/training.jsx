// training.jsx — Frictionless session log
const { useState: useS_TR, useMemo: useM_TR } = React;

// Tech picker — choose from skill tree
function TechPicker({ open, onClose, onPick, selected = [] }) {
  const store = useStore();
  const [filter, setFilter] = useS_TR('all');
  const techs = useM_TR(() => {
    if (filter === 'all') return store.techniques;
    return store.techniques.filter(t => t.branch === filter);
  }, [filter, store.techniques]);

  return (
    <Sheet open={open} onClose={onClose} title="WHAT CLICKED?">
      <div style={{ padding: '12px 20px 24px' }}>
        <div style={{
          display: 'flex', gap: 6, overflowX: 'auto', paddingBottom: 12, marginBottom: 4,
          scrollbarWidth: 'none',
        }}>
          <Chip size="sm" active={filter === 'all'} onClick={() => setFilter('all')}>All</Chip>
          {store.branches.map(b => (
            <Chip key={b.id} size="sm" active={filter === b.id} onClick={() => setFilter(b.id)}>{b.name}</Chip>
          ))}
        </div>
        <div style={{ display: 'flex', flexDirection: 'column', gap: 6 }}>
          {techs.map(t => {
            const m = store.techMastery[t.id] || 0;
            const picked = selected.includes(t.id);
            return (
              <button key={t.id} onClick={() => onPick(t.id)} style={{
                display: 'flex', alignItems: 'center', gap: 10,
                padding: '10px 12px',
                background: picked ? 'rgba(245,184,39,0.10)' : '#0e0e0e',
                border: `1px solid ${picked ? 'rgba(245,184,39,0.40)' : 'rgba(255,255,255,0.06)'}`,
                borderRadius: 10,
                color: '#ededed', cursor: 'pointer', textAlign: 'left',
              }}>
                <div style={{
                  width: 8, height: 8, borderRadius: 999,
                  background: masteryColor(m),
                }} />
                <div style={{ flex: 1 }}>
                  <div style={{ fontFamily: 'var(--rd-display)', fontSize: 14, fontWeight: 600 }}>{t.name}</div>
                  <div style={{ fontFamily: 'var(--rd-mono)', fontSize: 10.5, color: '#7a7a7a' }}>
                    {store.branches.find(b => b.id === t.branch)?.name} · {masteryLabel(m)}
                  </div>
                </div>
                {picked
                  ? <Icon name="check" size={16} color="var(--rd-gold)"/>
                  : <Icon name="plus" size={14} color="#5a5a5a"/>
                }
              </button>
            );
          })}
        </div>
      </div>
    </Sheet>
  );
}

// Log session sheet
function LogSessionSheet({ open, onClose, onSubmit }) {
  const store = useStore();
  const today = new Date().toISOString().slice(0, 10);
  const [date] = useS_TR(today);
  const [sessType, setSessType] = useS_TR('No-Gi');
  const [context, setContext] = useS_TR('Sparring');
  const [clicked, setClicked] = useS_TR([]);
  const [struggles, setStruggles] = useS_TR([]);
  const [note, setNote] = useS_TR('');
  const [pickerOpen, setPickerOpen] = useS_TR(false);
  const [nemesisInput, setNemesisInput] = useS_TR({ partner: '', problem: '' });

  const reset = () => { setClicked([]); setStruggles([]); setNote(''); setNemesisInput({ partner: '', problem: '' }); };

  const submit = () => {
    onSubmit({ date, type: sessType, context, clicked, struggles, note });
    if (nemesisInput.partner.trim() && nemesisInput.problem.trim()) {
      store.logNemesis(nemesisInput.partner.trim(), nemesisInput.problem.trim());
    }
    reset();
    onClose();
  };

  const toggleStruggle = (s) => {
    setStruggles(xs => xs.includes(s) ? xs.filter(x => x !== s) : [...xs, s]);
  };

  const togglePick = (id) => {
    setClicked(xs => xs.includes(id) ? xs.filter(x => x !== id) : [...xs, id]);
  };

  return (
    <Sheet open={open} onClose={onClose} title="LOG SESSION">
      <div style={{ padding: '12px 20px 24px', display: 'flex', flexDirection: 'column', gap: 18 }}>
        {/* Meta row */}
        <div style={{ display: 'flex', gap: 8, alignItems: 'center', fontFamily: 'var(--rd-mono)', fontSize: 12, color: '#a8a8a8' }}>
          <Icon name="calendar" size={14} color="#7a7a7a"/>
          <span>{date}</span>
        </div>

        <div>
          <div style={{ fontFamily: 'var(--rd-display)', fontSize: 11, fontWeight: 600, color: '#5a5a5a', letterSpacing: '0.14em', textTransform: 'uppercase', marginBottom: 8 }}>TYPE</div>
          <div style={{ display: 'flex', gap: 6 }}>
            {['Gi', 'No-Gi'].map(o => (
              <Chip key={o} active={sessType === o} onClick={() => setSessType(o)}>{o}</Chip>
            ))}
          </div>
        </div>

        <div>
          <div style={{ fontFamily: 'var(--rd-display)', fontSize: 11, fontWeight: 600, color: '#5a5a5a', letterSpacing: '0.14em', textTransform: 'uppercase', marginBottom: 8 }}>CONTEXT</div>
          <div style={{ display: 'flex', gap: 6 }}>
            {['Class', 'Sparring', 'Seminar', 'Open Mat'].map(o => (
              <Chip key={o} active={context === o} onClick={() => setContext(o)}>{o}</Chip>
            ))}
          </div>
        </div>

        <div>
          <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', marginBottom: 8 }}>
            <div style={{ fontFamily: 'var(--rd-display)', fontSize: 11, fontWeight: 600, color: '#5a5a5a', letterSpacing: '0.14em', textTransform: 'uppercase' }}>WHAT CLICKED?</div>
            <button onClick={() => setPickerOpen(true)} style={{
              background: 'rgba(245,184,39,0.10)', border: '1px solid rgba(245,184,39,0.30)',
              color: 'var(--rd-gold)', padding: '6px 10px', borderRadius: 8,
              fontFamily: 'var(--rd-mono)', fontSize: 11, cursor: 'pointer',
              display: 'inline-flex', alignItems: 'center', gap: 4,
            }}>
              <Icon name="plus" size={12}/> ADD
            </button>
          </div>
          {clicked.length === 0
            ? <div style={{ fontFamily: 'var(--rd-mono)', fontSize: 11, color: '#5a5a5a' }}>Tap ADD to pull a move from your Skill Tree. Anything you log here auto-upgrades to Mat Legal.</div>
            : <div style={{ display: 'flex', flexWrap: 'wrap', gap: 6 }}>
                {clicked.map(id => {
                  const t = getTech(id);
                  return <Chip key={id} tone="gold" onClick={() => togglePick(id)} icon={<Icon name="zap" size={12}/>}>{t.name}</Chip>;
                })}
              </div>
          }
        </div>

        <div>
          <div style={{ fontFamily: 'var(--rd-display)', fontSize: 11, fontWeight: 600, color: '#5a5a5a', letterSpacing: '0.14em', textTransform: 'uppercase', marginBottom: 8 }}>
            WHERE DID I STRUGGLE?
          </div>
          <div style={{ display: 'flex', flexWrap: 'wrap', gap: 6 }}>
            {store.struggleTags.map(s => (
              <Chip key={s} size="sm" active={struggles.includes(s)} onClick={() => toggleStruggle(s)}>{s}</Chip>
            ))}
          </div>
        </div>

        <div>
          <div style={{ fontFamily: 'var(--rd-display)', fontSize: 11, fontWeight: 600, color: '#5a5a5a', letterSpacing: '0.14em', textTransform: 'uppercase', marginBottom: 8 }}>
            MICRO-NOTE
          </div>
          <input
            value={note}
            onChange={e => setNote(e.target.value)}
            placeholder="one-line takeaway…"
            style={{
              width: '100%', padding: '12px 14px',
              background: '#0c0c0c', border: '1px solid rgba(255,255,255,0.08)',
              borderRadius: 12, color: '#ededed',
              fontFamily: 'var(--rd-mono)', fontSize: 13, outline: 'none',
              boxSizing: 'border-box',
            }}
          />
        </div>

        <div>
          <div style={{ fontFamily: 'var(--rd-display)', fontSize: 11, fontWeight: 600, color: '#5a5a5a', letterSpacing: '0.14em', textTransform: 'uppercase', marginBottom: 8 }}>
            NEMESIS LOG <span style={{ color: '#3a3a3a', textTransform: 'none', letterSpacing: 0, fontFamily: 'var(--rd-mono)' }}>· optional</span>
          </div>
          <div style={{ display: 'flex', gap: 6 }}>
            <input
              value={nemesisInput.partner}
              onChange={e => setNemesisInput({ ...nemesisInput, partner: e.target.value })}
              placeholder="Partner"
              style={{
                flex: '0 0 38%', padding: '10px 12px',
                background: '#0c0c0c', border: '1px solid rgba(255,255,255,0.08)',
                borderRadius: 10, color: '#ededed',
                fontFamily: 'var(--rd-mono)', fontSize: 12, outline: 'none',
                boxSizing: 'border-box', minWidth: 0,
              }}
            />
            <input
              value={nemesisInput.problem}
              onChange={e => setNemesisInput({ ...nemesisInput, problem: e.target.value })}
              placeholder="Problem (e.g. Guillotine)"
              style={{
                flex: 1, padding: '10px 12px',
                background: '#0c0c0c', border: '1px solid rgba(255,255,255,0.08)',
                borderRadius: 10, color: '#ededed',
                fontFamily: 'var(--rd-mono)', fontSize: 12, outline: 'none',
                boxSizing: 'border-box', minWidth: 0,
              }}
            />
          </div>
        </div>

        <Btn full onClick={submit} icon={<Icon name="check" size={16}/>}>SAVE SESSION</Btn>
      </div>

      <TechPicker
        open={pickerOpen}
        onClose={() => setPickerOpen(false)}
        onPick={togglePick}
        selected={clicked}
      />
    </Sheet>
  );
}

// Session card in the list
function SessionCard({ session }) {
  const store = useStore();
  return (
    <Card pad={14}>
      <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', marginBottom: 10 }}>
        <div style={{ display: 'flex', gap: 8, alignItems: 'center' }}>
          <div style={{
            fontFamily: 'var(--rd-mono)', fontSize: 11, color: '#a8a8a8',
            letterSpacing: '0.04em',
          }}>{session.date}</div>
          <span style={{ color: '#3a3a3a' }}>·</span>
          <span style={{
            fontFamily: 'var(--rd-mono)', fontSize: 11, color: '#a8a8a8',
            letterSpacing: '0.04em',
          }}>{session.type}</span>
          <span style={{ color: '#3a3a3a' }}>·</span>
          <span style={{
            fontFamily: 'var(--rd-mono)', fontSize: 11, color: '#a8a8a8',
            letterSpacing: '0.04em',
          }}>{session.context}</span>
        </div>
      </div>

      {session.clicked.length > 0 && (
        <div style={{ marginBottom: 10 }}>
          <div style={{ fontFamily: 'var(--rd-mono)', fontSize: 9.5, color: 'var(--rd-gold)', letterSpacing: '0.14em', marginBottom: 6 }}>
            CLICKED
          </div>
          <div style={{ display: 'flex', flexWrap: 'wrap', gap: 5 }}>
            {session.clicked.map(id => {
              const t = getTech(id);
              return t ? <Chip key={id} size="sm" tone="gold" icon={<Icon name="zap" size={10}/>}>{t.name}</Chip> : null;
            })}
          </div>
        </div>
      )}

      {session.struggles.length > 0 && (
        <div style={{ marginBottom: session.note ? 10 : 0 }}>
          <div style={{ fontFamily: 'var(--rd-mono)', fontSize: 9.5, color: 'var(--rd-red)', letterSpacing: '0.14em', marginBottom: 6 }}>
            STRUGGLED
          </div>
          <div style={{ display: 'flex', flexWrap: 'wrap', gap: 5 }}>
            {session.struggles.map(s => <Chip key={s} size="sm" tone="red">{s}</Chip>)}
          </div>
        </div>
      )}

      {session.note && (
        <div style={{
          marginTop: 4, padding: '8px 12px',
          background: '#0c0c0c', borderRadius: 8,
          fontFamily: 'var(--rd-mono)', fontSize: 12, color: '#dadada',
          fontStyle: 'italic',
        }}>"{session.note}"</div>
      )}
    </Card>
  );
}

function TrainingModule() {
  const store = useStore();
  const [logOpen, setLogOpen] = useS_TR(false);

  // Streak / stats
  const stats = useM_TR(() => {
    const total = store.sessions.length;
    const matLegal = Object.values(store.techMastery).filter(v => v === 3).length;
    const recent = store.sessions[0];
    return { total, matLegal, recent };
  }, [store.sessions, store.techMastery]);

  return (
    <div style={{ padding: '8px 16px 100px' }}>
      <div style={{
        display: 'flex', alignItems: 'center', justifyContent: 'space-between',
        marginBottom: 14,
      }}>
        <div>
          <div style={{ fontFamily: 'var(--rd-display)', fontSize: 22, fontWeight: 600, letterSpacing: '-0.01em' }}>Training Log</div>
          <div style={{ fontFamily: 'var(--rd-mono)', fontSize: 11, color: '#6a6a6a', marginTop: 2, letterSpacing: '0.04em' }}>
            {stats.total} sessions · {stats.matLegal} mat-legal moves
          </div>
        </div>
        <button onClick={() => setLogOpen(true)} style={{
          width: 44, height: 44, borderRadius: 14,
          background: 'var(--rd-gold)', color: '#0a0a0a',
          border: 0, cursor: 'pointer',
          display: 'flex', alignItems: 'center', justifyContent: 'center',
          boxShadow: '0 0 24px rgba(245,184,39,0.30)',
        }}>
          <Icon name="plus" size={20} stroke={2.5}/>
        </button>
      </div>

      <SectionHeader sub="Newest first">SESSIONS</SectionHeader>
      <div style={{ display: 'flex', flexDirection: 'column', gap: 10 }}>
        {store.sessions.map(s => <SessionCard key={s.id} session={s} />)}
      </div>

      <LogSessionSheet open={logOpen} onClose={() => setLogOpen(false)} onSubmit={store.addSession} />
    </div>
  );
}

Object.assign(window, { TrainingModule });
