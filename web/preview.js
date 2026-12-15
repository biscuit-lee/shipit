// Orthographic carton faces share a 160 by 140 unit print surface.
// The geometry uses numbers only. Insert package labels separately as text.
const definitions = `
<defs>
  <linearGradient id="top" x2="0.8" y2="1"><stop stop-color="#ffe2b7"/><stop offset="1" stop-color="#efc389"/></linearGradient>
  <linearGradient id="front" x2="0.5" y2="1"><stop stop-color="#eeb97e"/><stop offset="1" stop-color="#d99c5f"/></linearGradient>
  <linearGradient id="side" x2="0.8" y2="1"><stop stop-color="#bb7a43"/><stop offset="1" stop-color="#cf9155"/></linearGradient>
  <linearGradient id="stripe" x2=".95" y2=".15"><stop stop-color="#f9bb08"/><stop offset=".55" stop-color="#ffe05a"/><stop offset="1" stop-color="#f7b508"/></linearGradient>
  <linearGradient id="tape" x2="1" y2="0"><stop stop-color="#e5a005"/><stop offset=".5" stop-color="#ffc423"/><stop offset="1" stop-color="#e7a509"/></linearGradient>
  <filter id="grain" x="0%" y="0%" width="100%" height="100%">
    <feTurbulence type="fractalNoise" baseFrequency=".67" numOctaves="3" stitchTiles="stitch"/>
    <feColorMatrix type="saturate" values="0"/>
    <feComposite in2="SourceGraphic" operator="in"/>
  </filter>
  <filter id="blur" x="-60%" y="-90%" width="220%" height="280%"><feGaussianBlur stdDeviation="13"/></filter>
  <filter id="contact" x="-50%" y="-50%" width="200%" height="200%"><feGaussianBlur stdDeviation="4"/></filter>
  <g id="barcode" fill="#322531">
    ${[2, 1, 1, 3, 2, 1, 2, 4, 1, 1, 3, 1, 1, 2, 1].map((w, i) => `<rect x="${[0, 4, 6, 9, 13, 16, 19, 23, 29, 31, 34, 39, 41, 44, 48][i]}" width="${w}" height="12"/>`).join('')}
  </g>
  <g id="carton" stroke-linejoin="round">
    <g fill="#193042">
      <path filter="url(#blur)" opacity=".29" d="M-163 83 -18 13 175 95 14 179Z" transform="translate(6 10)"/>
      <path filter="url(#contact)" opacity=".42" d="M-155 79 -20 10 136 81 0 157Z"/>
    </g>
    <path d="M-160 75 -20 0 140 75 0 149Z" fill="#915728"/>
    <g transform="matrix(1 .46 0 1 -160 -74)">
      <rect width="160" height="154" rx="2" fill="url(#front)"/>
      <path d="M0 2H160M1 0V153" stroke="#fff1cb" opacity=".58"/>
      <path d="M158 2V154M0 152H160" stroke="#995c32" opacity=".4"/>
      <path d="M60 0H100V43L95 41 92 44 88 42 84 44 80 42 76 43 70 41 66 44 60 43Z" fill="url(#tape)"/>
      <path d="M80 0V42" stroke="#8f5200" opacity=".32"/>
      <g transform="translate(17 104)" fill="#503527">
        <path d="M0 19H26V21H0ZM3 17V6H0L5 0 10 6H7V17ZM17 17V6H14L19 0 24 6H21V17Z"/>
      </g>
      <g transform="translate(91 105)"><use href="#barcode"/><path d="M0 16H19M22 16H30M32 16H47" stroke-width="2" stroke="#513327"/></g>
    </g>
    <g transform="matrix(1 -.53 0 1 0 0)">
      <rect width="140" height="154" rx="2" fill="url(#side)"/>
      <path d="M1 1V153M0 152H140M139 2V152" stroke="#6f3b21" opacity=".3"/>
      <path d="M2 3H139M3 0V151" stroke="#ffd091" opacity=".36"/>
      <g transform="translate(92 105)" fill="none" stroke="#63371e" stroke-width="2">
        <path d="M0 16Q12-7 26 16Q19 13 14 16Q7 13 0 16ZM13 16v9q0 6-5 3M5 6l1-3m8 1 1-4m6 7 1-3"/>
      </g>
    </g>
    <g transform="matrix(1 .46 -1 .53 -20 -148)">
      <rect width="160" height="140" rx="2" fill="url(#top)" stroke="#edba7c" stroke-width="1"/>
      <path d="M60 0H100V140H60Z" fill="url(#stripe)"/>
      <g fill="#15354b">
        ${[20, 70, 120].map((y) => `<path transform="translate(80 ${y})" d="M-12 0 0-8 12 0V6L0-2-12 6ZM-12 10 0 2 12 10V16L0 8-12 16Z"/>`).join('')}
      </g>
      <path d="M80 1V139" stroke="#ae6900" stroke-width="1.6" opacity=".48"/>
      <path d="M82 1V139M1 138H158" stroke="white" opacity=".42"/>
      <g transform="translate(111 32) rotate(-4)">
        <rect x="1" y="1" width="38" height="61" rx="1" fill="#aa7139" opacity=".4"/>
        <rect width="38" height="61" rx="1" fill="#fffcf4"/>
        <path d="M4 5H34V9H4ZM4 13H24V16H4ZM4 20H32V21H4ZM4 24H30V25H4ZM4 28H20V29H4Z" fill="#554139"/>
        <use href="#barcode" transform="translate(4 37) scale(.61 1.5)"/>
      </g>
    </g>
    <path d="M-160-74 -20-148 140-74V80L0 154 -160 80Z" opacity=".23" filter="url(#grain)" style="mix-blend-mode:multiply"/>
  </g>
</defs>`;

