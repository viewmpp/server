(() => {
  const PLAN = [{"id":1,"parent":0,"name":"Pre-construction","wbs":"1","lvl":1,"start":"2026-01-12","finish":"2026-02-23","sum":1,"ms":0,"crit":1,"pct":0,"dur":"31 days","res":"","note":"","pred":[]},{"id":2,"parent":1,"name":"Agreement for lease signed","wbs":"1.1","lvl":2,"start":"2026-01-12","finish":"2026-01-12","sum":0,"ms":1,"crit":1,"pct":100,"dur":"0 days","res":"","note":"","pred":[]},{"id":3,"parent":1,"name":"Measured survey of existing floor","wbs":"1.2","lvl":2,"start":"2026-01-13","finish":"2026-01-16","sum":0,"ms":0,"crit":1,"pct":100,"dur":"4 days","res":"Priya Raman","note":"","pred":[[2,"FS",0]]},{"id":4,"parent":1,"name":"Test fits and space plan","wbs":"1.3","lvl":2,"start":"2026-01-19","finish":"2026-01-28","sum":0,"ms":0,"crit":1,"pct":100,"dur":"8 days","res":"Priya Raman, Ruth Enwright (50%)","note":"Three options priced. Client took option B with the 14-desk bench layout.","pred":[[3,"FS",0]]},{"id":5,"parent":1,"name":"Client sign-off on layout","wbs":"1.4","lvl":2,"start":"2026-01-29","finish":"2026-01-29","sum":0,"ms":1,"crit":1,"pct":100,"dur":"0 days","res":"","note":"","pred":[[4,"FS",0]]},{"id":6,"parent":1,"name":"Landlord consent pack","wbs":"1.5","lvl":2,"start":"2026-01-30","finish":"2026-02-06","sum":0,"ms":0,"crit":0,"pct":100,"dur":"6 days","res":"Ruth Enwright","note":"","pred":[[5,"FS",0]]},{"id":7,"parent":1,"name":"Landlord licence to alter granted","wbs":"1.6","lvl":2,"start":"2026-02-23","finish":"2026-02-23","sum":0,"ms":1,"crit":0,"pct":100,"dur":"0 days","res":"","note":"Ten working days with the managing agent. Assume the same on any future floor.","pred":[[6,"FS",10]]},{"id":8,"parent":0,"name":"Design and procurement","wbs":"2","lvl":1,"start":"2026-01-30","finish":"2026-04-14","sum":1,"ms":0,"crit":1,"pct":0,"dur":"51 days","res":"","note":"","pred":[]},{"id":9,"parent":8,"name":"Detailed design","wbs":"2.1","lvl":2,"start":"2026-01-30","finish":"2026-02-23","sum":1,"ms":0,"crit":1,"pct":0,"dur":"17 days","res":"","note":"","pred":[]},{"id":10,"parent":9,"name":"Partition and ceiling drawings","wbs":"2.1.1","lvl":3,"start":"2026-01-30","finish":"2026-02-12","sum":0,"ms":0,"crit":0,"pct":100,"dur":"10 days","res":"Priya Raman","note":"","pred":[[5,"FS",0]]},{"id":11,"parent":9,"name":"Mechanical and electrical coordination","wbs":"2.1.2","lvl":3,"start":"2026-01-30","finish":"2026-02-11","sum":0,"ms":0,"crit":1,"pct":100,"dur":"9 days","res":"Tom Beswick","note":"Existing riser is tighter than the landlord drawings show. Survey photos in the folder.","pred":[[5,"FS",0]]},{"id":12,"parent":9,"name":"Lighting and small power layout","wbs":"2.1.3","lvl":3,"start":"2026-02-05","finish":"2026-02-16","sum":0,"ms":0,"crit":1,"pct":100,"dur":"8 days","res":"Tom Beswick","note":"","pred":[[11,"SS",4]]},{"id":13,"parent":9,"name":"Joinery details - tea point and reception","wbs":"2.1.4","lvl":3,"start":"2026-02-13","finish":"2026-02-23","sum":0,"ms":0,"crit":0,"pct":100,"dur":"7 days","res":"Priya Raman","note":"","pred":[[10,"FS",0]]},{"id":14,"parent":8,"name":"Procurement","wbs":"2.2","lvl":2,"start":"2026-02-17","finish":"2026-04-14","sum":1,"ms":0,"crit":1,"pct":0,"dur":"39 days","res":"","note":"","pred":[]},{"id":15,"parent":14,"name":"Tender issued to three contractors","wbs":"2.2.1","lvl":3,"start":"2026-02-17","finish":"2026-02-18","sum":0,"ms":0,"crit":1,"pct":100,"dur":"2 days","res":"Ruth Enwright","note":"","pred":[[10,"FS",0],[12,"FS",0]]},{"id":16,"parent":14,"name":"Tender period","wbs":"2.2.2","lvl":3,"start":"2026-02-19","finish":"2026-03-06","sum":0,"ms":0,"crit":1,"pct":100,"dur":"12 days","res":"","note":"","pred":[[15,"FS",0]]},{"id":17,"parent":14,"name":"Tender review and levelling","wbs":"2.2.3","lvl":3,"start":"2026-03-09","finish":"2026-03-13","sum":0,"ms":0,"crit":1,"pct":100,"dur":"5 days","res":"Ruth Enwright, Callum Doyle (50%)","note":"Lowest was 9% under the others on M\u0026E. Asked them to reprice - they had missed the sprinkler drops.","pred":[[16,"FS",0]]},{"id":18,"parent":14,"name":"Contractor appointed","wbs":"2.2.4","lvl":3,"start":"2026-03-16","finish":"2026-03-16","sum":0,"ms":1,"crit":1,"pct":100,"dur":"0 days","res":"","note":"","pred":[[17,"FS",0]]},{"id":19,"parent":14,"name":"Bespoke joinery ordered","wbs":"2.2.5","lvl":3,"start":"2026-03-17","finish":"2026-03-17","sum":0,"ms":0,"crit":0,"pct":100,"dur":"1 days","res":"Callum Doyle","note":"","pred":[[13,"FS",0],[18,"FS",0]]},{"id":20,"parent":14,"name":"Joinery manufacture","wbs":"2.2.6","lvl":3,"start":"2026-03-18","finish":"2026-04-14","sum":0,"ms":0,"crit":0,"pct":100,"dur":"18 days","res":"","note":"Eight week lead quoted, five achieved. Do not rely on it next time.","pred":[[19,"FS",0]]},{"id":21,"parent":14,"name":"Light fittings ordered","wbs":"2.2.7","lvl":3,"start":"2026-03-17","finish":"2026-03-17","sum":0,"ms":0,"crit":0,"pct":100,"dur":"1 days","res":"Callum Doyle","note":"","pred":[[18,"FS",0]]},{"id":22,"parent":14,"name":"Light fitting delivery","wbs":"2.2.8","lvl":3,"start":"2026-03-18","finish":"2026-04-08","sum":0,"ms":0,"crit":0,"pct":100,"dur":"14 days","res":"","note":"","pred":[[21,"FS",0]]},{"id":23,"parent":14,"name":"Furniture ordered","wbs":"2.2.9","lvl":3,"start":"2026-03-17","finish":"2026-03-17","sum":0,"ms":0,"crit":0,"pct":100,"dur":"1 days","res":"Ruth Enwright","note":"","pred":[[18,"FS",0]]},{"id":24,"parent":0,"name":"Site works","wbs":"3","lvl":1,"start":"2026-03-17","finish":"2026-06-11","sum":1,"ms":0,"crit":1,"pct":0,"dur":"60 days","res":"","note":"","pred":[]},{"id":25,"parent":24,"name":"Enabling works","wbs":"3.1","lvl":2,"start":"2026-03-17","finish":"2026-03-31","sum":1,"ms":0,"crit":1,"pct":0,"dur":"11 days","res":"","note":"","pred":[]},{"id":26,"parent":25,"name":"Site set up and floor protection","wbs":"3.1.1","lvl":3,"start":"2026-03-17","finish":"2026-03-19","sum":0,"ms":0,"crit":1,"pct":100,"dur":"3 days","res":"Callum Doyle","note":"","pred":[[18,"FS",0]]},{"id":27,"parent":25,"name":"Strip out partitions and floor finishes","wbs":"3.1.2","lvl":3,"start":"2026-03-20","finish":"2026-03-31","sum":0,"ms":0,"crit":1,"pct":100,"dur":"8 days","res":"Callum Doyle","note":"","pred":[[26,"FS",0]]},{"id":28,"parent":25,"name":"Remove redundant mechanical and electrical","wbs":"3.1.3","lvl":3,"start":"2026-03-25","finish":"2026-03-31","sum":0,"ms":0,"crit":0,"pct":100,"dur":"5 days","res":"Marek Kowalczyk","note":"Found live circuits feeding level 5 in the same trunking. Isolated out of hours.","pred":[[27,"SS",3]]},{"id":29,"parent":24,"name":"First fix","wbs":"3.2","lvl":2,"start":"2026-04-01","finish":"2026-04-24","sum":1,"ms":0,"crit":1,"pct":0,"dur":"16 days","res":"","note":"","pred":[]},{"id":30,"parent":29,"name":"Builderswork openings and riser alterations","wbs":"3.2.1","lvl":3,"start":"2026-04-01","finish":"2026-04-10","sum":0,"ms":0,"crit":1,"pct":100,"dur":"6 days","res":"Callum Doyle","note":"","pred":[[27,"FS",0]]},{"id":31,"parent":29,"name":"First fix electrical containment","wbs":"3.2.2","lvl":3,"start":"2026-04-13","finish":"2026-04-24","sum":0,"ms":0,"crit":1,"pct":100,"dur":"10 days","res":"Marek Kowalczyk","note":"","pred":[[30,"FS",0]]},{"id":32,"parent":29,"name":"Ductwork modifications","wbs":"3.2.3","lvl":3,"start":"2026-04-13","finish":"2026-04-17","sum":0,"ms":0,"crit":0,"pct":100,"dur":"5 days","res":"Tom Beswick (50%)","note":"","pred":[[30,"FS",0]]},{"id":33,"parent":29,"name":"Sprinkler head relocation","wbs":"3.2.4","lvl":3,"start":"2026-04-15","finish":"2026-04-17","sum":0,"ms":0,"crit":0,"pct":100,"dur":"3 days","res":"Marek Kowalczyk (50%)","note":"","pred":[[32,"SS",2]]},{"id":34,"parent":24,"name":"Partitions and ceilings","wbs":"3.3","lvl":2,"start":"2026-04-27","finish":"2026-05-28","sum":1,"ms":0,"crit":1,"pct":0,"dur":"23 days","res":"","note":"","pred":[]},{"id":35,"parent":34,"name":"Metal stud partitions erected","wbs":"3.3.1","lvl":3,"start":"2026-04-27","finish":"2026-05-13","sum":0,"ms":0,"crit":1,"pct":100,"dur":"12 days","res":"Sandra Ilic","note":"","pred":[[31,"FS",0]]},{"id":36,"parent":34,"name":"Plasterboard, tape and joint","wbs":"3.3.2","lvl":3,"start":"2026-05-05","finish":"2026-05-18","sum":0,"ms":0,"crit":1,"pct":100,"dur":"10 days","res":"Sandra Ilic","note":"","pred":[[35,"SS",5]]},{"id":37,"parent":34,"name":"Suspended ceiling grid","wbs":"3.3.3","lvl":3,"start":"2026-05-19","finish":"2026-05-28","sum":0,"ms":0,"crit":1,"pct":100,"dur":"8 days","res":"Sandra Ilic","note":"","pred":[[36,"FS",0],[33,"FS",0]]},{"id":38,"parent":34,"name":"Acoustic infill to meeting rooms","wbs":"3.3.4","lvl":3,"start":"2026-05-22","finish":"2026-05-27","sum":0,"ms":0,"crit":0,"pct":100,"dur":"4 days","res":"Sandra Ilic (50%)","note":"Client asked for 45dB to the two rooms on the south side after the mock-up.","pred":[[37,"SS",3]]},{"id":39,"parent":24,"name":"Second fix","wbs":"3.4","lvl":2,"start":"2026-05-14","finish":"2026-06-11","sum":1,"ms":0,"crit":1,"pct":0,"dur":"21 days","res":"","note":"","pred":[]},{"id":40,"parent":39,"name":"Second fix electrical","wbs":"3.4.1","lvl":3,"start":"2026-05-29","finish":"2026-06-11","sum":0,"ms":0,"crit":1,"pct":90,"dur":"10 days","res":"Marek Kowalczyk","note":"","pred":[[37,"FS",0]]},{"id":41,"parent":39,"name":"Light fittings installed","wbs":"3.4.2","lvl":3,"start":"2026-06-04","finish":"2026-06-11","sum":0,"ms":0,"crit":1,"pct":65,"dur":"6 days","res":"Marek Kowalczyk","note":"","pred":[[40,"SS",4],[22,"FS",0]]},{"id":42,"parent":39,"name":"Data cabling and testing","wbs":"3.4.3","lvl":3,"start":"2026-05-29","finish":"2026-06-10","sum":0,"ms":0,"crit":0,"pct":55,"dur":"9 days","res":"Dev Chatterjee","note":"Two runs failed Cat6A certification on the first test. Reterminating both ends before we retest.","pred":[[37,"FS",0]]},{"id":43,"parent":39,"name":"Doors, frames and ironmongery","wbs":"3.4.4","lvl":3,"start":"2026-05-19","finish":"2026-05-27","sum":0,"ms":0,"crit":0,"pct":100,"dur":"7 days","res":"Sandra Ilic (50%)","note":"","pred":[[36,"FS",0]]},{"id":44,"parent":39,"name":"Tea point plumbing","wbs":"3.4.5","lvl":3,"start":"2026-05-14","finish":"2026-05-19","sum":0,"ms":0,"crit":0,"pct":100,"dur":"4 days","res":"Marek Kowalczyk (50%)","note":"","pred":[[35,"FS",0]]},{"id":45,"parent":0,"name":"Finishes","wbs":"4","lvl":1,"start":"2026-05-28","finish":"2026-07-13","sum":1,"ms":0,"crit":1,"pct":0,"dur":"33 days","res":"","note":"","pred":[]},{"id":46,"parent":45,"name":"Mist coat and first coat decoration","wbs":"4.1","lvl":2,"start":"2026-05-28","finish":"2026-06-04","sum":0,"ms":0,"crit":0,"pct":40,"dur":"6 days","res":"Bilal Osman","note":"","pred":[[43,"FS",0]]},{"id":47,"parent":45,"name":"Final coat decoration","wbs":"4.2","lvl":2,"start":"2026-06-12","finish":"2026-06-18","sum":0,"ms":0,"crit":1,"pct":0,"dur":"5 days","res":"Bilal Osman","note":"","pred":[[46,"FS",0],[41,"FS",0]]},{"id":48,"parent":45,"name":"Carpet tiles to open plan","wbs":"4.3","lvl":2,"start":"2026-06-19","finish":"2026-06-26","sum":0,"ms":0,"crit":1,"pct":0,"dur":"6 days","res":"Nikki Groves","note":"","pred":[[47,"FS",0]]},{"id":49,"parent":45,"name":"Vinyl to tea point and wet areas","wbs":"4.4","lvl":2,"start":"2026-06-19","finish":"2026-06-23","sum":0,"ms":0,"crit":0,"pct":0,"dur":"3 days","res":"Nikki Groves","note":"","pred":[[47,"FS",0]]},{"id":50,"parent":45,"name":"Joinery installation","wbs":"4.5","lvl":2,"start":"2026-06-29","finish":"2026-07-08","sum":0,"ms":0,"crit":1,"pct":0,"dur":"8 days","res":"Sandra Ilic","note":"","pred":[[20,"FS",0],[48,"FS",0]]},{"id":51,"parent":45,"name":"Glazed manifestation and signage","wbs":"4.6","lvl":2,"start":"2026-07-09","finish":"2026-07-13","sum":0,"ms":0,"crit":1,"pct":0,"dur":"3 days","res":"Nikki Groves (50%)","note":"","pred":[[50,"FS",0]]},{"id":52,"parent":0,"name":"Commissioning and handover","wbs":"5","lvl":1,"start":"2026-06-19","finish":"2026-08-11","sum":1,"ms":0,"crit":1,"pct":0,"dur":"38 days","res":"","note":"","pred":[]},{"id":53,"parent":52,"name":"Mechanical and electrical commissioning","wbs":"5.1","lvl":2,"start":"2026-06-19","finish":"2026-06-26","sum":0,"ms":0,"crit":0,"pct":0,"dur":"6 days","res":"Marek Kowalczyk, Tom Beswick (50%)","note":"","pred":[[47,"FS",0],[42,"FS",0]]},{"id":54,"parent":52,"name":"Building control inspection","wbs":"5.2","lvl":2,"start":"2026-06-29","finish":"2026-06-30","sum":0,"ms":0,"crit":0,"pct":0,"dur":"2 days","res":"Ruth Enwright (50%)","note":"","pred":[[53,"FS",0]]},{"id":55,"parent":52,"name":"Snagging inspection","wbs":"5.3","lvl":2,"start":"2026-07-14","finish":"2026-07-16","sum":0,"ms":0,"crit":1,"pct":0,"dur":"3 days","res":"Ruth Enwright, Callum Doyle","note":"","pred":[[51,"FS",0],[54,"FS",0]]},{"id":56,"parent":52,"name":"Snagging works","wbs":"5.4","lvl":2,"start":"2026-07-17","finish":"2026-07-28","sum":0,"ms":0,"crit":1,"pct":0,"dur":"8 days","res":"Callum Doyle","note":"Allow eight days. On the last two floors it was six and eleven.","pred":[[55,"FS",0]]},{"id":57,"parent":52,"name":"Furniture delivery and build","wbs":"5.5","lvl":2,"start":"2026-07-22","finish":"2026-07-28","sum":0,"ms":0,"crit":1,"pct":0,"dur":"5 days","res":"Nikki Groves","note":"","pred":[[48,"FS",0],[56,"SS",3]]},{"id":58,"parent":52,"name":"IT equipment and AV install","wbs":"5.6","lvl":2,"start":"2026-07-24","finish":"2026-07-31","sum":0,"ms":0,"crit":1,"pct":0,"dur":"6 days","res":"Dev Chatterjee","note":"","pred":[[42,"FS",0],[57,"SS",2]]},{"id":59,"parent":52,"name":"Builders clean","wbs":"5.7","lvl":2,"start":"2026-07-29","finish":"2026-07-30","sum":0,"ms":0,"crit":0,"pct":0,"dur":"2 days","res":"Frank Adeyemi","note":"","pred":[[56,"FS",0]]},{"id":60,"parent":52,"name":"Client walk-round","wbs":"5.8","lvl":2,"start":"2026-08-03","finish":"2026-08-03","sum":0,"ms":0,"crit":1,"pct":0,"dur":"1 days","res":"Ruth Enwright","note":"","pred":[[59,"FS",0],[58,"FS",0]]},{"id":61,"parent":52,"name":"Practical completion","wbs":"5.9","lvl":2,"start":"2026-08-04","finish":"2026-08-04","sum":0,"ms":1,"crit":1,"pct":0,"dur":"0 days","res":"","note":"","pred":[[60,"FS",0]]},{"id":62,"parent":52,"name":"O and M manuals and as-built drawings","wbs":"5.10","lvl":2,"start":"2026-08-04","finish":"2026-08-11","sum":0,"ms":0,"crit":1,"pct":0,"dur":"6 days","res":"Callum Doyle (50%)","note":"","pred":[[61,"SS",0]]}];
  const HOLIDAYS = [{"day":"2026-04-03","name":"Bank holiday"},{"day":"2026-04-06","name":"Bank holiday"},{"day":"2026-05-04","name":"Contractor shutdown"}];
  const reduce = matchMedia('(prefers-reduced-motion: reduce)').matches;
  const DAY = 86400000;
  const ORIGIN = Date.UTC(2026, 0, 12);
  const dayOf = (s) => (Date.UTC(+s.slice(0, 4), +s.slice(5, 7) - 1, +s.slice(8, 10)) - ORIGIN) / DAY;
  const SPAN = dayOf('2026-08-16') + 1;
  const ROW = 34;
  const MONTHS = ['Jan', 'Feb', 'Mar', 'Apr', 'May', 'Jun', 'Jul', 'Aug', 'Sep', 'Oct', 'Nov', 'Dec'];
  const LONG = ['January', 'February', 'March', 'April', 'May', 'June', 'July', 'August', 'September', 'October', 'November', 'December'];
  const WEEK = ['Sun', 'Mon', 'Tue', 'Wed', 'Thu', 'Fri', 'Sat'];
  const NAMES = { FS: '', SS: ' SS', FF: ' FF', SF: ' SF' };

  const byId = new Map(PLAN.map((t) => [t.id, t]));
  PLAN.forEach((t) => { t.a = dayOf(t.start); t.b = dayOf(t.finish) + 1; t.kids = []; });
  PLAN.forEach((t) => { if (t.parent) byId.get(t.parent).kids.push(t); });

  const el = (tag, cls, text) => {
    const n = document.createElement(tag);
    if (cls) n.className = cls;
    if (text != null) n.textContent = text;
    return n;
  };
  const dateAt = (d) => new Date(ORIGIN + d * DAY);
  const longDate = (s) => {
    const d = dateAt(dayOf(s));
    return `${WEEK[d.getUTCDay()]} ${d.getUTCDate()} ${MONTHS[d.getUTCMonth()]} ${d.getUTCFullYear()}`;
  };

  const shaderBg = () => {
    const hero = document.querySelector('.ix .home-hero');
    if (!hero || !hero.getClientRects().length) return;
    const canvas = el('canvas', 'ix-shader');
    canvas.setAttribute('aria-hidden', 'true');
    const gl = canvas.getContext('webgl', { antialias: false, alpha: false, premultipliedAlpha: false, powerPreference: 'low-power' });
    if (!gl) { hero.classList.add('ix-shader-off'); return; }
    hero.prepend(canvas);

    const vs = 'attribute vec2 a;void main(){gl_Position=vec4(a,0.,1.);}';
    const fs = `precision highp float;
uniform vec2 uRes;uniform float uTime;uniform vec2 uLight;uniform vec4 uText;uniform vec4 uText2;uniform vec3 uBg;uniform vec3 uDeep;uniform vec3 uCore;uniform float uGrain;
float hash(vec2 p){p=fract(p*vec2(123.34,456.21));p+=dot(p,p+45.32);return fract(p.x*p.y);}
void main(){
  vec2 frag=gl_FragCoord.xy;
  vec2 p=(frag-.5*uRes)/uRes.y;
  float laneH=.076;
  float lane=floor(p.y/laneH);
  float ly=(fract(p.y/laneH)-.5)*laneH;
  float r=hash(vec2(lane,7.31));
  float speed=.010+r*.016;
  float cellW=.38+r*.34;
  float x=p.x+uTime*speed+r*13.;
  float cell=floor(x/cellW);
  float cx=fract(x/cellW)*cellW;
  float on=step(.55,hash(vec2(lane*1.7,cell)));
  float len=cellW*(.32+.5*hash(vec2(cell+3.1,lane)));
  float start=(cellW-len)*hash(vec2(cell,lane+5.7));
  float th=.0115;
  float hl=len*.5;
  float px=cx-start-hl;
  vec2 q=vec2(max(abs(px)-hl+th,0.),ly);
  float dist=length(q)-th;
  float aa=1.5/uRes.y;
  float bar=1.-smoothstep(-aa,aa,dist);
  float glow=exp(-max(dist,0.)*70.);
  float grad=.35+.65*smoothstep(-hl,hl,px);
  float head=exp(-pow((px-hl+th)/(th*2.2),2.))*bar*.6;
  float I=on*(bar*grad*.62+head*.8+glow*grad*.26);
  vec2 l=(p-uLight)/vec2(.66,.27);
  float env=exp(-dot(l,l));
  vec2 t=(p-uText.xy)/uText.zw;
  vec2 t2=(p-uText2.xy)/uText2.zw;
  float hide=max(exp(-dot(t,t)*1.6),exp(-dot(t2,t2)*1.6));
  I*=env*(1.-.9*hide);
  I+=env*.05*(1.-hide);
  float g=hash(frag+fract(uTime*.37)*97.)-.5;
  I=clamp(I+g*uGrain*smoothstep(.01,.4,I),0.,1.);
  vec3 col=mix(uBg,uDeep,smoothstep(0.,.45,I));
  col=mix(col,uCore,smoothstep(.42,1.,I));
  gl_FragColor=vec4(col,1.);
}`;
    const compile = (type, src) => { const s = gl.createShader(type); gl.shaderSource(s, src); gl.compileShader(s); return gl.getShaderParameter(s, gl.COMPILE_STATUS) ? s : null; };
    const v = compile(gl.VERTEX_SHADER, vs);
    const f = compile(gl.FRAGMENT_SHADER, fs);
    const prog = gl.createProgram();
    if (!v || !f) { canvas.remove(); hero.classList.add('ix-shader-off'); return; }
    gl.attachShader(prog, v);
    gl.attachShader(prog, f);
    gl.linkProgram(prog);
    if (!gl.getProgramParameter(prog, gl.LINK_STATUS)) { canvas.remove(); hero.classList.add('ix-shader-off'); return; }
    gl.useProgram(prog);
    const buf = gl.createBuffer();
    gl.bindBuffer(gl.ARRAY_BUFFER, buf);
    gl.bufferData(gl.ARRAY_BUFFER, new Float32Array([-1, -1, 3, -1, -1, 3]), gl.STATIC_DRAW);
    const loc = gl.getAttribLocation(prog, 'a');
    gl.enableVertexAttribArray(loc);
    gl.vertexAttribPointer(loc, 2, gl.FLOAT, false, 0, 0);
    const U = {};
    ['uRes', 'uTime', 'uLight', 'uText', 'uText2', 'uBg', 'uDeep', 'uCore', 'uGrain'].forEach((n) => { U[n] = gl.getUniformLocation(prog, n); });

    const hex = (h) => [1, 3, 5].map((i) => parseInt(h.slice(i, i + 2), 16) / 255);
    const PALETTES = {
      dark: { bg: '#101113', deep: '#103a23', core: '#4cc27b', grain: 0.05 },
      light: { bg: '#f8f8f8', deep: '#d4ebdc', core: '#74c290', grain: 0.04 },
    };
    const applyTheme = () => {
      const p = PALETTES[document.documentElement.getAttribute('data-theme') === 'dark' ? 'dark' : 'light'];
      gl.uniform3fv(U.uBg, hex(p.bg));
      gl.uniform3fv(U.uDeep, hex(p.deep));
      gl.uniform3fv(U.uCore, hex(p.core));
      gl.uniform1f(U.uGrain, p.grain);
    };

    const toP = (r, x, y) => [(x - r.left - r.width / 2) / r.height, (r.top + r.height / 2 - y) / r.height];
    const measure = () => {
      const r = hero.getBoundingClientRect();
      if (!r.height) return;
      const h1 = hero.querySelector('h1');
      const lead = hero.querySelector('.lead');
      const drop = hero.querySelector('.home-drop');
      const zone = (uniform, nodes, padY) => {
        const rects = nodes.filter(Boolean).map((n) => n.getBoundingClientRect()).filter((b) => b.width);
        if (!rects.length) { gl.uniform4f(uniform, 0, 10, 1, 1); return; }
        const top = Math.min(...rects.map((b) => b.top)) - padY;
        const bottom = Math.max(...rects.map((b) => b.bottom)) + padY;
        const left = Math.min(...rects.map((b) => b.left));
        const right = Math.max(...rects.map((b) => b.right));
        const c = toP(r, (left + right) / 2, (top + bottom) / 2);
        gl.uniform4f(uniform, c[0], c[1], Math.max(0.05, (right - left) / 2 / r.height), Math.max(0.04, (bottom - top) / 2 / r.height));
      };
      zone(U.uText, [h1, lead], 16);
      zone(U.uText2, [hero.querySelector('.home-privacy'), hero.querySelector('.home-convert')], 10);
      if (drop) {
        const d = drop.getBoundingClientRect();
        const c = toP(r, d.left + d.width / 2, d.top + d.height / 2);
        home[0] = c[0];
        home[1] = c[1];
        tx = home[0];
        ty = home[1];
      }
    };
    const size = () => {
      const scale = Math.min(window.devicePixelRatio || 1, 1.5) * 0.7;
      const w = Math.max(1, Math.round(hero.clientWidth * scale));
      const h = Math.max(1, Math.round(hero.clientHeight * scale));
      if (canvas.width !== w || canvas.height !== h) { canvas.width = w; canvas.height = h; gl.viewport(0, 0, w, h); }
      gl.uniform2f(U.uRes, w, h);
      measure();
    };

    const home = [0, -0.1];
    let lx = home[0], ly = home[1], tx = home[0], ty = home[1];
    const start = performance.now() - 40000;
    let raf = 0, visible = true, shown = false;

    const frame = (now) => {
      lx += (tx - lx) * 0.035;
      ly += (ty - ly) * 0.035;
      gl.uniform1f(U.uTime, (now - start) / 1000);
      gl.uniform2f(U.uLight, lx, ly);
      gl.drawArrays(gl.TRIANGLES, 0, 3);
      if (!shown) { shown = true; canvas.classList.add('is-on'); }
      raf = !reduce && visible && !document.hidden ? requestAnimationFrame(frame) : 0;
    };
    const kick = () => { if (!raf) raf = requestAnimationFrame(frame); };

    applyTheme();
    size();
    kick();

    new MutationObserver(() => { applyTheme(); kick(); }).observe(document.documentElement, { attributes: true, attributeFilter: ['data-theme'] });
    let timer = 0;
    addEventListener('resize', () => { clearTimeout(timer); timer = setTimeout(() => { size(); kick(); }, 120); });
    document.addEventListener('visibilitychange', kick);
    if ('IntersectionObserver' in window) {
      new IntersectionObserver((entries) => { visible = entries[0].isIntersecting; kick(); }).observe(hero);
    }
    if (!reduce && matchMedia('(pointer: fine)').matches) {
      addEventListener('pointermove', (e) => {
        const r = hero.getBoundingClientRect();
        if (e.clientY > r.bottom) return;
        const nx = (e.clientX - (r.left + r.width / 2)) / r.height;
        const ny = -(e.clientY - (r.top + r.height / 2)) / r.height;
        tx = home[0] + Math.max(-0.35, Math.min(0.35, nx * 0.35));
        ty = home[1] + Math.max(-0.2, Math.min(0.2, ny * 0.35));
      }, { passive: true });
    }
  };
  const live = () => {
    const host = document.querySelector('[data-live]');
    if (!host || !host.getClientRects().length) return;
    const facts = document.querySelector('[data-live-facts]');

    const state = { scale: 'week', crit: true, closed: new Set([8, 24, 45, 52]), selected: null, focus: null, pinned: null };
    const FIXED = { day: 30, week: 11, month: 4.6 };

    host.textContent = '';
    host.classList.add('is-live', 'is-crit-on');
    if (facts) facts.classList.add('is-live');

    const bar = el('div', 'lv-bar');
    const file = el('span', 'lv-file');
    file.innerHTML = '<svg viewBox="0 0 20 20" aria-hidden="true"><path d="M11 2.5H5.5A1.5 1.5 0 0 0 4 4v12a1.5 1.5 0 0 0 1.5 1.5h9A1.5 1.5 0 0 0 16 16V7.5L11 2.5Z"/><path d="M11 2.5V7a.5.5 0 0 0 .5.5H16"/></svg>';
    file.appendChild(el('b', null, 'Fenchurch St - level 4 fit-out.mpp'));
    const seg = el('div', 'lv-seg');
    seg.setAttribute('role', 'group');
    seg.setAttribute('aria-label', 'Time scale');
    const scaleButtons = ['day', 'week', 'month', 'quarter'].map((s) => {
      const b = el('button', null, s[0].toUpperCase() + s.slice(1));
      b.type = 'button';
      b.dataset.scale = s;
      b.setAttribute('aria-pressed', String(s === state.scale));
      seg.appendChild(b);
      return b;
    });
    const sw = el('label', 'lv-switch');
    const box = el('input');
    box.type = 'checkbox';
    box.checked = state.crit;
    sw.append(box, el('span'), document.createTextNode('Critical path'));
    bar.append(file, seg, sw);

    const scroll = el('div', 'lv-scroll');
    const inner = el('div', 'lv-inner is-still');
    const head = el('div', 'lv-head');
    const corner = el('div', 'lv-corner', 'Task name');
    const ticks = el('div', 'lv-ticks');
    head.append(corner, ticks);
    const bg = el('div', 'lv-bg');
    const svg = document.createElementNS('http://www.w3.org/2000/svg', 'svg');
    svg.setAttribute('class', 'lv-links');
    svg.setAttribute('aria-hidden', 'true');
    const rows = el('div', 'lv-rows');
    inner.append(head, bg, svg, rows);
    scroll.appendChild(inner);

    const card = el('div', 'lv-card');
    card.setAttribute('role', 'dialog');
    card.setAttribute('aria-label', 'Task details');
    host.append(bar, scroll, card);

    const gridWidth = () => (host.clientWidth < 640 ? 168 : 260);
    const pxFor = (s) => (s === 'quarter' ? Math.max(1.2, (scroll.clientWidth - gridWidth() - 16) / SPAN) : FIXED[s]);

    const visible = () => {
      const out = [];
      const walk = (list) => list.forEach((t) => { out.push(t); if (t.kids.length && !state.closed.has(t.id)) walk(t.kids); });
      walk(PLAN.filter((t) => !t.parent));
      return out;
    };

    let shown = [];
    let barsById = new Map();

    const units = (kind) => {
      const out = [];
      let start = 0;
      const key = (d) => {
        const dt = dateAt(d);
        if (kind === 'day') return d;
        if (kind === 'week') return Math.floor(d / 7);
        if (kind === 'month') return dt.getUTCFullYear() * 12 + dt.getUTCMonth();
        if (kind === 'quarter') return dt.getUTCFullYear() * 4 + Math.floor(dt.getUTCMonth() / 3);
        return dt.getUTCFullYear();
      };
      const label = (d, width) => {
        const dt = dateAt(d);
        if (kind === 'day') return String(dt.getUTCDate());
        if (kind === 'week') return `${dt.getUTCDate()} ${MONTHS[dt.getUTCMonth()]}`;
        if (kind === 'month') return width > 120 ? `${LONG[dt.getUTCMonth()]} ${dt.getUTCFullYear()}` : MONTHS[dt.getUTCMonth()];
        if (kind === 'quarter') return width > 90 ? `Q${Math.floor(dt.getUTCMonth() / 3) + 1} ${dt.getUTCFullYear()}` : `Q${Math.floor(dt.getUTCMonth() / 3) + 1}`;
        return String(dt.getUTCFullYear());
      };
      for (let d = 1; d <= SPAN; d++) {
        if (d === SPAN || key(d) !== key(start)) {
          out.push({ a: start, b: d, label });
          start = d;
        }
      }
      return out;
    };

    const LEVELS = { day: ['month', 'day'], week: ['month', 'week'], month: ['quarter', 'month'], quarter: ['year', 'quarter'] };

    const drawTicks = (px) => {
      ticks.textContent = '';
      ticks.style.width = `${SPAN * px}px`;
      LEVELS[state.scale].forEach((kind, row) => {
        units(kind).forEach((u) => {
          const w = (u.b - u.a) * px;
          const t = el('span', `lv-tick ${row ? 'lv-tick--bottom' : 'lv-tick--top'}`, w > 18 ? u.label(u.a, w) : '');
          t.style.left = `${u.a * px}px`;
          t.style.width = `${w}px`;
          ticks.appendChild(t);
        });
      });
    };

    const drawBackground = (px) => {
      bg.textContent = '';
      bg.style.width = `${SPAN * px}px`;
      HOLIDAYS.forEach((h) => {
        const d = dayOf(h.day);
        const n = el('div', 'lv-hol');
        n.style.left = `${d * px}px`;
        n.style.width = `${Math.max(2, px)}px`;
        n.appendChild(el('span', null, h.name));
        bg.appendChild(n);
      });
    };

    const geometry = (t, px) => {
      if (t.ms) { const x = t.b * px; return { x1: x - 7, x2: x + 7, left: x, width: 14 }; }
      const left = t.a * px;
      const width = Math.max(3, (t.b - t.a) * px);
      return { x1: left, x2: left + width, left, width };
    };

    const drawLinks = (px) => {
      while (svg.firstChild) svg.removeChild(svg.firstChild);
      svg.setAttribute('width', SPAN * px);
      svg.setAttribute('height', shown.length * ROW);
      const pos = new Map();
      shown.forEach((t, i) => pos.set(t.id, { ...geometry(t, px), y: i * ROW + ROW / 2 }));
      const ns = 'http://www.w3.org/2000/svg';
      shown.forEach((t) => {
        const s = pos.get(t.id);
        t.pred.forEach(([pid, type]) => {
          const p = pos.get(pid);
          if (!p) return;
          const pred = byId.get(pid);
          const fromStart = type[0] === 'S';
          const toStart = type[1] === 'S';
          const sx = fromStart ? p.x1 : p.x2;
          const ex = sx + (fromStart ? -8 : 8);
          const sy = p.y;
          const ty = s.y;
          let d;
          let head;
          if (toStart) {
            const tx = s.x1 - 1;
            if (tx - 6 >= ex) d = `M${sx} ${sy}H${ex}V${ty}H${tx}`;
            else {
              const mid = ty > sy ? ty - ROW / 2 : ty + ROW / 2;
              d = `M${sx} ${sy}H${ex}V${mid}H${tx - 10}V${ty}H${tx}`;
            }
            head = `M${tx - 5} ${ty - 4}L${tx} ${ty}L${tx - 5} ${ty + 4}Z`;
          } else {
            const tx = s.x2 + 1;
            const turn = Math.max(ex, tx + 10);
            d = `M${sx} ${sy}H${turn}V${ty}H${tx}`;
            head = `M${tx + 5} ${ty - 4}L${tx} ${ty}L${tx + 5} ${ty + 4}Z`;
          }
          const crit = t.crit && pred.crit ? ' is-crit' : '';
          const line = document.createElementNS(ns, 'path');
          line.setAttribute('d', d);
          line.setAttribute('class', crit.trim());
          const tip = document.createElementNS(ns, 'path');
          tip.setAttribute('d', head);
          tip.setAttribute('class', `head${crit}`);
          svg.append(line, tip);
        });
      });
      svg.classList.remove('is-fresh');
      svg.getBoundingClientRect();
      requestAnimationFrame(() => svg.classList.add('is-fresh'));
    };

    const place = (px) => {
      shown.forEach((t) => {
        const b = barsById.get(t.id);
        const g = geometry(t, px);
        b.style.left = `${g.left}px`;
        if (!t.ms) b.style.width = `${g.width}px`;
      });
      rows.querySelectorAll('.lv-track').forEach((tr) => { tr.style.width = `${SPAN * px}px`; });
    };

    const layout = (animate) => {
      const px = pxFor(state.scale);
      const gw = gridWidth();
      inner.style.setProperty('--grid-w', `${gw}px`);
      inner.style.setProperty('--px', px);
      inner.style.width = `${gw + SPAN * px}px`;
      inner.classList.toggle('is-tight', px < 4);
      inner.classList.toggle('is-still', !animate || reduce);
      drawTicks(px);
      drawBackground(px);
      place(px);
      drawLinks(px);
      return px;
    };

    const caretSvg = '<svg viewBox="0 0 12 12" aria-hidden="true"><path d="m3 4.5 3 3 3-3"/></svg>';

    const buildRows = (fresh) => {
      const before = new Set(shown.map((t) => t.id));
      shown = visible();
      barsById = new Map();
      rows.textContent = '';
      shown.forEach((t) => {
        const row = el('div', `lv-row${t.id === state.selected ? ' is-selected' : ''}`);
        if (fresh && !before.has(t.id)) row.classList.add('is-new');
        row.dataset.id = t.id;
        const name = el('div', `lv-name${t.sum ? ' is-sum' : ''}`);
        name.style.setProperty('--lvl', t.lvl);
        if (t.kids.length) {
          const c = el('button', 'lv-caret');
          c.type = 'button';
          c.innerHTML = caretSvg;
          c.setAttribute('aria-expanded', String(!state.closed.has(t.id)));
          c.setAttribute('aria-label', `${state.closed.has(t.id) ? 'Expand' : 'Collapse'} ${t.name}`);
          c.addEventListener('click', (e) => { e.stopPropagation(); toggle(t.id); });
          name.appendChild(c);
        }
        name.appendChild(el('span', 'lv-label', t.name));
        name.addEventListener('click', (e) => { e.stopPropagation(); open(t.id); });
        const track = el('div', 'lv-track');
        const task = el('button', `lv-task${t.sum ? ' is-sum' : ''}${t.ms ? ' is-ms' : ''}${t.crit ? ' is-crit' : ''}${t.id === state.selected ? ' is-selected' : ''}`);
        task.type = 'button';
        task.setAttribute('aria-label', `${t.name}, ${longDate(t.start)} to ${longDate(t.finish)}`);
        if (!t.sum && !t.ms && t.pct > 0) {
          const prog = el('i');
          prog.style.width = `${Math.min(100, t.pct)}%`;
          task.appendChild(prog);
        }
        task.addEventListener('click', (e) => { e.stopPropagation(); open(t.id); });
        track.appendChild(task);
        barsById.set(t.id, task);
        row.append(name, track);
        rows.appendChild(row);
      });
    };

    const toggle = (id) => {
      if (state.closed.has(id)) state.closed.delete(id); else state.closed.add(id);
      close();
      buildRows(true);
      layout(false);
    };

    const setScale = (s) => {
      if (s === state.scale) return;
      const oldPx = pxFor(state.scale);
      const view = scroll.clientWidth - gridWidth();
      const center = (scroll.scrollLeft + view / 2) / oldPx;
      state.scale = s;
      scaleButtons.forEach((b) => b.setAttribute('aria-pressed', String(b.dataset.scale === s)));
      close();
      const px = layout(true);
      scroll.scrollLeft = Math.max(0, center * px - view / 2);
    };

    const showDay = (d, smooth) => {
      const px = pxFor(state.scale);
      const view = scroll.clientWidth - gridWidth();
      scroll.scrollTo({ left: Math.max(0, d * px - view / 3), behavior: smooth && !reduce ? 'smooth' : 'instant' });
    };

    const predText = (t) => t.pred.map(([pid, type, lag]) => {
      const p = byId.get(pid);
      const l = lag ? ` ${lag > 0 ? '+' : ''}${lag}d` : '';
      return `${p.wbs} ${p.name}${NAMES[type]}${l}`;
    });

    const fill = (t) => {
      card.textContent = '';
      const top = el('div', 'lv-card__head');
      top.appendChild(el('span', 'lv-card__wbs', t.wbs));
      const title = el('p', 'lv-card__name', t.name);
      if (t.crit && state.crit) title.appendChild(el('span', 'lv-card__crit', 'Critical'));
      top.appendChild(title);
      const x = el('button', 'lv-card__close', '×');
      x.type = 'button';
      x.setAttribute('aria-label', 'Close task details');
      x.addEventListener('click', close);
      top.appendChild(x);
      card.appendChild(top);
      const dl = el('dl');
      const add = (k, v) => { dl.append(el('dt', null, k)); const dd = el('dd'); if (typeof v === 'string') dd.textContent = v; else dd.appendChild(v); dl.append(dd); };
      add('Start', longDate(t.start));
      add('Finish', longDate(t.finish));
      add('Duration', t.ms ? 'Milestone' : t.dur);
      const pct = el('span', 'lv-card__pct');
      const track = el('span');
      const fillBar = el('i');
      fillBar.style.width = `${t.pct}%`;
      track.appendChild(fillBar);
      pct.append(document.createTextNode(`${t.pct}%`), track);
      add('Complete', pct);
      const preds = predText(t);
      add('Predecessors', preds.length ? preds.join(', ') : 'None');
      add('Resources', t.res || 'None assigned');
      card.appendChild(dl);
      if (t.note) card.appendChild(el('p', 'lv-card__note', t.note));
    };

    const position = (id) => {
      const anchor = barsById.get(id);
      if (!anchor) return;
      const hr = host.getBoundingClientRect();
      const ar = anchor.getBoundingClientRect();
      const w = card.offsetWidth;
      const h = card.offsetHeight;
      const left = Math.min(Math.max(12, ar.left - hr.left + ar.width / 2 - w / 2), hr.width - w - 12);
      let top = ar.bottom - hr.top + 12;
      const above = top + h > hr.height - 8;
      if (above) top = Math.max(8, ar.top - hr.top - h - 12);
      card.classList.toggle('is-above', above);
      card.style.left = `${left}px`;
      card.style.top = `${top}px`;
    };

    const open = (id) => {
      const t = byId.get(id);
      state.selected = id;
      rows.querySelectorAll('.is-selected').forEach((n) => n.classList.remove('is-selected'));
      const b = barsById.get(id);
      if (b) { b.classList.add('is-selected'); b.closest('.lv-row').classList.add('is-selected'); }
      const px = pxFor(state.scale);
      const view = scroll.clientWidth - gridWidth();
      const g = geometry(t, px);
      if (g.left < scroll.scrollLeft || g.left + 40 > scroll.scrollLeft + view) scroll.scrollLeft = Math.max(0, g.left - view / 3);
      fill(t);
      position(id);
      card.classList.add('is-open');
    };

    const close = () => {
      if (!card.classList.contains('is-open') && state.selected == null) return;
      card.classList.remove('is-open');
      state.selected = null;
      rows.querySelectorAll('.is-selected').forEach((n) => n.classList.remove('is-selected'));
    };

    seg.addEventListener('click', (e) => { const b = e.target.closest('button'); if (b) setScale(b.dataset.scale); });
    box.addEventListener('change', () => {
      state.crit = box.checked;
      host.classList.toggle('is-crit-on', state.crit);
      if (state.selected != null) fill(byId.get(state.selected));
    });
    scroll.addEventListener('scroll', () => { if (card.classList.contains('is-open')) position(state.selected); }, { passive: true });
    document.addEventListener('click', (e) => { if (!card.contains(e.target) && !e.target.closest('.ix-fact__try')) close(); });
    document.addEventListener('keydown', (e) => { if (e.key === 'Escape') close(); });

    let resizeTimer = 0;
    addEventListener('resize', () => {
      clearTimeout(resizeTimer);
      resizeTimer = setTimeout(() => { layout(false); if (card.classList.contains('is-open')) position(state.selected); }, 120);
    });

    const focusOn = (fact) => {
      state.focus = fact;
      if (fact) host.dataset.focus = fact; else delete host.dataset.focus;
      if (facts) facts.querySelectorAll('.ix-fact').forEach((li) => li.classList.toggle('is-active', li.dataset.fact === fact));
    };

    const act = (fact) => {
      if (fact === 'tree' && state.closed.has(8)) { state.closed.delete(8); buildRows(true); layout(false); }
      if (fact === 'critical' && !state.crit) { box.checked = true; box.dispatchEvent(new Event('change')); }
      if (fact === 'calendar') { if (state.scale === 'quarter' || state.scale === 'month') setScale('week'); showDay(dayOf(HOLIDAYS[0].day) - 10, true); }
      if (fact === 'detail') { showDay(0, false); requestAnimationFrame(() => open(4)); }
      if (fact !== 'detail') close();
    };

    if (facts) {
      facts.querySelectorAll('.ix-fact').forEach((li) => {
        const fact = li.dataset.fact;
        const btn = li.querySelector('.ix-fact__try');
        btn.setAttribute('aria-pressed', 'false');
        li.addEventListener('mouseenter', () => { if (fact !== 'detail') focusOn(fact); });
        li.addEventListener('mouseleave', () => focusOn(state.pinned));
        btn.addEventListener('click', () => {
          state.pinned = state.pinned === fact ? null : fact;
          facts.querySelectorAll('.ix-fact__try').forEach((b) => b.setAttribute('aria-pressed', String(b === btn && state.pinned === fact)));
          focusOn(state.pinned);
          if (state.pinned) act(fact); else close();
        });
      });
    }

    buildRows(false);
    layout(false);
  };

  shaderBg();
  live();
})();
