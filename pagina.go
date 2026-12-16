package main

// Página escura azul-marinho/rosa. Herói: cartão de frase com pronúncia
// escrita em destaque; flashcards que viram e quiz de significados.
const Pagina = `<!DOCTYPE html><html lang="pt-BR"><head><meta charset="utf-8">
<meta name="viewport" content="width=device-width,initial-scale=1">
<title>ARA 156 · Francês Essencial</title><style>
*{box-sizing:border-box}body{margin:0;font-family:system-ui,sans-serif;color:#fdf2f8;min-height:100vh;
background:radial-gradient(900px 520px at 88% -10%,#83184366,transparent),linear-gradient(160deg,#070a24,#0b1030 55%,#060818)}
header{max-width:1120px;margin:auto;padding:34px 22px 4px;display:flex;justify-content:space-between;gap:16px;flex-wrap:wrap}
h1{margin:0;font-size:clamp(30px,5vw,52px)}h1 span{color:#f472b6;text-shadow:0 0 24px #f472b688}
.sub{color:#f9a8d4;margin:6px 0}.pill{display:inline-block;padding:7px 14px;border:1px solid #f472b655;border-radius:999px;
background:#ffffff10;backdrop-filter:blur(10px);color:#fbcfe8;margin:0 6px 8px 0;cursor:pointer}
.pill.on{background:#db2777;color:#fff;box-shadow:0 0 18px #f472b666}
main{max-width:1120px;margin:auto;padding:14px 22px 44px;display:grid;grid-template-columns:1.25fr .75fr;gap:18px}
@media(max-width:840px){main{grid-template-columns:1fr}}
.card{background:linear-gradient(150deg,#ffffff14,#ffffff06);border:1px solid #f9a8d433;border-radius:24px;
padding:22px;backdrop-filter:blur(14px);box-shadow:0 18px 44px #0008}
.hero{min-height:320px;text-align:center;display:flex;flex-direction:column;justify-content:center;
background:linear-gradient(150deg,#1e1b4bcc,#83184355),#ffffff08}
.hero .fen{color:#f472b6;text-transform:uppercase;letter-spacing:.22em;font-size:12px}
.hero .fr{font-size:clamp(30px,5.2vw,52px);font-weight:800;line-height:1.1;margin:14px 0}
.hero .pr{font-size:clamp(22px,3.4vw,32px);color:#f472b6;font-weight:700}
.hero .pr:before{content:"/ "}.hero .pr:after{content:" /"}
.hero .pt{font-size:22px;min-height:30px;margin-top:12px}
.hero .dica{color:#f9a8d4;font-size:14px;min-height:20px}
button{background:#db2777;color:#fff;border:0;border-radius:999px;padding:11px 20px;font:inherit;cursor:pointer;box-shadow:0 0 16px #f472b655}
button.ghost{background:#ffffff14;border:1px solid #f9a8d455;box-shadow:none}
.stats{display:grid;grid-template-columns:repeat(3,1fr);gap:12px}.stat{text-align:center;padding:14px 6px}
.stat b{font-size:36px;color:#f472b6;display:block}.stat span{color:#f9a8d4;font-size:13px}
.linha{border-bottom:1px solid #f9a8d422;padding:10px 2px}.linha small{color:#f9a8d4;display:block}
.op{display:block;width:100%;text-align:left;margin:8px 0;background:#ffffff10;border:1px solid #f9a8d433;box-shadow:none}
.nota{color:#f9a8d4;font-size:13px}
</style></head><body>
<header><div><h1>Francês <span>Essencial</span></h1>
<p class="sub">ARA 156 · primeiras frases e pronúncia guiada · 127.0.0.1:1560</p>
<div id="cats"></div></div><div class="card stats" style="min-width:320px">
<div class="stat"><b>24</b><span>frases</span></div>
<div class="stat"><b>8</b><span>fenômenos</span></div>
<div class="stat"><b id="n-placar">–</b><span>no quiz</span></div></div></header>
<main><section><div class="card hero"><div class="fen" id="h-fen">flashcard</div>
<div class="fr" id="h-fr">…</div><div class="pr" id="h-pr"></div>
<div class="pt" id="h-pt"></div><div class="dica" id="h-dica"></div>
<p><button id="virar">Virar cartão</button> <button class="ghost" id="proxima">Próxima frase →</button></p></div>
<div class="card" style="margin-top:18px"><h2>Frases da categoria</h2><div id="lista"></div></div></section>
<aside><div class="card"><h2>Quiz de significados</h2>
<p class="nota">Leia a frase, use a pronúncia guiada e escolha o significado. Placar corrigido localmente.</p>
<div id="quiz"></div><p id="resultado"></p></div>
<div class="card" style="margin-top:18px"><h2>Os sons que importam</h2><div id="fenomenos"></div>
<p class="nota">Tudo offline: nada sai da máquina.</p></div></aside></main>
<script>
let dados=null,cat='todas',i=0,virado=false,respostas={};
const $=id=>document.getElementById(id);
const esc=s=>String(s).replace(/[&<>"]/g,c=>({'&':'&amp;','<':'&lt;','>':'&gt;','"':'&quot;'}[c]));
function filtradas(){return dados.frases.filter(f=>cat==='todas'||f.categoria===cat)}
function heroi(){const l=filtradas(),f=l[i%l.length];
$('h-fen').textContent=f.categoria+' · treina: '+f.fenomeno;
$('h-fr').textContent=f.frances;$('h-pr').textContent=f.pronuncia;
$('h-pt').textContent=virado?f.portugues:'';$('h-dica').textContent=virado?f.dica:'';
$('lista').innerHTML=l.map(x=>'<div class="linha"><b>'+esc(x.frances)+'</b> · /'+esc(x.pronuncia)+
'/<small>'+esc(x.portugues)+' · '+esc(x.fenomeno)+'</small></div>').join('')}
function quiz(){const p=dados.quiz[Object.keys(respostas).length];
if(!p){fetch('/api/quiz',{method:'POST',headers:{'content-type':'application/json'},
body:JSON.stringify({respostas:respostas})}).then(r=>r.json()).then(r=>{
$('n-placar').textContent=r.acertos+'/'+r.total;
$('resultado').innerHTML='<b>'+r.percentual+'%</b> · '+esc(r.nivel)+
'<br><span class="nota">Revisar ids: '+(r.revisar.join(', ')||'nenhum')+'</span>';
$('quiz').innerHTML='<button onclick="respostas={};quiz()">Jogar de novo</button>'});return}
$('quiz').innerHTML='<p><b>'+esc(p.frances)+'</b><br><span class="nota">/'+esc(p.pronuncia)+'/ · '+esc(p.fenomeno)+'</span></p>'+
p.opcoes.map(o=>'<button class="op" data-op="'+esc(o)+'">'+esc(o)+'</button>').join('');
document.querySelectorAll('.op').forEach(b=>b.onclick=()=>{respostas[p.id]=b.dataset.op;quiz()})}
fetch('/api/demo').then(r=>r.json()).then(d=>{dados=d;
$('cats').innerHTML=['todas'].concat(Object.keys(d.categorias)).map(c=>
'<span class="pill'+(c==='todas'?' on':'')+'" data-c="'+c+'">'+c+'</span>').join('');
document.querySelectorAll('.pill').forEach(p=>p.onclick=()=>{cat=p.dataset.c;i=0;virado=false;
document.querySelectorAll('.pill').forEach(x=>x.classList.toggle('on',x===p));heroi()});
$('fenomenos').innerHTML=Object.entries(d.fenomenos).sort((a,b)=>b[1]-a[1]).map(e=>
'<div class="linha"><b>'+esc(e[0])+'</b><small>'+e[1]+' frases treinam este som</small></div>').join('');
heroi();quiz()});
$('virar').onclick=()=>{virado=!virado;heroi()};
$('proxima').onclick=()=>{i++;virado=false;heroi()};
</script></body></html>`
