import { preview } from './preview.js';

const $ = (id) => document.getElementById(id);
const rows = $('rows');
const form = $('shipment');
const fmt = new Intl.NumberFormat('en-GB', { minimumFractionDigits: 2, maximumFractionDigits: 2 });
const money = (ore) => fmt.format(ore / 100) + ' SEK';
let nextId = 0;
let pending;
function element(tag, text) {
  const node = document.createElement(tag);
  node.textContent = text;
  return node;
}
function packageId(index) {
  return (
    (index >= 26 ? packageId(Math.floor(index / 26) - 1) : '') +
    String.fromCharCode(65 + (index % 26))
  );
}

function addRow(weight = '', id = packageId(nextId)) {
  nextId++;
  const row = $('row').content.firstElementChild.cloneNode(true);
  row.dataset.id = id;
  const label = row.querySelector('label');
  const input = row.querySelector('input');
  input.id = 'weight-' + id;
  label.htmlFor = input.id;
  label.querySelector('span').textContent = 'Package ' + id;
  input.value = weight;
  input.setAttribute('aria-label', 'Package ' + id + ' weight in kilograms');
  const remove = row.querySelector('.remove');
  remove.setAttribute('aria-label', 'Remove package ' + id);
  remove.onclick = () => {
    const focus = (row.nextElementSibling || row.previousElementSibling)?.querySelector('input');
    row.remove();
    changed();
    (focus || $('add')).focus();
  };
  rows.append(row);
  return input;
}

function packages() {
  return Array.from(rows.children, (row) => ({
    id: row.dataset.id,
    weightKg: row.querySelector('input').valueAsNumber,
  }));
}

function busy(state) {
  for (const id of ['optimize', 'sample', 'demo']) $(id).disabled = state;
  $('optimize').setAttribute('aria-busy', String(state));
  $('optimize').querySelector('span').textContent = state
    ? 'Comparing carriers…'
    : 'Optimize shipment';
  $('status').textContent = state ? 'Comparing simulated carrier quotes…' : '';
}

function changed(uncheck = true) {
  pending?.abort();
  pending = null;
  busy(false);
  if (uncheck) $('compatible').checked = false;
  $('results').hidden = true;
  $('error').hidden = true;
  $('add').disabled = rows.childElementCount >= 1000;
  for (const button of rows.querySelectorAll('.remove'))
    button.disabled = rows.childElementCount === 1;
  const capacity = $('capacity').valueAsNumber;
  for (const input of rows.querySelectorAll('input')) {
    input.setCustomValidity(
      input.valueAsNumber > capacity ? 'This package exceeds the parcel weight limit.' : '',
    );
  }
  preview(
    packages().map((p) => ({
      id: p.id,
      weight: p.weightKg > 0 && p.weightKg <= 30 ? p.weightKg : 0,
    })),
  );
}

function fill(batch) {
  rows.replaceChildren();
  nextId = 0;
  for (const pkg of batch.packages) addRow(pkg.weightKg, pkg.id);
  $('capacity').value = batch.maxParcelWeightKg;
  changed();
  $('compatible').checked = batch.compatible;
}

$('reset').onclick = () => {
  fill({ packages: [{ id: 'A', weightKg: '' }], maxParcelWeightKg: 10, compatible: false });
  rows.querySelector('input').focus();
};
$('add').onclick = () => {
  const input = addRow();
  changed();
  input.focus();
};
form.oninput = (event) => changed(event.target !== $('compatible'));
$('help').onclick = () => $('guide').showModal();
$('edit').onclick = () => rows.querySelector('input').focus();
$('demo').onclick = () => {
  $('guide').close();
  loadSample();
};
$('sample').onclick = () => loadSample();

async function loadSample() {
  if (pending) return;
  const controller = (pending = new AbortController());
  busy(true);
  try {
    const res = await fetch('/sample.json', { signal: controller.signal });
    if (!res.ok) throw new Error();
    const sample = await res.json();
    if (controller.signal.aborted) return;
    pending = null;
    fill(sample);
    form.requestSubmit();
  } catch {
    if (controller.signal.aborted) return;
    pending = null;
    busy(false);
    showError('Could not load the sample. Try again or enter your own packages.');
  }
}

function showError(message) {
  $('error').hidden = false;
  $('error').textContent = message;
  $('error').scrollIntoView({ block: 'nearest' });
}

