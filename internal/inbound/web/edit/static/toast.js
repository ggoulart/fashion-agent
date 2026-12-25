{
  // A page the browser kept from before the last change must load again.
  const outdated = e => {
    const changed = sessionStorage.getItem('changed');
    if (!changed || history.state?.changed === changed) return false;
    history.replaceState({ ...history.state, changed }, '');
    return e.persisted || performance.getEntriesByType('navigation')[0]?.type === 'back_forward';
  };

  const show = (text, undo, closet) => {
    document.querySelector('.e-toast')?.remove();
    const toast = document.createElement('div');
    toast.className = 'e-toast';
    toast.setAttribute('role', 'status');
    const message = document.createElement('span');
    message.textContent = text;
    toast.append(message);
    const button = (label, name, act) => {
      const b = document.createElement('button');
      b.type = 'button';
      b.textContent = label;
      if (name) b.setAttribute('aria-label', name);
      b.addEventListener('click', () => act(b));
      toast.append(b);
    };
    if (undo) button('Desfazer', '', async b => {
      b.disabled = true;
      try {
        const answer = await fetch(undo, { method: 'POST' }), saved = await answer.json();
        if (!answer.ok) return show('Não deu para desfazer: ' + saved.error + '.');
        sessionStorage.setItem('toast', JSON.stringify({ text: 'Mudança desfeita' }));
        sessionStorage.setItem('changed', String(Date.now()));
        location.replace(saved.removed ? `/${closet}/` : `/${closet}/pecas/${saved.piece}`);
      } catch {
        show('Sem resposta do closet. Tente de novo.', undo, closet);
      }
    });
    button('×', 'Fechar', () => toast.remove());
    document.body.append(toast);
  };

  addEventListener('pageshow', e => {
    if (outdated(e)) return location.reload();
    const saved = JSON.parse(sessionStorage.getItem('toast'));
    sessionStorage.removeItem('toast');
    if (saved) show(saved.text, saved.undo, saved.closet);
  });
}
