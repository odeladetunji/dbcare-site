(() => {
  const menuBtn = document.querySelector('[data-menu-button]');
  const menuDrawer = document.querySelector('[data-menu-drawer]');
  const menuClose = document.querySelector('[data-menu-close]');
  const setMenu = (open) => {
    if (!menuDrawer) return;
    menuDrawer.setAttribute('data-open', open ? 'true' : 'false');
    menuDrawer.setAttribute('aria-hidden', open ? 'false' : 'true');
    document.documentElement.style.overflow = open ? 'hidden' : '';
  };
  if (menuBtn && menuDrawer) {
    menuBtn.addEventListener('click', () => setMenu(true));
    menuDrawer.addEventListener('click', (e) => { if (e.target === menuDrawer) setMenu(false); });
  }
  if (menuClose) menuClose.addEventListener('click', () => setMenu(false));
  document.addEventListener('keydown', (e) => { if (e.key === 'Escape') setMenu(false); });


  const qs = (s) => document.querySelector(s);
  const qsa = (s) => Array.from(document.querySelectorAll(s));

  // Smooth anchor scroll
  qsa('a[href^="#"]').forEach(a => {
    a.addEventListener('click', (e) => {
      const id = a.getAttribute('href');
      if (!id || id === '#') return;
      const el = qs(id);
      if (!el) return;
      e.preventDefault();
      el.scrollIntoView({behavior:'smooth', block:'start'});
    });
  });

  // Simple screenshot carousel
  const track = qs('[data-carousel-track]');
  if (track) {
    const slides = qsa('[data-slide]');
    let idx = 0;
    const next = () => {
      idx = (idx + 1) % slides.length;
      track.style.transform = `translateX(${-idx * 100}%)`;
      qs('[data-carousel-index]').textContent = `${idx+1}/${slides.length}`;
    };
    let timer = setInterval(next, 4500);
    qsa('[data-carousel-next]').forEach(btn => btn.addEventListener('click', () => { clearInterval(timer); next(); }));
    qsa('[data-carousel-prev]').forEach(btn => btn.addEventListener('click', () => { clearInterval(timer); idx = (idx - 1 + slides.length) % slides.length; track.style.transform = `translateX(${-idx*100}%)`; qs('[data-carousel-index]').textContent = `${idx+1}/${slides.length}`; }));
  }

  // FAQ accordion
  qsa('[data-accordion]').forEach(item => {
    const btn = item.querySelector('button');
    const panel = item.querySelector('[data-panel]');
    btn.addEventListener('click', () => {
      const open = item.getAttribute('data-open') === 'true';
      item.setAttribute('data-open', (!open).toString());
      panel.style.maxHeight = !open ? panel.scrollHeight + 'px' : '0px';
    });
  });
})();
