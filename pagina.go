package main

const pageHTML = `<!doctype html>
<html lang="en"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1">
<title>ARA 1896 — Brazil Road Trip Atlas</title><style>
*{box-sizing:border-box}body{margin:0;font-family:system-ui,-apple-system,sans-serif;background:radial-gradient(900px 520px at 10% -10%,#14532d,transparent),radial-gradient(820px 520px at 112% 112%,#422006,transparent),#04140a;color:#f8fafc}
.wrap{max-width:1200px;margin:auto;padding:22px}header{display:flex;flex-wrap:wrap;gap:14px;align-items:center;justify-content:space-between}
.pill{display:inline-flex;flex-wrap:wrap;gap:6px;background:rgba(255,255,255,.08);border:1px solid rgba(255,255,255,.16);border-radius:999px;padding:6px;backdrop-filter:blur(12px)}
.pill button{border:0;border-radius:999px;padding:8px 16px;background:transparent;color:#e2e8f0;font-weight:700;cursor:pointer}
.pill button.on{background:linear-gradient(90deg,#4ade80,#facc15);color:#111827}
h1{font-size:clamp(30px,5vw,54px);margin:18px 0 4px;letter-spacing:-.02em}.sub{color:#cbd5e1;max-width:760px;line-height:1.55}
.panel{background:rgba(255,255,255,.07);border:1px solid rgba(255,255,255,.14);border-radius:28px;padding:22px;backdrop-filter:blur(14px);margin-top:18px;box-shadow:0 24px 60px rgba(0,0,0,.35)}
.stats{display:flex;flex-wrap:wrap;gap:14px;margin-top:18px}.stat{flex:1 1 160px;background:rgba(255,255,255,.07);border:1px solid rgba(255,255,255,.14);border-radius:24px;padding:16px 20px;backdrop-filter:blur(12px)}
.stat small{color:#4ade80;font-weight:800;text-transform:uppercase;letter-spacing:.08em;font-size:12px}.stat b{display:block;font-size:clamp(26px,4vw,40px);margin-top:4px}
.cards{display:grid;grid-template-columns:repeat(auto-fit,minmax(240px,1fr));gap:14px;margin-top:14px}
.carditem{border-radius:22px;padding:18px;background:rgba(255,255,255,.06);border:1px solid rgba(255,255,255,.13);cursor:pointer;transition:transform .15s,border-color .15s;color:#f8fafc;text-decoration:none;display:block}
.carditem:hover{transform:translateY(-3px);border-color:#4ade80}.carditem.sel{border-color:#4ade80;box-shadow:0 0 0 2px #4ade80 inset}
.carditem h3{margin:8px 0 4px;font-size:19px}.carditem p{margin:4px 0;color:#cbd5e1;line-height:1.5;font-size:14px}
.badge{display:inline-block;border-radius:999px;padding:4px 12px;font-size:12px;font-weight:800;background:linear-gradient(90deg,#4ade80,#facc15);color:#111827}
.big{font-size:30px;font-weight:800;color:#4ade80}
input[type=search]{width:100%;padding:14px 18px;border-radius:999px;border:1px solid rgba(255,255,255,.22);background:rgba(0,0,0,.35);color:#f8fafc;font-size:16px;margin-top:12px}
textarea{width:100%;min-height:130px;border-radius:18px;border:1px solid rgba(255,255,255,.2);background:rgba(0,0,0,.4);color:#f8fafc;padding:14px;font-family:ui-monospace,monospace}
.btn{border:0;border-radius:999px;padding:12px 24px;font-weight:800;background:linear-gradient(90deg,#4ade80,#facc15);color:#111827;cursor:pointer;margin-top:12px}
.note{color:#a8b6c8;font-size:14px;line-height:1.6;margin-top:16px}.detail{border-left:5px solid #4ade80;padding:6px 0 6px 18px;margin-top:14px;line-height:1.6;color:#e2e8f0}
.grid{display:grid;grid-template-columns:1fr;gap:18px}.hero{text-align:center}.cards{display:grid;grid-auto-flow:column;grid-auto-columns:minmax(250px,1fr);overflow-x:auto;padding-bottom:8px}@media(max-width:820px){.cards{grid-auto-flow:row;grid-auto-columns:auto}}
</style></head><body><div class="wrap">
<header><div class="pill"><strong style="padding:8px 10px">ARA 1896</strong></div>
<nav class="pill"><button data-lang="en">EN</button><button data-lang="pt">PT</button><button data-lang="es">ES</button></nav></header>
<h1 data-i18n="title"></h1><p class="sub" data-i18n="subtitle"></p>
<div class="stats" id="stats"></div>
<div class="grid">
<section class="panel hero"><h2 data-i18n="hero"></h2><svg viewBox="0 0 560 300" width="100%" style="max-width:560px" role="img" aria-label="green highway shield"><path d="M200 28 h160 v96 q0 66 -80 104 q-80 -38 -80 -104 z" fill="#166534" stroke="#f8fafc" stroke-width="5"/><rect x="200" y="28" width="160" height="44" fill="#4ade80"/><text x="280" y="60" text-anchor="middle" font-size="30" font-weight="800" fill="#052e16">BR</text><text x="280" y="148" text-anchor="middle" font-size="58" font-weight="800" fill="#f8fafc">101</text><text x="280" y="196" text-anchor="middle" font-size="17" fill="#bbf7d0">116 · 040 · 230 · 319</text><path d="M30 272 Q160 244 280 268 T530 262" stroke="#4ade80" stroke-width="7" fill="none" stroke-linecap="round"/><circle cx="90" cy="262" r="9" fill="#facc15"/><circle cx="280" cy="268" r="9" fill="#facc15"/><circle cx="470" cy="264" r="9" fill="#facc15"/></svg><div class="detail" id="detail"></div></section>
<section class="panel"><h2 data-i18n="items"></h2>
<input type="search" id="search"><div class="pill" id="pills" style="margin-top:12px"></div>
<p class="note" id="showing"></p><div class="cards" id="cards"></div></section>
</div>
<section class="panel"><h2 data-i18n="try"></h2><p class="note" data-i18n="tryhint"></p>
<textarea id="input"></textarea><br><button class="btn" id="run" data-i18n="run"></button><p id="msg" class="note"></p></section>
<p class="note" data-i18n="limits"></p></div>
<script>
const I18N={"en": {"all": "All", "search_ph": "Search…", "showing": "Showing", "detail": "Selected", "detail_hint": "Tap a card to pin its details here.", "try": "Try with your data", "run": "Run locally", "ok": "Updated locally.", "err": "Invalid JSON or values.", "title": "Brazil Road Trip Atlas", "subtitle": "Green highway shields across Brazil: distance, driving pace, fuel liters and cost per route, totals by region — planned locally, no live traffic.", "hero": "Highway shield", "items": "Routes in the atlas", "tryhint": "Paste JSON like the example ({\"fuel_price_brl\":6.0,\"km_per_liter\":12,\"routes\":[...]}) and compute locally.", "limits": "Honest limits: distances, days and fuel figures are planning estimates from the numbers you provide — no live traffic, road conditions, tolls or prices. Check official sources (DNIT/PRF) and current conditions before driving, and rest: pace bands here are not safety advice.", "stat_routes": "Routes", "stat_km": "Total km", "stat_fuel": "Fuel cost (R$)", "stat_longest": "Longest route", "badge_relaxed": "relaxed pace", "badge_balanced": "balanced pace", "badge_intense": "intense pace"}, "pt": {"all": "Todos", "search_ph": "Buscar…", "showing": "Mostrando", "detail": "Selecionado", "detail_hint": "Toque num cartão para fixar os detalhes aqui.", "try": "Teste com seus dados", "run": "Executar localmente", "ok": "Atualizado localmente.", "err": "JSON ou valores inválidos.", "title": "Atlas de Viagens Rodoviárias pelo Brasil", "subtitle": "Escudos verdes das rodovias do Brasil: distância, ritmo de direção, litros e custo de combustível por rota, totais por região — planejado localmente, sem trânsito ao vivo.", "hero": "Escudo da rodovia", "items": "Rotas no atlas", "tryhint": "Cole JSON como o exemplo ({\"fuel_price_brl\":6.0,\"km_per_liter\":12,\"routes\":[...]}) e calcule localmente.", "limits": "Limites honestos: distâncias, dias e combustível são estimativas de planejamento a partir dos números que você fornece — sem trânsito ao vivo, condições da via, pedágios ou preços. Confira fontes oficiais (DNIT/PRF) e as condições atuais antes de dirigir, e descanse: as faixas de ritmo aqui não são recomendação de segurança.", "stat_routes": "Rotas", "stat_km": "Km total", "stat_fuel": "Custo de combustível (R$)", "stat_longest": "Rota mais longa", "badge_relaxed": "ritmo tranquilo", "badge_balanced": "ritmo equilibrado", "badge_intense": "ritmo intenso"}, "es": {"all": "Todos", "search_ph": "Buscar…", "showing": "Mostrando", "detail": "Seleccionado", "detail_hint": "Toca una tarjeta para fijar aquí sus detalles.", "try": "Prueba con tus datos", "run": "Ejecutar localmente", "ok": "Actualizado localmente.", "err": "JSON o valores no válidos.", "title": "Atlas de Viajes por Carretera en Brasil", "subtitle": "Escudos verdes de las carreteras de Brasil: distancia, ritmo de conducción, litros y costo de combustible por ruta, totales por región — planificado localmente, sin tráfico en vivo.", "hero": "Escudo de la carretera", "items": "Rutas en el atlas", "tryhint": "Pega JSON como el ejemplo ({\"fuel_price_brl\":6.0,\"km_per_liter\":12,\"routes\":[...]}) y calcula localmente.", "limits": "Límites honestos: distancias, días y combustible son estimaciones de planificación desde los números que aportas — sin tráfico en vivo, estado de la vía, peajes ni precios. Revisa fuentes oficiales (DNIT/PRF) y las condiciones actuales antes de conducir, y descansa: las bandas de ritmo aquí no son consejo de seguridad.", "stat_routes": "Rutas", "stat_km": "Km total", "stat_fuel": "Costo de combustible (R$)", "stat_longest": "Ruta más larga", "badge_relaxed": "ritmo tranquilo", "badge_balanced": "ritmo equilibrado", "badge_intense": "ritmo intenso"}};
let lang=localStorage.getItem("ara1896-lang")||"en"; if(!I18N[lang])lang="en";
let data=null,sel=-1,filterBadge="",query="";
function t(k){return I18N[lang][k]||k;}
function badgeLabel(b){return I18N[lang]["badge_"+b]||b;}
function esc(s){return String(s).replace(/&/g,"&amp;").replace(/</g,"&lt;");}
function visible(){if(!data)return[];return data.cards.map(function(c,i){return[c,i];}).filter(function(p){
  const c=p[0]; if(filterBadge&&c.badge!==filterBadge)return false;
  if(query&&(c.title+" "+c.sub+" "+c.detail+" "+c.badge).toLowerCase().indexOf(query)<0)return false; return true;});}
function render(){if(!data)return;
 document.getElementById("stats").innerHTML=data.stats.map(function(s){
   return '<div class="stat"><small>'+esc(t(s.k))+'</small><b>'+esc(s.v)+'</b></div>';}).join("");
 const badges=[]; data.cards.forEach(function(c){if(badges.indexOf(c.badge)<0)badges.push(c.badge);});
 document.getElementById("pills").innerHTML='<button data-b="" class="'+(filterBadge===""?"on":"")+'">'+esc(t("all"))+'</button>'+
   badges.map(function(b){return '<button data-b="'+esc(b)+'" class="'+(filterBadge===b?"on":"")+'">'+esc(badgeLabel(b))+'</button>';}).join("");
 document.querySelectorAll("#pills button").forEach(function(b){b.onclick=function(){filterBadge=b.dataset.b;render();};});
 const vis=visible();
 document.getElementById("showing").textContent=t("showing")+" "+vis.length+" / "+data.cards.length;
 document.getElementById("cards").innerHTML=vis.map(function(p){const c=p[0],i=p[1];
   const inner='<span class="badge">'+esc(badgeLabel(c.badge))+'</span><h3>'+esc(c.title)+'</h3><p>'+esc(c.sub)+'</p><div class="big">'+esc(c.value)+'</div><p>'+esc(c.detail)+'</p>';
   return c.link?'<a class="carditem" href="'+esc(c.link)+'" target="_blank" rel="noreferrer">'+inner+'</a>'
                :'<div class="carditem'+(i===sel?" sel":"")+'" data-i="'+i+'">'+inner+'</div>';}).join("");
 document.querySelectorAll("[data-i]").forEach(function(e){e.onclick=function(){sel=+e.dataset.i;render();};});
 const d=document.getElementById("detail");
 if(sel>=0&&data.cards[sel]){const c=data.cards[sel];
   d.innerHTML="<strong>"+esc(t("detail"))+": "+esc(c.title)+"</strong><br>"+esc(c.sub)+" · "+esc(c.value)+"<br>"+esc(c.detail);}
 else d.textContent=t("detail_hint");}
function apply(){document.documentElement.lang=lang==="pt"?"pt-BR":lang;
 document.querySelectorAll("[data-i18n]").forEach(function(e){e.textContent=t(e.dataset.i18n);});
 document.getElementById("search").placeholder=t("search_ph");
 document.querySelectorAll("[data-lang]").forEach(function(b){b.classList.toggle("on",b.dataset.lang===lang);});
 render();}
document.querySelectorAll("[data-lang]").forEach(function(b){b.onclick=function(){lang=b.dataset.lang;localStorage.setItem("ara1896-lang",lang);apply();};});
let timer=null;
document.getElementById("search").addEventListener("input",function(e){query=e.target.value.trim().toLowerCase();
  render();});
document.getElementById("run").onclick=async function(){try{
  const r=await fetch("/api/atlas",{method:"POST",headers:{"Content-Type":"application/json"},body:document.getElementById("input").value});
  if(!r.ok)throw 0; const d=await r.json(); if(d.cards){data=d;sel=-1;filterBadge="";} render();
  document.getElementById("msg").textContent=t("ok")+(d.count!==undefined?" ("+d.count+")":"");}
 catch(e){document.getElementById("msg").textContent=t("err");}};
fetch("/api/demo").then(function(r){return r.json();}).then(function(d){data=d;apply();});
document.getElementById("input").value="{\n  \"fuel_price_brl\": 6.0,\n  \"km_per_liter\": 12,\n  \"routes\": [\n    {\n      \"name\": \"Litoral Nordestino\",\n      \"highway\": \"BR-101\",\n      \"from\": \"Recife\",\n      \"to\": \"Salvador\",\n      \"region\": \"Nordeste\",\n      \"km\": 840,\n      \"days\": 3,\n      \"highlights\": 6\n    },\n    {\n      \"name\": \"Planalto Central\",\n      \"highway\": \"BR-040\",\n      \"from\": \"Brasília\",\n      \"to\": \"Rio de Janeiro\",\n      \"region\": \"Centro-Oeste\",\n      \"km\": 1170,\n      \"days\": 3,\n      \"highlights\": 5\n    }\n  ]\n}";
apply();
</script></body></html>
`
