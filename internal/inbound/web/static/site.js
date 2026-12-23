// The site works without this file; it only makes two things nicer.
{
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
