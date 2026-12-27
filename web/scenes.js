// The moving picture behind the Wrapped. Every frame is worked out from the time alone, so nothing has to be kept in step.
const scenes = (() => {
  // What each slide looks like: sky from top to horizon, height of sun and moon (0 top, 1 bottom), and how much of the rest shows.
  const looks = {
    intro: { sky: ['#24124a', '#7d2c68', '#f07a55'], sun: .7, moon: 1.2, stars: .2, palms: 1, road: 0 },
    time: { sky: ['#070a22', '#1a1a4a', '#5a3a7a'], sun: 1.2, moon: .2, stars: 1, palms: 1, road: 0 },
    main: { sky: ['#1a1238', '#3c1f58', '#7a3566'], sun: 1.2, moon: 1.2, stars: .4, palms: 1, road: 0 },
    together: { sky: ['#2b1245', '#85306a', '#f0825c'], sun: .71, moon: 1.2, stars: .3, palms: 1, road: 0 },
    wanted: { sky: ['#060918', '#12173a', '#33204e'], sun: 1.2, moon: 1.2, stars: .6, palms: 1, road: 0 },
    road: { sky: ['#2d1650', '#96386a', '#ff9a5a'], sun: .71, moon: 1.2, stars: .1, palms: 0, road: 1 },
    stolen: { sky: ['#1a1340', '#5b2a6e', '#dd6470'], sun: .72, moon: 1.2, stars: .3, palms: .9, road: 0 },
    money: { sky: ['#061a26', '#11454d', '#cf8459'], sun: .78, moon: 1.2, stars: .4, palms: 1, road: 0 },
    style: { sky: ['#120a29', '#371a56', '#983a76'], sun: 1.2, moon: 1.2, stars: 1, palms: 1, road: 0 },
    card: { sky: ['#1b1033', '#43205a', '#a8486a'], sun: .8, moon: 1.2, stars: .6, palms: 1, road: 0 },
  };
  const horizon = .74, turn = 2 * Math.PI, dark = '#120b1f', blue = '#2f9bd8', pink = '#e5568c';
  const rgb = hex => [1, 3, 5].map(i => parseInt(hex.slice(i, i + 2), 16));
  const css = (c, a = 1) => `rgba(${c.map(Math.round).join()},${a})`;
  const clamp = x => Math.min(1, Math.max(0, x)), ease = x => 1 - (1 - clamp(x)) ** 3, mix = (a, b, x) => a + (b - a) * x;
  const pop = x => { x = clamp(x); return x === 0 ? 0 : 1 + 2.7 * (x - 1) ** 3 + 1.7 * (x - 1) ** 2 };   // a little past full size and back
  const dice = n => { const x = Math.sin(n * 127.1 + 11.7) * 43758.5453; return x - Math.floor(x) };       // same number, same roll
  const blend = (a, b, x) => ({ sky: a.sky.map((c, i) => c.map((v, j) => mix(v, b.sky[i][j], x))),
    ...Object.fromEntries(['sun', 'moon', 'stars', 'palms', 'road'].map(k => [k, mix(a[k], b[k], x)])) });
  for (const look of Object.values(looks)) look.sky = look.sky.map(rgb);

  const still = matchMedia('(prefers-reduced-motion: reduce)');
  let c, canvas, w, h, palm, frame, from = looks.intro, now = looks.intro, kind = 'intro', last, since = 0, save, mouse = 0, drift = 0;

  const glow = (x, y, r, color, a) => {
    const g = c.createRadialGradient(x, y, 0, x, y, r); g.addColorStop(0, css(color, a)); g.addColorStop(1, css(color, 0));
    c.fillStyle = g; c.fillRect(x - r, y - r, 2 * r, 2 * r);
  };
  const circle = (x, y, r) => { c.beginPath(); c.arc(x, y, r, 0, turn) };
  const at = (x, y, size, draw) => { c.save(); c.translate(x, y); c.scale(size, size); draw(); c.restore() };
  const shape = (path, color) => { c.fillStyle = color; c.fill(new Path2D(path)) };
  const beam = (x, y, angle, length, spread, a) => {
    c.save(); c.translate(x, y); c.rotate(angle);
    const g = c.createLinearGradient(0, 0, 0, -length); g.addColorStop(0, `rgba(255,240,220,${a})`); g.addColorStop(1, 'rgba(255,240,220,0)');
    c.fillStyle = g; c.beginPath(); c.moveTo(-4, 0); c.lineTo(-spread, -length); c.lineTo(spread, -length); c.lineTo(4, 0); c.fill(); c.restore();
  };

  // Vehicles drive to the right; (0, 0) is the middle of the ground below them.
  const vehicles = {
    cars() {
      shape('M-62-14q0-12 14-13l16-2q12-15 28-15h16q14 0 28 16l18 3q8 2 8 12l-2 5h-124z', dark);
      shape('M-24-29q9-11 20-11h6v11zM6-40h8q9 0 18 11H6z', '#ffc78a');
      c.fillStyle = dark; for (const x of [-36, 40]) { circle(x, -9, 11); c.fill() }
      c.fillStyle = '#8a7f96'; for (const x of [-36, 40]) { circle(x, -9, 5); c.fill() }
      glow(68, -18, 34, [255, 226, 160], .8); glow(-62, -20, 18, [255, 70, 90], .8);
    },
    motorcycles() {
      c.strokeStyle = dark; c.lineWidth = 5; for (const x of [-22, 24]) { circle(x, -11, 9); c.stroke() }
      shape('M-26-24l20-4 16 0 8-8 5 2-6 12 8 12-5 2-8-10-14 8-14-2-12-6z', dark);
      shape('M-8-28q-6-20 6-24l12 14 8 0v5l-12 0-4 6z', dark); c.fillStyle = dark; circle(1, -56, 7); c.fill();
      glow(24, -30, 24, [255, 226, 160], .8);
    },
    boats() {
      shape('M-66-20h126q8 0 14-6-6 22-26 26h-98q-14-4-16-20z', dark); shape('M-26-20l12-17h28l18 17z', dark);
      shape('M-12-22l6-11h16l10 11z', '#ffc78a');
      shape('M-66-2q-24-8-46 2 24 4 46 2z', '#ffffff88');
    },
    helicopters(T) {
      shape('M-20-20q4-18 26-18 24 0 28 20 0 10-14 12h-24q-12 0-16-10l-46-6-6-14h6l8 9 38-3z', dark);
      shape('M10-34q16 0 20 15H10z', '#ffc78a'); shape('M-14 2h46v3h-46zM-4-8h3v11h-3zM18-8h3v11h-3zM4-46h3v10h-3z', dark);
      const reach = 56 * Math.abs(Math.cos(T * 24)) + 6; c.fillStyle = dark; c.fillRect(5 - reach, -48, 2 * reach, 3);
    },
    planes() {
      shape('M-66-22q-4 0-4-4l-6-20h10l14 16 62-2q26 2 34 10-8 6-34 6h-40z', dark); shape('M-14-20h22l-26 24h-12z', dark);
      c.fillStyle = '#ffc78a'; for (let x = -34; x < 20; x += 9) c.fillRect(x, -28, 4, 4);
    },
  };

  function confetti(t, n) {
    for (let i = 0; i < n; i++) {
      const side = i % 2 ? 1 : -1, d = dice(i), late = t - dice(i + 900) * .5; if (late < 0) continue;
      const slow = (1 - Math.exp(-1.6 * late)) / 1.6, speed = h * (1.1 + 1.5 * dice(i + 50)), way = .25 + 1.05 * d;
      const x = w / 2 + side * w * .52 - side * Math.sin(way) * speed * slow * 1.25 + Math.sin(late * 2 + i) * 12;
      const y = h * .86 - Math.cos(way) * speed * slow * 1.25 + h * .17 * late * late * .55;
      if (y > h + 20) continue;
      c.save(); c.translate(x, y); c.rotate(late * (2 + 4 * d) * side); c.scale(1, Math.cos(late * 5 + i));
      c.fillStyle = [blue, pink, '#ffb35c', '#ffe9c9', '#8f6be8'][i % 5]; c.fillRect(-5, -3, 10, 6 + 4 * d); c.restore();
    }
  }

  // What only one slide has, drawn behind the palms. a fades it in.
  const extras = {
    time(t) {   // a shooting star every few seconds
      const go = (t + 2.6) % 4, n = Math.floor((t + 2.6) / 4); if (go > .8) return;
      const x = w * (.15 + .5 * dice(n)) + go * w * .3, y = h * (.12 + .12 * dice(n + 9)) + go * h * .16;
      const g = c.createLinearGradient(x, y, x - w * .1, y - h * .055); g.addColorStop(0, `rgba(255,255,255,${.9 * Math.sin(go / .8 * Math.PI)})`); g.addColorStop(1, 'rgba(255,255,255,0)');
      c.strokeStyle = g; c.lineWidth = 2.5; c.beginPath(); c.moveTo(x, y); c.lineTo(x - w * .1, y - h * .055); c.stroke();
    },
    main(t, T, a) {   // Jason's and Lucia's colors push against each other until they meet at their real shares
      const share = save.total ? save.jason / save.total : .5, push = t < 2.4 ? Math.sin(t * 5) * .09 * (1 - t / 2.4) : 0;
      const x = w * (mix(.5, share, ease((t - .3) / 1.8)) + push), lean = h * .12, come = ease(t / .7);
      for (const [color, side] of [['#1c6a9c', -1], ['#a83a68', 1]]) {
        c.save(); c.translate(side * w * (1 - come), 0); c.globalAlpha = .82 * a; c.fillStyle = color; c.beginPath();
        c.moveTo(x + lean, 0); c.lineTo(side < 0 ? 0 : w, 0); c.lineTo(side < 0 ? 0 : w, h); c.lineTo(x - lean, h); c.fill(); c.restore();
      }
      c.globalAlpha = a * ease((t - .5) / .4); c.strokeStyle = '#ffe9d6'; c.lineWidth = 5; c.shadowColor = '#ffd0a0'; c.shadowBlur = 24;
      c.beginPath(); c.moveTo(x + lean, 0); c.lineTo(x - lean, h); c.stroke(); c.shadowBlur = 0; c.globalAlpha = a;
    },
    together(t, T, a) {
      const apart = mix(w * .7, h * .17, ease(t / 1.6)), r = h * .27, y = h * .4;
      c.lineWidth = h * .022; c.globalAlpha = .7 * a;
      for (const [color, side] of [[blue, -1], [pink, 1]]) { c.strokeStyle = color; c.shadowColor = color; c.shadowBlur = 30; circle(w / 2 + side * apart, y + Math.sin(T * 1.2 + side) * 5, r); c.stroke() }
      c.shadowBlur = 0;
      for (let i = 0; i < 16; i++) {
        const go = ((t - 1.2) * (.1 + .08 * dice(i)) + dice(i + 30)) % 1; if (t < 1.2) break;
        c.globalAlpha = a * Math.sin(go * Math.PI) * .8 * ease((t - 1.2) / 1);
        at(w * dice(i + 60) + Math.sin(T + i) * 14, h * (.95 - go), .6 + dice(i + 90), () => shape('M0 6C-16-6-9-18 0-9 9-18 16-6 0 6Z', '#ff8fb0'));
      }
      c.globalAlpha = a;
    },
    wanted(t, T, a) {   // slow, soft lights: fast flashing can set off seizures
      const wave = Math.sin(T * 4.2);
      glow(w * .08, h * .72, h * .85, [235, 40, 70], a * (.32 + .22 * wave)); glow(w * .92, h * .72, h * .85, [50, 110, 255], a * (.32 - .22 * wave));
      const x = w * (.5 + .34 * Math.sin(T * .5)), y = h * .13; beam(x, y, Math.PI + Math.sin(T * .9) * .35, h * .72, h * .13, .3 * a);
      at(x, y + 22, .8, () => { if (Math.cos(T * .5) < 0) c.scale(-1, 1); vehicles.helicopters(T) });
      const size = Math.min(30, w / 26), most = [6, 5, 4, 3, 2, 1].find(n => save.facts['stars' + n]) ?? 0;
      for (let i = 0; i < 6; i++) {
        const big = pop((t - .5 - i * .16) / .45) * size; if (big <= 0) continue;
        c.beginPath(); for (let k = 0; k < 10; k++) { const r = k % 2 ? big * .42 : big, q = k * turn / 10; c.lineTo(w / 2 + (i - 2.5) * size * 2.3 + Math.sin(q) * r, h * .66 - Math.cos(q) * r) }
        c.closePath(); c.fillStyle = i < most ? '#fff3d6' : 'rgba(255,255,255,.13)'; c.shadowColor = '#ffcf87'; c.shadowBlur = i < most ? 18 : 0; c.fill(); c.shadowBlur = 0;
      }
    },
    stolen(t, T, a) {
      const f = save.facts, y = h * horizon;
      c.fillStyle = dark; c.fillRect(0, y - 4, w, 11); for (let x = (-drift * 30) % 90; x < w; x += 90) c.fillRect(x, y, 9, 26);
      for (const [name, many, height, speed, size] of [['cars', 4, y - 3, .13, 1], ['motorcycles', 2, y - 3, .19, .95], ['boats', 2, h * .845, .07, 1.25], ['planes', 1, h * .15, .11, 1.3], ['helicopters', 1, h * .22, .08, 1]]) {
        for (let i = 0; i < Math.min(many, f[name] || 0); i++) {
          const go = (t * speed + (i + .35 * dice(i + height)) / many + (name === 'cars' ? .1 : name === 'helicopters' ? .55 : .02)) % 1.25 - .12;
          at(go * w, height + (name === 'boats' ? Math.sin(T * 2 + i) * 3 : name === 'helicopters' ? Math.sin(T * 1.4) * 8 : 0), size, () => vehicles[name](T));
        }
      }
    },
    money(t, T, a) {
      for (let i = 0; i < 46; i++) {
        const near = .55 + .75 * dice(i), y = ((t * (.1 + .09 * near) + dice(i + 20)) % 1.2 - .1) * h; if (t * .19 + .1 < dice(i + 20) * .25) continue;
        c.globalAlpha = a * (.35 + .4 * near) * ease(t / 1.2);
        c.save(); c.translate(w * dice(i + 40) + Math.sin(T * 1.3 + i) * 26, y); c.rotate(Math.sin(T * .9 + i * 2) * .6); c.scale(near, near * Math.cos(T * 2.1 + i));
        c.fillStyle = '#4f9a72'; c.fillRect(-30, -14, 60, 28); c.strokeStyle = '#b9e3c0'; c.lineWidth = 1.5; c.strokeRect(-26, -10, 52, 20); circle(0, 0, 7); c.stroke(); c.restore();
      }
      c.globalAlpha = a;
    },
    style(t, T, a) {
      for (let i = 0; i < 4; i++) beam(w * (.14 + .24 * i), h * horizon + 6, Math.sin(T * .7 + i * 1.7) * .5, h * .95, h * .1, .34 * a * ease(t));
    },
  };
  // And in front of the palms.
  const front = { style: t => confetti(t - .7, 150), card: t => confetti(t - .5, 170) };

  function road(T, a) {
    const y0 = h * horizon, x0 = w / 2 - mouse * 12, deep = h - y0, at3 = z => y0 + deep / z;
    c.globalAlpha = a; c.fillStyle = '#2a1330'; c.fillRect(0, y0, w, deep);
    c.fillStyle = '#17101f'; c.beginPath(); c.moveTo(x0 - 3, y0); c.lineTo(x0 + 3, y0); c.lineTo(x0 + w * .5, h); c.lineTo(x0 - w * .5, h); c.fill();
    c.fillStyle = '#ffd9a0';
    for (let k = 0; k < 14; k++) {
      const z = 1 + ((k * 1.1 - T * 5.2) % 15.4 + 15.4) % 15.4, z2 = z + .55, a1 = at3(z), a2 = at3(z2), r = w * .009;
      c.beginPath(); c.moveTo(x0 - r / z, a1); c.lineTo(x0 + r / z, a1); c.lineTo(x0 + r / z2, a2); c.lineTo(x0 - r / z2, a2); c.fill();
    }
    const trees = Array.from({ length: 10 }, (_, k) => 1 + ((k * 1.6 - T * 5.2) % 16 + 16) % 16).sort((p, q) => q - p);
    for (const z of trees) for (const side of [-1, 1]) {
      const tall = h * 1.15 / z; c.globalAlpha = a * clamp((17 - z) / 3) * clamp((z - 1) * 3);
      c.drawImage(palm, x0 + side * w * .66 / z - tall * .4, at3(z) - tall, tall * 230 / 330, tall);
    }
    c.globalAlpha = a;
    at(w / 2 + Math.sin(T * .8) * w * .012 + w * .1, h * .905 + Math.sin(T * 9) * .8, Math.min(1.25, w / 800), () => {
      c.fillStyle = 'rgba(0,0,0,.45)'; c.beginPath(); c.ellipse(0, 2, 82, 9, 0, 0, turn); c.fill();
      shape('M-66 0v-34q2-12 16-14l12-22q4-7 13-7h50q9 0 13 7l12 22q14 2 16 14v34h-20v-8h-92v8z', '#0d0716'); shape('M-34-49l10-19q2-3 7-3h34q5 0 7 3l10 19z', '#6d3557');
      shape('M-60-36h30v9h-30zM30-36h30v9h-30z', '#ff4a5e'); shape('M-14-24h28v10h-28z', '#cbbfd2');
      glow(-45, -31, 46, [255, 60, 80], .55); glow(45, -31, 46, [255, 60, 80], .55);
    });
  }

  function paint(time) {
    const T = time / 1000, t = still.matches ? 4 : T - since, x = still.matches ? 1 : ease(t / 1.3), y0 = h * horizon;
    now = blend(from, looks[kind], x); drift += (mouse - drift) * .06;
    c.globalAlpha = 1;
    const sky = c.createLinearGradient(0, 0, 0, y0); now.sky.forEach((color, i) => sky.addColorStop([0, .62, 1][i], css(color))); c.fillStyle = sky; c.fillRect(0, 0, w, y0 + 1);
    for (let i = 0; i < 130; i++) {
      c.fillStyle = `rgba(255,255,255,${now.stars * (.35 + .65 * dice(i + 300)) * (.65 + .35 * Math.sin(T * (1 + dice(i)) + i))})`;
      const r = 1 + 1.4 * dice(i + 200) ** 3; c.fillRect(w * dice(i) - drift * 6, y0 * .92 * dice(i + 100), r, r);
    }
    c.save(); c.beginPath(); c.rect(0, 0, w, y0); c.clip();
    const sunX = w / 2 - drift * 14, sunY = now.sun * h, r = h * .105; glow(sunX, sunY, h * .5, [255, 170, 110], .5);
    const disc = c.createLinearGradient(0, sunY - r, 0, sunY + r); disc.addColorStop(0, '#ffe2a0'); disc.addColorStop(1, '#ff7f6b'); c.fillStyle = disc; circle(sunX, sunY, r); c.fill();
    const moonX = w * .8 - drift * 10, moonY = now.moon * h; glow(moonX, moonY, h * .24, [200, 210, 255], .35); c.fillStyle = '#eef0ff'; circle(moonX, moonY, h * .045); c.fill();
    c.restore();
    // Skyline: the buildings leave the middle free for the sun.
    const wall = now.sky[1].map(v => v * .45), lights = 1 - clamp(now.sun < 1 ? .55 : 0);
    for (let i = 0, bx = -20; bx < w + 40; i++) {
      const wide = 22 + 34 * dice(i + 500), off = Math.abs(bx / w - .5) * 2, tall = h * (.03 + .17 * dice(i + 600) * Math.sin(Math.min(1, off * 1.15) * Math.PI) ** .8), left = bx - drift * 18;
      c.fillStyle = css(wall); c.fillRect(left, y0 - tall, wide + 1, tall);
      for (let k = 0; k < tall / 11 - 1; k++) for (let j = 0; j < wide / 9 - 1; j++) if (dice(i * 97 + k * 13 + j) > .66) {
        c.fillStyle = `rgba(255,214,150,${lights * (.35 + .5 * dice(i + k * 7 + j * 3))})`; c.fillRect(left + 5 + j * 9, y0 - tall + 7 + k * 11, 3, 4);
      }
      bx += wide + (dice(i + 700) > .7 ? 12 : 0);
    }
    const sea = c.createLinearGradient(0, y0, 0, h); sea.addColorStop(0, css(now.sky[2].map((v, i) => v * .5 + now.sky[0][i] * .3))); sea.addColorStop(.5, css(now.sky[0].map(v => v * .85))); sea.addColorStop(1, dark);
    c.fillStyle = sea; c.fillRect(0, y0, w, h - y0);
    for (const [gx, up, color] of [[sunX, 1 - clamp((now.sun - .74) / .1), [255, 190, 130]], [moonX, 1 - clamp((now.moon - .5) / .2), [215, 222, 255]]]) for (let i = 0; i < 15 && up > 0; i++) {
      const y = y0 + 4 + i * i * .75 + i * 3, wide = (h * .2 - i * 4) * (.55 + .45 * Math.sin(T * 1.7 + i * 1.9)); if (y > h || wide < 6) continue;
      c.fillStyle = css(color, up * (.6 - i * .035)); c.fillRect(gx - wide / 2 + Math.sin(T + i * 2.3) * 9, y, wide, 1.5 + i * .16);
    }
    if (now.road > .01) road(T, now.road);
    if (last && x < 1) { c.globalAlpha = 1 - x; extras[last]?.(t + 6, T, 1 - x) }
    c.globalAlpha = x; extras[kind]?.(t, T, x); c.globalAlpha = 1;
    if (now.palms > .01) for (const [side, tall] of [[-1, .8], [1, .66]]) {
      c.save(); c.globalAlpha = now.palms; c.translate(side < 0 ? w * .07 - drift * 34 : w * .93 - drift * 34, h * 1.01 + (1 - now.palms) * h * .5); if (side > 0) c.scale(-1, 1);
      c.transform(1, 0, Math.sin(T * .8 + side) * .018 + Math.sin(T * 1.9 + side * 2) * .006, 1, 0, 0);
      c.drawImage(palm, -h * tall * .41, -h * tall, h * tall * 230 / 330, h * tall); c.restore();
    }
    c.globalAlpha = x; front[kind]?.(t); c.globalAlpha = 1;
  }

  function size() {
    const sharp = Math.min(2, devicePixelRatio || 1); w = canvas.clientWidth; h = canvas.clientHeight;
    canvas.width = w * sharp; canvas.height = h * sharp; c.setTransform(sharp, 0, 0, sharp, 0, 0);
    if (still.matches) paint(0);
  }

  return {
    still,
    async start(target, forSave) {
      canvas = target; c = canvas.getContext('2d'); save = forSave; from = now = looks.intro; last = undefined;
      if (!palm) {   // drawn once as pixels, because the leaves are too many lines to draw 60 times a second
        const image = new Image(); image.src = 'palm.svg'; await image.decode();
        palm = document.createElement('canvas'); palm.width = 690; palm.height = 990; palm.getContext('2d').drawImage(image, 0, 0, 690, 990);
      }
      size(); addEventListener('resize', size);
      cancelAnimationFrame(frame);
      const loop = time => { paint(time); frame = requestAnimationFrame(loop) };
      if (!still.matches) frame = requestAnimationFrame(loop);
    },
    show(next) {
      if (next !== kind) { from = now; last = kind }
      else last = undefined;
      kind = next; since = performance.now() / 1000;
      if (still.matches && palm) paint(0);
    },
    look(x) { mouse = x },   // -1 left to 1 right
    stop() { cancelAnimationFrame(frame); removeEventListener('resize', size) },
  };
})();
