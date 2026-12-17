package main

const pagina = `<!doctype html>
<html lang="en"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1">
<title>ARA 1152 — Senior Diary</title><style>body{margin:0;font-family:system-ui,sans-serif;background:radial-gradient(900px 500px at 80% -10%,#fbbf2433,transparent),#201607;color:#f5f7fa}main{max-width:980px;margin:auto;padding:28px 18px 48px}header{display:flex;flex-wrap:wrap;gap:14px;justify-content:space-between;align-items:start}h1{font-size:clamp(34px,6vw,58px);margin:6px 0}.sub{color:#c9d2e0;max-width:620px}.lang{display:flex;gap:6px;flex-wrap:wrap}.lang button,.pill{border:1px solid #ffffff33;background:#ffffff14;color:#fff;border-radius:999px;padding:8px 14px;cursor:pointer;backdrop-filter:blur(8px)}.lang button.on{background:#fbbf24;color:#111;font-weight:700}.card{background:#ffffff12;border:1px solid #ffffff24;border-radius:22px;padding:18px;backdrop-filter:blur(10px);box-shadow:0 18px 40px #0006}.big{font-size:64px;font-weight:800;color:#fbbf24;line-height:1}.btn{background:linear-gradient(135deg,#fbbf24,#d97706);border:0;color:#111;font-weight:800;border-radius:999px;padding:12px 20px;cursor:pointer;margin:14px 8px 14px 0}pre{white-space:pre-wrap;word-break:break-word;background:#0008;border-radius:16px;padding:16px;overflow:auto}.note{color:#c9d2e0}.warn{border-left:4px solid #fbbf24;padding:10px 14px;background:#ffffff10;border-radius:12px}.hero{display:block}.ring{display:none}.grid{display:grid;grid-template-columns:repeat(auto-fit,minmax(150px,1fr));gap:0}.card{border-radius:0;border-left:4px solid #fbbf24}.card:first-child{border-radius:22px 0 0 22px}.card:last-child{border-radius:0 22px 22px 0}.big{font-size:72px}</style></head>
<body><main>
<header><div><span class="pill">ARA 1152 · 127.0.0.1:11520</span><h1 data-i="title"></h1><p class="sub" data-i="subtitle"></p></div>
<nav class="lang" aria-label="Language"><button data-lang="en">EN</button><button data-lang="pt">PT</button><button data-lang="es">ES</button></nav></header>
<section class="hero"><div class="ring" id="ring" style="--p:0"><b id="ringv">–</b></div>
<div><div class="note" data-i="score"></div><div class="big" id="score">–</div>
<button class="btn" id="demo" data-i="demo"></button><button class="btn" id="run" data-i="run"></button></div></section>
<h2 data-i="items"></h2><section class="grid" id="items"></section>
<h2 data-i="result"></h2><pre id="out"></pre>
<p class="warn" data-i="disclaimer"></p><p class="note" data-i="privacy"></p><footer class="note" data-i="footer"></footer>
</main><script>
const I18N={"en": {"title": "Senior Diary", "subtitle": "A gentle daily diary of mood, sleep, appetite and pain — trends you can show the family.", "demo": "Load demo", "run": "Run example", "score": "Score", "result": "Result", "items": "Details", "privacy": "Local and private: runs only on 127.0.0.1, no cloud, no telemetry.", "disclaimer": "Honest limit: this tool organizes information only and does not replace a health professional. For symptoms, medication or emergencies, seek qualified care.", "language": "Language", "loading": "Loading…", "error": "Could not load. Is the local server running?", "footer": "ARA 1152 · port 11520 · offline"}, "pt": {"title": "Diário de Idosos", "subtitle": "Um diário gentil de humor, sono, apetite e dor — tendências para mostrar à família.", "demo": "Carregar demo", "run": "Executar exemplo", "score": "Pontuação", "result": "Resultado", "items": "Detalhes", "privacy": "Local e privado: roda só em 127.0.0.1, sem nuvem, sem telemetria.", "disclaimer": "Limite honesto: esta ferramenta só organiza informações e não substitui um profissional de saúde. Para sintomas, remédios ou emergências, procure atendimento qualificado.", "language": "Idioma", "loading": "Carregando…", "error": "Não foi possível carregar. O servidor local está rodando?", "footer": "ARA 1152 · porta 11520 · offline"}, "es": {"title": "Diario de Mayores", "subtitle": "Un diario amable de ánimo, sueño, apetito y dolor — tendencias para mostrar a la familia.", "demo": "Cargar demo", "run": "Ejecutar ejemplo", "score": "Puntuación", "result": "Resultado", "items": "Detalles", "privacy": "Local y privado: funciona solo en 127.0.0.1, sin nube, sin telemetría.", "disclaimer": "Límite honesto: esta herramienta solo organiza información y no sustituye a un profesional de salud. Para síntomas, medicamentos o emergencias, busque atención cualificada.", "language": "Idioma", "loading": "Cargando…", "error": "No se pudo cargar. ¿Está en marcha el servidor local?", "footer": "ARA 1152 · puerto 11520 · sin conexión"}};
const EXAMPLE={"entries": [{"date": "2026-12-10", "mood": 3, "sleep": 6.5, "appetite": 3, "pain": 4}, {"date": "2026-12-11", "mood": 4, "sleep": 7, "appetite": 3, "pain": 3}, {"date": "2026-12-12", "mood": 4, "sleep": 6, "appetite": 4, "pain": 3}, {"date": "2026-12-13", "mood": 5, "sleep": 7.5, "appetite": 4, "pain": 2}, {"date": "2026-12-14", "mood": 5, "sleep": 7, "appetite": 4, "pain": 2}]};
let lang=localStorage.getItem("ara1152-lang")||"en"; if(!I18N[lang])lang="en";
function apply(){document.documentElement.lang=lang==="pt"?"pt-BR":lang;
 document.querySelectorAll("[data-i]").forEach(e=>e.textContent=I18N[lang][e.dataset.i]);
 document.querySelectorAll("[data-lang]").forEach(b=>b.classList.toggle("on",b.dataset.lang===lang));}
document.querySelectorAll("[data-lang]").forEach(b=>b.onclick=()=>{lang=b.dataset.lang;localStorage.setItem("ara1152-lang",lang);apply();});
function show(d){const s=(d.score!==undefined?d.score:(d.mood_avg!==undefined?Math.round(d.mood_avg*20):(d.today?100:(d.weekly?100:0))));
 document.getElementById("score").textContent=s;document.getElementById("ringv").textContent=s;
 document.getElementById("ring").style.setProperty("--p",s);
 document.getElementById("out").textContent=JSON.stringify(d,null,2);
 const items=d.items||Object.entries(d).filter(([k,v])=>typeof v!=="object").map(([k,v])=>({label:k,value:v}));
 document.getElementById("items").innerHTML=items.map(i=>'<article class="card"><div class="note">'+i.label+'</div><div class="big" style="font-size:38px">'+i.value+'</div><p class="note">'+(i.detail||"")+'</p></article>').join("");}
async function load(url,opt){document.getElementById("out").textContent=I18N[lang].loading;
 try{const r=await fetch(url,opt);show(await r.json());}catch(e){document.getElementById("out").textContent=I18N[lang].error;}}
document.getElementById("demo").onclick=()=>load("/api/demo");
document.getElementById("run").onclick=()=>load("/api/diary",{method:"POST",headers:{"Content-Type":"application/json"},body:JSON.stringify(EXAMPLE)});
apply();load("/api/demo");
</script></body></html>`
