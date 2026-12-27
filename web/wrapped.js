// The Wrapped: a full-screen story about the save on show, with a picture to share at the end.
// Uses $, make, time, short, count, list and shown from index.html, and scenes from scenes.js.
let slides = [], at = 0;

// The play style is the activity furthest above its usual share of the playtime. The usual shares are our own guesses.
function style(s) {
  const f = s.facts;
  return [
    ['Most Wanted', f.wantedTime, .10, 'The cops know you by name.'],
    ['Getaway Driver', f.vehicleTime, .40, 'You live behind the wheel.'],
    ['Sightseer', f.walkTime, .20, 'You take Leonida one step at a time.'],
    ['Partners in Crime', f.together, .20, 'Jason and Lucia are better together.'],
  ].filter(x => x[1]).map(([name, ms, usual, why]) => ({ name, why, score: ms / s.total / usual })).sort((a, b) => b.score - a.score)[0];
}

// Each slide is [scene, line above, big text, lines below]; one is left out when the save has nothing for it.
function story(s) {
  const f = s.facts, n = x => Math.round(x).toLocaleString('en-US'), days = Math.floor(s.total / 86.4e6), hours = Math.floor(s.total / 3.6e6) % 24;
  const main = s.jason >= s.lucia ? 'Jason' : 'Lucia', share = Math.round(100 * Math.max(s.jason, s.lucia) / s.total);
  const drives = Math.floor(f.vehicleMeters / 265000);   // Miami to Key West by road
  const rides = [[f.cars, 'car'], [f.motorcycles, 'motorcycle'], [f.boats, 'boat'], [f.helicopters, 'helicopter'], [f.planes, 'plane']].filter(x => x[0]);
  const type = style(s), stars = [6, 5, 4, 3, 2, 1].find(n => f['stars' + n]);
  return [
    ['intro', 'Your', 'GTA 6 Wrapped', [s.title, describe(s)]],
    ['time', 'You spent', time(s.total), ['in Leonida.', days && `That is ${count(days, 'day')}${hours ? ' and ' + count(hours, 'hour') : ''} without a break.`]],
    s.jason === s.lucia ? ['main', 'Jason or Lucia?', '50/50', ['You could not pick a favorite.']]
      : ['main', 'Your main character was', main, [`${share}% of your time, ${time(Math.max(s.jason, s.lucia))}.`, `${main === 'Jason' ? 'Lucia' : 'Jason'} got ${time(Math.min(s.jason, s.lucia))}.`]],
    f.together && ['together', 'Together, they spent', short(f.together), [
      f.jointRobberies && `They pulled off ${count(f.jointRobberies, 'robbery', 'robberies')} as a team.`,
      f.hands >= 60000 && `They held hands for ${count(Math.floor(f.hands / 60000), 'minute')}.`]],
    f.wantedTimes && ['wanted', 'The cops were after you', count(f.wantedTimes, 'time'), [
      stars && `You got up to ${count(stars, 'star')}.`,
      f.longestWanted >= 60000 && `Your longest time wanted was ${short(f.longestWanted)}.`,
      f.arrests !== undefined && (f.arrests ? `They got you ${count(f.arrests, 'time')}.` : 'They never got you.')]],
    f.vehicleMeters >= 1000 && ['road', 'You covered', `${n(f.vehicleMeters / 1000)} km`, ['in vehicles.', drives && `That is Miami to Key West about ${count(drives, 'time')}.`]],
    rides.length && ['stolen', 'You stole', count(...rides[0]), [rides.length > 1 && `Plus ${list(rides.slice(1).map(x => count(...x)))}.`]],
    f.earned && ['money', 'You made', '$' + n(f.earned), [
      s.total >= 3.6e6 && `That is $${n(f.earned / s.total * 3.6e6)} per hour.`,
      f.mods && f.food && `You spent $${n(f.mods)} on vehicle mods and $${n(f.food)} on food.`]],
    type && ['style', 'Your play style is', type.name, [type.why]],
  ].filter(Boolean);
}