const stage = document.querySelector('#stage');
const reduced = matchMedia('(prefers-reduced-motion: reduce)');
let timeline;
let zoom = 100;
let packed = false;
let original = [];
let parcels = [];
const compareView = document.querySelector('#compareView');

export function preview(items, optimized = false) {
  compareView.hidden = !optimized;
  if (optimized) parcels = items;
  else original = items;
  drawPreview(items, optimized);
}

compareView.onclick = () => drawPreview(packed ? original : parcels, !packed);

function carton(item, x, y, size, small) {
  const scale = size * Math.min(1.09, 0.73 + Math.cbrt(item.weight / 6) * 0.27);
  const id = String(item.id);
  const labelScale = (small ? 0.78 : 1) * (stage.clientWidth < 480 ? 1.24 : 1);
  return `<g transform="translate(${x} ${y}) scale(${scale})">
    <g class="box" data-move-x="${(335 - x) / scale}" data-move-y="${(238 - y) / scale}">
      <use href="#carton"/>
      <g transform="matrix(1 .46 0 1 -160 -74)">
        <text x="16" y="78" fill="#432b25" font-size="${id.length > 2 ? 25 : 39}" font-weight="830" class="package-id"></text>
      </g>
    </g>
    <g class="tag" transform="translate(-13 -104) scale(${labelScale / scale})">
      <path d="M0 0V-40" stroke="#174465" stroke-width="1.5"/>
      <circle r="5" fill="#123f5c" stroke="white" stroke-width="2"/>
      <rect x="-43" y="-75" width="86" height="36" rx="12" fill="#15334c" opacity=".075"/>
      <rect x="-43" y="-78" width="86" height="36" rx="12" fill="white" stroke="#cadbe4"/>
      <text text-anchor="middle" y="-55" fill="#102e46" font-size="${item.weight >= 10 && item.weight % 1 ? 14 : 16}" font-weight="700" class="package-weight"></text>
    </g>
  </g>`;
}

