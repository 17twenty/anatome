package staticgen

// staticCSS is the shared stylesheet for generated static album pages.
const staticCSS = `/* Anatome Static — shared design tokens */
*, *::before, *::after { box-sizing: border-box; margin: 0; padding: 0; }

:root {
  --bg:        #fafaf9;
  --surface:   #ffffff;
  --border:    #e5e7eb;
  --text:      #111827;
  --muted:     #6b7280;
  --accent:    #2563eb;
  --radius:    6px;
  --shadow:    0 1px 3px rgba(0,0,0,.08), 0 1px 2px rgba(0,0,0,.06);
  --font:      -apple-system, BlinkMacSystemFont, "Segoe UI", Roboto, sans-serif;
}

body {
  font-family: var(--font);
  background: var(--bg);
  color: var(--text);
  line-height: 1.5;
  min-height: 100vh;
}

.site-header {
  padding: 1rem 1.5rem;
  border-bottom: 1px solid var(--border);
  background: var(--surface);
  display: flex;
  align-items: center;
  gap: 1rem;
}

.site-title a { font-weight: 700; font-size: 1.25rem; color: var(--text); text-decoration: none; letter-spacing: -.02em; }
.site-back    { color: var(--accent); text-decoration: none; font-size: .95rem; }

.album-hero {
  padding: 2.5rem 1.5rem 1.5rem;
  max-width: 900px;
  margin: 0 auto;
}
.album-title       { font-size: 2rem; font-weight: 700; letter-spacing: -.03em; margin-bottom: .4rem; }
.album-description { color: var(--muted); margin-bottom: .5rem; }
.album-meta        { font-size: .85rem; color: var(--muted); }

.section-title {
  padding: 2rem 1.5rem .75rem;
  font-size: 1.125rem;
  font-weight: 600;
  color: var(--muted);
  text-transform: uppercase;
  letter-spacing: .04em;
  max-width: 1200px;
  margin: 0 auto;
}

.album-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(260px, 1fr));
  gap: 1.25rem;
  padding: 0 1.5rem 2rem;
  max-width: 1200px;
  margin: 0 auto;
}

.album-card {
  background: var(--surface);
  border: 1px solid var(--border);
  border-radius: var(--radius);
  box-shadow: var(--shadow);
  text-decoration: none;
  color: var(--text);
  overflow: hidden;
  transition: box-shadow .15s ease, transform .15s ease;
}
.album-card:hover { box-shadow: 0 4px 12px rgba(0,0,0,.12); transform: translateY(-2px); }
.album-cover { aspect-ratio: 4/3; background: var(--border); }
.album-cover--placeholder { background: linear-gradient(135deg, #e5e7eb 0%, #d1d5db 100%); }
.album-card__info { padding: .75rem 1rem; }
.album-card__title { display: block; font-weight: 600; margin-bottom: .2rem; }
.album-card__meta  { font-size: .8rem; color: var(--muted); }

.photo-grid {
  columns: 3;
  column-gap: .75rem;
  padding: .75rem 1.5rem 2rem;
  max-width: 1200px;
  margin: 0 auto;
}

@media (max-width: 900px)  { .photo-grid { columns: 2; } }
@media (max-width: 500px)  { .photo-grid { columns: 2; column-gap: .4rem; padding: .4rem .5rem 1rem; } }

.photo-item {
  break-inside: avoid;
  margin-bottom: .75rem;
  border-radius: var(--radius);
  overflow: hidden;
  cursor: pointer;
}

.photo-thumb {
  display: block;
  width: 100%;
  height: auto;
  transition: opacity .2s ease;
}
.photo-thumb:hover { opacity: .9; }

.lightbox {
  position: fixed;
  inset: 0;
  background: rgba(0,0,0,.92);
  z-index: 1000;
  display: flex;
  align-items: center;
  justify-content: center;
}
.lightbox[hidden] { display: none; }

.lightbox-inner { max-width: 90vw; max-height: 90vh; }
.lightbox-img   { max-width: 90vw; max-height: 90vh; object-fit: contain; display: block; border-radius: 3px; }

.lightbox-close,
.lightbox-prev,
.lightbox-next,
.lightbox-download,
.lightbox-copy {
  position: fixed;
  background: rgba(255,255,255,.12);
  border: none;
  color: #fff;
  font-size: 1.6rem;
  cursor: pointer;
  border-radius: 50%;
  width: 44px; height: 44px;
  display: flex; align-items: center; justify-content: center;
  text-decoration: none;
  transition: background .15s;
}
.lightbox-close:hover,
.lightbox-prev:hover,
.lightbox-next:hover,
.lightbox-download:hover,
.lightbox-copy:hover { background: rgba(255,255,255,.25); }

.lightbox-close { top: 1rem; right: 1rem; }
.lightbox-prev  { left: 1rem; top: 50%; transform: translateY(-50%); }
.lightbox-next  { right: 1rem; top: 50%; transform: translateY(-50%); }
.lightbox-download { top: 1rem; left: 1rem; }
.lightbox-copy     { top: 1rem; left: 4rem; }
.lightbox-copy.copied { background: rgba(80,200,120,.5); }
`