async function card(s) {
  const canvas = document.createElement('canvas'), c = canvas.getContext('2d'), f = s.facts, css = getComputedStyle(document.documentElement);
  canvas.width = 1080; canvas.height = 1350;
  const color = name => css.getPropertyValue(name).trim(), ground = 800;
  const text = (words, x, y, size, fill = color('--text'), weight = 600) => {
    c.font = `${weight} ${size}px "Segoe UI Variable Text", "Segoe UI", system-ui, sans-serif`; c.fillStyle = fill;
    c.fillText(words, x, y);
  };
  const sky = c.createLinearGradient(0, 0, 0, ground);
  for (const [stop, shade] of [[0, '#21153a'], [.45, '#4a2154'], [1, '#8d3a5c']]) sky.addColorStop(stop, shade);
  c.fillStyle = sky; c.fillRect(0, 0, 1080, ground);
  c.fillStyle = '#150d22'; c.fillRect(0, ground, 1080, 550);
  const palm = new Image(); palm.src = 'palm.svg'; await palm.decode();
  c.drawImage(palm, -30, ground - 508, 356, 510);
  c.save(); c.scale(-1, 1); c.drawImage(palm, -1120, ground - 418, 293, 420); c.restore();

  c.textAlign = 'center';
  text('GTA 6 Wrapped', 540, 105, 60);
  let title = s.title;
  c.font = '400 34px "Segoe UI", system-ui, sans-serif';
  while (c.measureText(title).width > 960) title = title.slice(0, -2) + '…';
  text(title, 540, 160, 34, '#d9cde2', 400);

  const turn = 2 * Math.PI, split = s.total ? s.jason / s.total : 0, gap = split > .01 && split < .99 ? .008 : 0;
  c.fillStyle = color('--back'); c.beginPath(); c.arc(540, 495, 258, 0, turn); c.fill();
  c.lineWidth = 42;
  for (const [from, to, shade] of [[0, split, '--jason'], [split, 1, '--lucia']]) if (s.total && to - from > gap) {
    c.strokeStyle = color(shade); c.beginPath(); c.arc(540, 495, 225, turn * (from + gap / 2 - .25), turn * (to - gap / 2 - .25)); c.stroke();
  }
  text(time(s.total), 540, 505, 66); text('Total playtime', 540, 555, 32, color('--soft'), 400);

  [['Jason', s.jason, '--jason', 350], ['Lucia', s.lucia, '--lucia', 730]].forEach(([who, ms, shade, x]) => {
    const words = `${who}, ${Math.round(s.total ? 100 * ms / s.total : 0)}%`;
    text(words, x + 16, 878, 40);
    const left = x + 16 - c.measureText(words).width / 2 - 28;
    c.fillStyle = color(shade); c.beginPath(); c.arc(left, 864, 11, 0, turn); c.fill();
  });
  const n = x => Math.round(x).toLocaleString('en-US'), type = style(s);
  [
    type && [type.name, 'play style'],
    f.completion !== undefined && [`${percentDone(f.completion)}%`, '100% completion'],
    f.wantedTimes && [n(f.wantedTimes), f.wantedTimes === 1 ? 'time wanted' : 'times wanted'],
    f.vehicleMeters >= 1000 && [`${n(f.vehicleMeters / 1000)} km`, 'in vehicles'],
    f.cars && [n(f.cars), f.cars === 1 ? 'car stolen' : 'cars stolen'],
    f.earned && ['$' + n(f.earned), 'earned'],
  ].filter(Boolean).forEach(([big, rest], i) => {
    const x = i % 2 ? 790 : 290, y = 995 + Math.floor(i / 2) * 130;
    text(big, x, y, 56); text(rest, x, y + 44, 30, color('--soft'), 400);
  });
  return canvas;
}