form.onsubmit = async (event) => {
  event.preventDefault();
  if (pending) return;
  const controller = (pending = new AbortController());
  busy(true);
  $('error').hidden = true;
  const shipment = {
    packages: packages(),
    maxParcelWeightKg: $('capacity').valueAsNumber,
    compatible: $('compatible').checked,
  };
  try {
    const response = await fetch('/optimize', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify(shipment),
      signal: controller.signal,
    });
    const data = await response.json();
    if (controller.signal.aborted) return;
    if (!response.ok) {
      showError(data.error?.message || 'Could not compare quotes. Try again.');
      return;
    }
    if (!data.simulated || data.currency !== 'SEK') throw new Error();
    render(data);
  } catch {
    if (!controller.signal.aborted)
      showError('Could not reach Shipit. Check the connection and try again.');
  } finally {
    if (pending === controller) {
      pending = null;
      busy(false);
    }
  }
};

function metric(title, value, note) {
  const node = element('div', '');
  node.append(element('span', title), element('strong', value), element('small', note));
  return node;
}

function render({ packing, quotes, partial, unavailableCarriers, recommendation: r }) {
  $('warning').hidden = !partial;
  $('warning').textContent = partial
    ? 'Cheapest available quotes. Unavailable carriers: ' + unavailableCarriers.join(', ') + '.'
    : '';
  $('summary').replaceChildren(
    metric(
      'Estimated savings',
      money(r.savingsOre),
      r.savingsOre
        ? r.savingsPercent +
            '% less · ' +
            r.parcelsEliminated +
            ' fewer parcel' +
            (r.parcelsEliminated === 1 ? '' : 's')
        : 'Shipping separately costs the same for this plan.',
    ),
    metric('Separate', money(r.baselineOre), r.baselineCarrier),
    metric(
      partial ? 'Cheapest available' : 'Recommended',
      money(r.consolidatedOre),
      r.consolidatedCarrier,
    ),
  );
  $('planTitle').textContent =
    (packing.optimal ? 'Minimum parcel count' : 'Suggested packing') + ' · ' + packing.parcelCount;
  $('plan').replaceChildren(
    ...packing.parcels.map((parcel) => {
      const article = element('article', '');
      const line = element('div', '');
      line.className = 'between';
      line.append(
        element('strong', 'Parcel ' + parcel.id.slice(1)),
        element('span', parcel.weightKg + ' / ' + packing.maxParcelWeightKg + ' kg'),
      );
      const bar = document.createElement('meter');
      bar.setAttribute('aria-label', parcel.id + ' capacity used');
      bar.max = packing.maxParcelWeightKg;
      bar.value = parcel.weightKg;
      article.append(
        line,
        bar,
        element(
          'p',
          parcel.packageIds.join(', ') + ' · ' + parcel.remainingCapacityKg + ' kg free',
        ),
      );
      return article;
    }),
  );
  const table = document.createElement('table');
  const headings = ['Carrier', 'Separate', 'Combined', 'Savings'];
  const header = table.createTHead().insertRow();
  headings.forEach((label) => header.append(element('th', label)));
  const body = table.createTBody();
  for (const q of quotes) {
    const row = body.insertRow();
    row.insertCell().textContent = q.carrier;
    [q.baselineOre, q.consolidatedOre, q.savingsOre].forEach((value, i) => {
      const cell = row.insertCell();
      cell.textContent = money(value);
      cell.dataset.label = headings[i + 1];
    });
  }
  $('prices').replaceChildren(table);
  $('results').hidden = false;
  $('results').setAttribute(
    'aria-label',
    'Simulated quotes. Estimated savings ' +
      money(r.savingsOre) +
      (partial ? '. ' + $('warning').textContent : ''),
  );
  preview(
    packing.parcels.map((p) => ({ id: p.id, weight: p.weightKg })),
    true,
  );
  $('results').focus({ preventScroll: true });
  const showResults = () =>
    $('results').scrollIntoView({
      behavior: matchMedia('(prefers-reduced-motion: reduce)').matches ? 'instant' : 'smooth',
      block: 'start',
    });
  if ($('expanded').open) $('expanded').addEventListener('close', showResults, { once: true });
  else if (
    !matchMedia('(prefers-reduced-motion: reduce)').matches &&
    $('preview').getBoundingClientRect().bottom > 200
  ) {
    // Let visitors see the boxes come together before moving to the price breakdown.
    setTimeout(() => {
      if (document.activeElement === $('results')) showResults();
    }, 780);
  } else showResults();
}

fill({
  packages: [
    { id: 'A', weightKg: 6 },
    { id: 'B', weightKg: 4 },
  ],
  maxParcelWeightKg: 10,
  compatible: false,
});
