// Acknowledgement only clears the exact generation sent, never later edits.
export function createAutosave(opts) {
  let timer, composing = false, inflight = false, stopped = false, conflicted = false;
  let generation = 0, acknowledged = 0, lockFree = false;
  let base = opts.baseUpdatedAt;
  const status = opts.status;
  function backup() { return opts.backup(opts.payload(), base); }
  function schedule() {
    if (stopped) return;
    generation++;
    backup();
    if (conflicted) { status('conflict'); return; }
    status('dirty');
    clearTimeout(timer);
    timer = setTimeout(save, opts.delay || 2000);
  }
  async function save() {
    if (stopped || conflicted || inflight || generation === acknowledged) return;
    if (composing) { timer = setTimeout(save, 500); return; }
    inflight = true;
    const sent = generation;
    const payload = opts.payload();
    status('saving');
    const controller = new AbortController();
    const timeout = setTimeout(() => controller.abort(), 15000);
    let retry = false;
    try {
      const resp = await fetch(opts.saveUrl, {
        method: 'PUT', credentials: 'same-origin', signal: controller.signal,
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ ...payload, base_updated_at: lockFree ? '' : base }),
      });
      if (stopped) return;
      if (resp.status === 409) {
        conflicted = true;
        backup();
        status('conflict');
        opts.onConflict();
        return;
      }
      if (!resp.ok) throw new Error('save failed');
      const data = await resp.json();
      if (stopped) return;
      base = data.updated_at;
      acknowledged = sent;
      if (generation === sent) { opts.clearBackup(); status('saved'); }
      else { backup(); status('dirty'); }
    } catch {
      if (!stopped) { backup(); status('error'); retry = true; }
    } finally {
      clearTimeout(timeout);
      inflight = false;
      if (!stopped && !conflicted && generation !== acknowledged) {
        clearTimeout(timer);
        timer = setTimeout(save, retry ? 5000 : (opts.delay || 2000));
      }
    }
  }
  return {
    markDirty: schedule,
    saveNow: () => { clearTimeout(timer); return save(); },
    setComposing: v => { composing = v; if (!v) schedule(); },
    setLockFree: v => { lockFree = v; },
    hasPending: () => generation !== acknowledged,
    flushOnUnload: () => { if (!stopped && generation !== acknowledged) backup(); },
    stop: () => { stopped = true; clearTimeout(timer); },
  };
}
