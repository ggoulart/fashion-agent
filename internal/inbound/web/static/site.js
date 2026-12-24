{
  const menu = document.querySelector('#menu');
  if (menu) {
    document.querySelector('.open-menu').addEventListener('click', e => { e.preventDefault(); menu.showModal(); });
    menu.querySelector('button').addEventListener('click', () => menu.close());
    menu.addEventListener('click', e => { if (e.target === menu && e.clientX > menu.getBoundingClientRect().right) menu.close(); });
    menu.querySelectorAll('a').forEach(a => a.addEventListener('click', e => { if (a.href === location.href) { e.preventDefault(); menu.close(); } }));
    // Coming back to this page must not find the menu open.
    addEventListener('pagehide', () => menu.close());
  }

  // A page the browser kept from before may have the old theme.
  addEventListener('pageshow', e => {
    const theme = e.persisted && document.cookie.match(/(?:^|; )tema=(\w+)/);
    if (theme && theme[1] !== document.documentElement.dataset.theme) location.reload();
  });

  const field = document.querySelector('#busca');
  if (field) {
    document.querySelector('.find').addEventListener('click', e => { e.preventDefault(); field.parentElement.classList.add('shown'); field.focus(); });
    if (location.hash === '#busca') field.focus();
  }
  document.addEventListener('keydown', e => {
    const open = e.key === 'Escape' && document.querySelector('.pills details[open]');
    if (open) { open.open = false; open.querySelector('summary').focus(); }
  });

  const back = document.querySelector('[data-back]');
  if (back && document.referrer.startsWith(location.origin + '/')) {
    back.addEventListener('click', e => { e.preventDefault(); history.back(); });
  }

  const track = document.querySelector('.track'), thumbs = [...document.querySelectorAll('.thumbs button')];
  const mark = () => {
    const now = Math.round(track.scrollLeft / (track.clientWidth || 1));
    thumbs.forEach((b, i) => b.setAttribute('aria-current', i === now));
  };
  thumbs.forEach((b, i) => {
    b.setAttribute('aria-label', 'Foto ' + (i + 1));
    b.addEventListener('click', () => track.scrollTo({ left: track.clientWidth * i, behavior: 'smooth' }));
  });
  if (thumbs.length) { track.addEventListener('scroll', mark); mark(); }
}
