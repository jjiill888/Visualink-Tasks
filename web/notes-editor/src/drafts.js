// Each tab writes its own entry; another tab cannot erase an unsynced draft.
export function createDrafts({ root, payload, restore, canRestore }) {
  const prefix = `ne-draft:${root.dataset.userId}:${root.dataset.noteId}:`;
  const key = prefix + Array.from(crypto.getRandomValues(new Uint32Array(4)), n => n.toString(16)).join('-');
  const button = document.getElementById('ne-drafts');
  let storageFailed = false;
  let memory = null;
  function entries() {
    const result = [];
    try {
      for (let i = 0; i < localStorage.length; i++) {
        const k = localStorage.key(i);
        if (!k.startsWith(prefix)) continue;
        try {
          const d = JSON.parse(localStorage.getItem(k));
          if (typeof d.content_md === 'string' && typeof d.title === 'string') result.push({ ...d, key: k });
        } catch { /* Ignore damaged entries, preserve other drafts. */ }
      }
    } catch { storageFailed = true; }
    if (memory && !result.some(d => d.key === key)) result.push({ ...memory, key });
    return result.sort((a, b) => b.time - a.time);
  }
  function refresh() { button.hidden = entries().length === 0; }
  function backup(value, base) {
    memory = { ...value, base, time: Date.now() };
    try { localStorage.setItem(key, JSON.stringify(memory)); storageFailed = false; }
    catch { storageFailed = true; }
    button.hidden = false;
    button.textContent = storageFailed ? '草稿未能写入本机 · 请下载' : '本地草稿';
    return !storageFailed;
  }
  function clear() {
    memory = null;
    try { localStorage.removeItem(key); } catch { /* Keep UI usable. */ }
    refresh();
  }
  const dialog = document.createElement('dialog');
  dialog.className = 'ne-recovery';
  dialog.innerHTML = `<h2>本地草稿与版本保护</h2><p class="ne-recovery-info"></p>
    <label>选择草稿 <select aria-label="选择本地草稿"></select></label>
    <label>本地内容<textarea readonly aria-label="本地草稿内容"></textarea></label>
    <details><summary>查看服务器内容并对照</summary><textarea readonly aria-label="服务器内容"></textarea></details>
    <p role="status"></p><button data-action="download">下载本地副本 (.md)</button>
    <button data-action="restore">恢复到编辑器</button><button data-action="latest">备份并加载服务器版本</button>
    <button data-action="delete">删除所选草稿</button><button data-action="close">关闭</button>`;
  document.body.append(dialog);
  const select = dialog.querySelector('select');
  const [local, remote] = dialog.querySelectorAll('textarea');
  const message = dialog.querySelector('[role="status"]');
  let drafts = [], conflict = false;
  const selected = () => drafts[select.selectedIndex];
  function showSelected() {
    const d = selected();
    local.value = d ? `# ${d.title}\n\n${d.content_md}` : '';
    dialog.querySelector('[data-action="restore"]').disabled = !d || !canRestore() || conflict;
  }
  async function show(isConflict = false) {
    conflict = isConflict;
    drafts = entries();
    select.replaceChildren(...drafts.map(d => new Option(`${d.title || '无标题'} · ${new Date(d.time).toLocaleString()}`, d.key)));
    showSelected();
    message.textContent = '';
    dialog.querySelector('.ne-recovery-info').textContent = conflict
      ? '检测到版本冲突，自动保存已暂停。本地修改会继续保留；请先对照或下载副本。'
      : '草稿仅保存在当前浏览器。恢复后会自动保存；协作笔记请下载副本后选择需要的内容合并。';
    remote.value = '正在加载…';
    if (!dialog.open) dialog.showModal();
    try {
      const resp = await fetch(`${root.dataset.saveUrl}/export`, { credentials: 'same-origin', signal: AbortSignal.timeout(15000) });
      if (!resp.ok || resp.redirected) throw new Error();
      remote.value = await resp.text();
    } catch { remote.value = '无法加载服务器内容，请稍后重试。'; }
  }
  select.addEventListener('change', showSelected);
  dialog.addEventListener('click', e => {
    const action = e.target.dataset.action;
    const d = selected();
    if (action === 'close') dialog.close();
    if (action === 'download' && d) {
      const url = URL.createObjectURL(new Blob([d.content_md], { type: 'text/markdown;charset=utf-8' }));
      const a = document.createElement('a'); a.href = url; a.download = (d.title || '无标题') + '-本地副本.md'; a.click();
      setTimeout(() => URL.revokeObjectURL(url), 1000);
    }
    if (action === 'restore' && d && canRestore() && !conflict) { restore(d); dialog.close(); }
    if (action === 'latest') {
      if (!backup(payload(), root.dataset.updatedAt)) { message.textContent = '本机存储失败，请先下载副本。'; return; }
      location.reload();
    }
    if (action === 'delete' && d) {
      if (!confirm('删除这份本地草稿？此操作不会删除服务器笔记。')) return;
      try { localStorage.removeItem(d.key); if (d.key === key) memory = null; }
      catch { message.textContent = '无法删除本地草稿。'; return; }
      refresh(); show(conflict);
    }
  });
  button.addEventListener('click', () => show(conflict));
  window.addEventListener('storage', refresh);
  refresh();
  if (!button.hidden) button.textContent = '发现未同步草稿';
  return { backup, clear, show, storageFailed: () => storageFailed };
}