function layout(items) {
  if (items.length === 1) return carton(items[0], 340, 246, 1.08, false);
  if (items.length === 2)
    return carton(items[0], 245, 209, 0.99, false) + carton(items[1], 455, 290, 0.8, false);
  if (items.length === 3)
    return (
      carton(items[0], 310, 160, 0.73, true) +
      carton(items[1], 160, 292, 0.72, true) +
      carton(items[2], 493, 292, 0.72, true)
    );
  const cols = items.length > 4 ? 3 : 2;
  return items
    .slice(0, 6)
    .map((item, i) =>
      carton(
        item,
        337 + ((i % cols) - (cols - 1) / 2) * 204,
        129 + Math.floor(i / cols) * 201,
        0.52,
        true,
      ),
    )
    .join('');
}

function drawPreview(items, optimized) {
  timeline?.kill();
  const animate = optimized && !packed && !reduced.matches && window.gsap;
  packed = optimized;
  compareView.textContent = packed ? 'Show before' : 'Show after';
  const total = items.reduce((sum, p) => sum + Math.round(p.weight * 1000), 0) / 1000;
  const noun = optimized ? 'parcel' : 'package';
  const summary = items.length + ' ' + noun + (items.length === 1 ? '' : 's');
  document.querySelector('#totals').textContent = summary + '  ·  ' + total + ' kg total';
  document.querySelector('#previewTitle').textContent =
    (optimized ? 'Packing plan' : 'Live preview') + (items.length > 6 ? ' (first 6)' : '');
  stage.setAttribute('aria-label', summary + ', ' + total + ' kg total');
  const draw = () => {
    stage.innerHTML = definitions + layout(items);
    stage.querySelectorAll('.package-id').forEach((label, i) => (label.textContent = items[i].id));
    stage.querySelectorAll('.package-weight').forEach((label, i) => {
      label.textContent = items[i].weight ? items[i].weight + ' kg' : '— kg';
    });
    stage.style.transform = 'scale(' + zoom / 100 + ')';
  };
  if (!animate) {
    draw();
    return;
  }
  timeline = gsap.timeline();
  timeline
    .to('.tag', { opacity: 0, duration: 0.12 })
    .to(
      '.box',
      {
        x: (_, box) => Number(box.dataset.moveX) * 0.78,
        y: (_, box) => Number(box.dataset.moveY) * 0.78,
        scale: 0.64,
        transformOrigin: 'center',
        opacity: 0,
        duration: 0.38,
        ease: 'power2.in',
      },
      0,
    )
    .call(() => {
      draw();
      timeline
        .from('.box', { y: -38, opacity: 0, duration: 0.48, ease: 'back.out(1.35)', stagger: 0.04 })
        .from('.tag', { opacity: 0, duration: 0.2 }, '<.22');
    });
}

function resize(amount) {
  zoom = amount ? Math.max(50, Math.min(150, zoom + amount)) : 100;
  stage.style.transform = 'scale(' + zoom / 100 + ')';
  document.querySelector('#scale').textContent = zoom + '%';
  document.querySelector('#scale').setAttribute('aria-label', zoom + '%, reset zoom');
  document.querySelector('#in').disabled = zoom === 150;
  document.querySelector('#out').disabled = zoom === 50;
}
document.querySelector('#in').onclick = () => resize(10);
document.querySelector('#out').onclick = () => resize(-10);
document.querySelector('#scale').onclick = () => resize(0);
const expanded = document.querySelector('#expanded');
const panel = document.querySelector('#preview');
const toggle = document.querySelector('#fullscreen');
toggle.onclick = () => {
  if (expanded.open) {
    expanded.close();
    return;
  }
  expanded.append(panel);
  expanded.showModal();
  toggle.setAttribute('aria-label', 'Close preview');
  toggle.querySelector('use').setAttribute('href', '#close');
};
expanded.onclose = () => {
  document.querySelector('.workspace').append(panel);
  toggle.setAttribute('aria-label', 'Expand preview');
  toggle.querySelector('use').setAttribute('href', '#expand');
  toggle.focus();
};