// Numbers count up; words come in letter by letter.
let counting;
function present(kind, big) {
  const h2 = document.createElement('h2');
  cancelAnimationFrame(counting);
  if (scenes.still.matches) h2.textContent = big;
  else if (/\d/.test(big) && kind !== 'intro') {
    const start = performance.now() + 250, tick = now => {
      const done = Math.min(1, Math.max(0, (now - start) / 1500)), part = 1 - (1 - done) ** 4;
      h2.textContent = big.replace(/[\d,]+/g, n => {
        const v = Math.round(n.replaceAll(',', '') * part);
        return n.includes(',') ? v.toLocaleString('en-US') : String(v).padStart(n.startsWith('0') ? 2 : 1, '0');
      });
      if (done < 1) counting = requestAnimationFrame(tick);
    };
    tick(start);
  } else {
    let i = 0;
    for (const word of big.split(' ')) {   // letters of a word stay on one line
      const w = make('span', '');
      for (const letter of word) { const e = make('i', letter); e.style.animationDelay = `${.2 + i++ * .045}s`; w.append(e) }
      h2.append(w, ' ');
    }
  }
  return h2;
}

async function show(i) {
  at = i;
  const last = at === slides.length, page = $('slide');
  $('steps').replaceChildren(...Array.from({ length: slides.length + 1 }, (_, k) => {
    const e = document.createElement('i'); e.className = k < at || last ? 'done' : k === at ? 'now' : ''; e.append(document.createElement('b')); return e;
  }));
  $('back').disabled = !at; $('next').hidden = last; $('savePicture').hidden = $('again').hidden = !last;
  $('pause').hidden = last || scenes.still.matches;
  scenes.show(last ? 'card' : slides[at][0]);
  if (last) {
    cancelAnimationFrame(counting);
    const picture = await card(shown);
    if (at !== i) return;   // moved on while it was drawn
    page.className = 'card'; page.replaceChildren(picture);
    $('said').textContent = `GTA 6 Wrapped summary for ${shown.title}`;
    $('savePicture').focus();
  } else {
    const [kind, above, big, below] = slides[at], lines = below.filter(Boolean);
    page.className = '';
    page.replaceChildren(make('p', above), present(kind, big), ...lines.map((line, k) => { const e = make('p', line); e.style.animationDelay = `${1.3 + k * .35}s`; return e }));
    $('said').textContent = [above, big, ...lines].join(' ');
  }
}

const step = by => { const to = at + by; if (to >= 0 && to <= slides.length) show(to) };
const pause = on => { $('wrapped').classList.toggle('paused', on); $('pause').textContent = on ? 'Play' : 'Pause' };
$('openWrapped').onclick = async () => {
  slides = story(shown); pause(false); $('wrapped').showModal();
  await scenes.start($('scene'), shown);
  show(0); $('next').focus();
};
$('wrapped').onclose = () => { scenes.stop(); cancelAnimationFrame(counting); $('steps').replaceChildren() };
$('steps').onanimationend = () => step(1);   // the bar of the current slide has filled up
$('pause').onclick = () => pause(!$('wrapped').classList.contains('paused'));
$('again').onclick = () => { show(0); $('next').focus() };
$('next').onclick = () => step(1);
$('back').onclick = () => step(-1);
$('closeWrapped').onclick = () => $('wrapped').close();
$('slide').onclick = () => at < slides.length && step(1);
$('wrapped').onkeydown = e => { const by = { ArrowRight: 1, ArrowLeft: -1 }[e.key]; if (by) step(by) };
$('wrapped').onpointermove = e => {
  const x = e.clientX / innerWidth * 2 - 1, y = e.clientY / innerHeight * 2 - 1;
  scenes.look(x);
  $('slide').style.setProperty('--tilt', scenes.still.matches ? 'none' : `rotateY(${x * 14}deg) rotateX(${y * -10}deg)`);
};
$('savePicture').onclick = () => $('slide').querySelector('canvas')?.toBlob(blob => {
  const a = document.createElement('a'); a.href = URL.createObjectURL(blob);
  a.download = `GTA 6 Wrapped - ${shown.title.replace(/[\\/:*?"<>|]/g, '')}.png`; a.click();
  setTimeout(() => URL.revokeObjectURL(a.href), 10000);
});
