// The site works without this file; it only makes some things nicer.
{
  // Without this, the button goes to the page that lists the closets.
  const menu = document.querySelector('#menu');
  if (menu) {
    document.querySelector('.open-menu').addEventListener('click', e => { e.preventDefault(); menu.showModal(); });
    menu.querySelector('button').addEventListener('click', () => menu.close());
    menu.addEventListener('click', e => { if (e.target === menu && e.clientX > menu.getBoundingClientRect().right) menu.close(); });
    // The closet already open: nothing to load.
    menu.querySelector('[aria-current]').addEventListener('click', e => { e.preventDefault(); menu.close(); });
    // Coming back to this page must not find the menu open.
    addEventListener('pagehide', () => menu.close());
  }

  // Going back keeps the filters and the scroll position.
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