// staticJS is the minimal JavaScript for the static gallery (lightbox only).
// It contains NO calls to /api/v1/* and no auth or social features.
const staticJS = `(function () {
  'use strict';

  var lightbox  = document.getElementById('lightbox');
  var lbImg     = document.getElementById('lb-img');
  var lbClose   = document.getElementById('lb-close');
  var lbPrev    = document.getElementById('lb-prev');
  var lbNext    = document.getElementById('lb-next');
  var lbDownload= document.getElementById('lb-download');
  var lbCopy    = document.getElementById('lb-copy');
  var photoGrid = document.getElementById('photo-grid');

  if (!lightbox || !photoGrid) return;

  var photos = Array.from(photoGrid.querySelectorAll('.photo-item'));
  var current = 0;

  function show(index) {
    if (index < 0) index = photos.length - 1;
    if (index >= photos.length) index = 0;
    current = index;
    var item = photos[index];
    var img = item.querySelector('img');
    lbImg.src = img.dataset.display || img.src;
    lbImg.alt = img.alt;
    if (lbDownload) lbDownload.href = item.dataset.download || '';
    lightbox.hidden = false;
    document.body.style.overflow = 'hidden';
  }

  function close() {
    lightbox.hidden = true;
    lbImg.src = '';
    document.body.style.overflow = '';
  }

  photos.forEach(function (item, i) {
    item.addEventListener('click', function () { show(i); });
  });

  lbClose.addEventListener('click', close);
  lbPrev.addEventListener('click',  function () { show(current - 1); });
  lbNext.addEventListener('click',  function () { show(current + 1); });

  // Copy the current image to the clipboard as a PNG/JPEG blob.
  if (lbCopy) {
    lbCopy.addEventListener('click', function () {
      var url = photos[current].dataset.download;
      if (!url || !navigator.clipboard || !window.ClipboardItem) return;
      fetch(url).then(function (r) { return r.blob(); }).then(function (blob) {
        var item = {};
        item[blob.type || 'image/png'] = blob;
        return navigator.clipboard.write([new ClipboardItem(item)]);
      }).then(function () {
        lbCopy.classList.add('copied');
        setTimeout(function () { lbCopy.classList.remove('copied'); }, 1200);
      }).catch(function () {});
    });
  }

  document.addEventListener('keydown', function (e) {
    if (lightbox.hidden) return;
    if (e.key === 'Escape')     close();
    if (e.key === 'ArrowLeft')  show(current - 1);
    if (e.key === 'ArrowRight') show(current + 1);
  });

  var touchStartX = null;
  lightbox.addEventListener('touchstart', function (e) {
    touchStartX = e.changedTouches[0].screenX;
  }, { passive: true });
  lightbox.addEventListener('touchend', function (e) {
    if (touchStartX === null) return;
    var dx = e.changedTouches[0].screenX - touchStartX;
    if (Math.abs(dx) > 50) {
      show(dx < 0 ? current + 1 : current - 1);
    }
    touchStartX = null;
  }, { passive: true });

  lightbox.addEventListener('click', function (e) {
    if (e.target === lightbox) close();
  });
}());
`
