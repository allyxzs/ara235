package main

// Página do ARA 235: azul-noite com laranja neon, quadro de tarefas
// em três colunas e checklist de materiais.
const pagina = `<!doctype html>
<html lang="pt-BR"><head><meta charset="utf-8">
<meta name="viewport" content="width=device-width,initial-scale=1">
<title>ARA 235 · Mutirões Organizados</title>
<style>
:root{--fundo:#070d1f;--vidro:rgba(23,37,84,.5);--borda:rgba(255,122,26,.3);
--texto:#eef2ff;--suave:#a5b4e8;--laranja:#ff7a1a;--amarelo:#ffd166}
*{box-sizing:border-box}body{margin:0;font-family:system-ui,sans-serif;color:var(--texto);
background:radial-gradient(900px 520px at 88% -10%,#1d3a8a,transparent),
radial-gradient(700px 420px at 0 110%,#7c2d12,transparent),var(--fundo)}
header{display:flex;justify-content:space-between;align-items:center;padding:22px 34px}
.marca{font-weight:800}.marca b{color:var(--laranja)}
nav{display:flex;gap:8px}nav span{padding:7px 16px;border:1px solid var(--borda);
border-radius:999px;color:var(--suave);font-size:14px}
nav span.ativo{background:var(--laranja);color:#2a1200;font-weight:800}
main{max-width:1180px;margin:0 auto;padding:8px 34px 48px}
.cartao{background:var(--vidro);border:1px solid var(--borda);border-radius:26px;
padding:26px;backdrop-filter:blur(10px);box-shadow:0 18px 50px rgba(0,0,0,.5)}
.topo{display:flex;gap:22px}.topo .cartao:first-child{flex:1}
.numero{font-size:88px;font-weight:800;line-height:1;color:var(--laranja);
text-shadow:0 0 34px rgba(255,122,26,.45)}
.rotulo{text-transform:uppercase;letter-spacing:.18em;font-size:12px;color:var(--suave)}
.barra{height:14px;border-radius:99px;background:rgba(255,255,255,.08);overflow:hidden;margin-top:16px}
.barra i{display:block;height:100%;border-radius:99px;
background:linear-gradient(90deg,var(--laranja),var(--amarelo))}
.quadro{display:grid;grid-template-columns:repeat(auto-fit,minmax(300px,1fr));gap:18px;margin-top:16px}
.coluna h3{margin:0 0 14px;font-size:17px;letter-spacing:.06em}
.coluna h3 span{color:var(--laranja)}
.tarefa{background:rgba(255,255,255,.05);border:1px solid rgba(165,180,232,.22);
border-radius:18px;padding:16px;margin-bottom:12px}
.tarefa b{font-size:17px}.papel{color:var(--amarelo);font-size:13px;font-weight:700;
text-transform:uppercase;letter-spacing:.1em}
.meta{color:var(--suave);font-size:14px;margin-top:6px}
.falta{color:var(--laranja);font-weight:700}
.check{display:flex;align-items:center;gap:14px;padding:13px 0;
border-bottom:1px dashed rgba(238,242,255,.14)}
.caixa{width:26px;height:26px;border-radius:8px;border:2px solid var(--laranja);
display:flex;align-items:center;justify-content:center;color:#2a1200;font-weight:900;flex:none}
.caixa.feito{background:var(--amarelo);border-color:var(--amarelo)}
.check .qtd{margin-left:auto;font-weight:800;color:var(--amarelo)}
h2{margin:34px 0 6px;font-size:26px}.nota{color:var(--suave);font-size:14px}
textarea{width:100%;min-height:130px;background:rgba(0,0,0,.35);color:var(--texto);
border:1px solid var(--borda);border-radius:16px;padding:14px;font-family:monospace}
button{background:var(--laranja);color:#2a1200;border:0;border-radius:999px;
padding:12px 26px;font-weight:800;cursor:pointer;margin-top:12px}
@media(max-width:760px){.topo{flex-direction:column}.numero{font-size:62px}}
</style></head><body>
<header><div class="marca">ARA <b>235</b> · Mutirões Organizados</div>
<nav><span class="ativo">Quadro de tarefas</span><span>Materiais</span><span>Voluntários</span></nav></header>
<main>
<section class="topo">
<div class="cartao"><div class="rotulo" id="mutirao">Mutirão</div>
<div class="numero" id="prontidao">–%</div>
<div class="barra"><i id="barra" style="width:0%"></i></div>
<p class="nota" id="resumo">Carregando a simulação local…</p></div>
<div class="cartao"><div class="rotulo">Papéis sem responsável</div>
<div class="numero" id="semresp" style="color:var(--amarelo)">–</div>
<p class="nota" id="alertas"></p></div>
</section>
<h2>Quadro de tarefas</h2><section class="quadro" id="quadro"></section>
<h2>Materiais — checklist</h2>
<section class="cartao" id="materiais"></section>
<h2>Planejar o seu mutirão</h2>
<section class="cartao"><p class="nota">Cole o JSON do mutirão (tarefas com
papéis e voluntários, materiais com necessário/conseguido). Tudo é
calculado aqui, em 127.0.0.1.</p>
<textarea id="entrada" spellcheck="false"></textarea>
<button onclick="planejar()">Montar quadro e checklist</button>
<pre id="saida" class="nota"></pre></section>
</main>
<script>
const colunas=[['pendente','Pendentes'],['em_andamento','Em andamento'],['concluida','Concluídas']];
function render(r){
 document.getElementById('mutirao').textContent=r.mutirao+' · prontidão';
 document.getElementById('prontidao').textContent=r.prontidao_pct+'%';
 document.getElementById('barra').style.width=r.prontidao_pct+'%';
 document.getElementById('semresp').textContent=r.papeis_sem_responsavel.length;
 document.getElementById('resumo').textContent='referência '+r.data_referencia+
  ' · carga: '+r.carga_voluntarios.map(c=>c.voluntario+' ('+c.tarefas+')').join(', ');
 document.getElementById('alertas').textContent=r.alertas.join(' ');
 document.getElementById('quadro').innerHTML=colunas.map(([chave,nome])=>
  '<div class="cartao coluna"><h3>'+nome+' <span>'+r.quadro[chave].length+'</span></h3>'+
  r.quadro[chave].map(t=>'<div class="tarefa"><div class="papel">'+t.papel+'</div><b>'+
   t.titulo+'</b><div class="meta">'+(t.responsavel||'sem responsável')+' · '+
   t.voluntarios.length+' voluntário(s)'+
   (t.faltam_voluntarios?' · <span class="falta">faltam '+t.faltam_voluntarios+'</span>':'')+
   '</div></div>').join('')+'</div>').join('');
 document.getElementById('materiais').innerHTML=r.materiais.map(m=>
  '<div class="check"><span class="caixa'+(m.completo?' feito':'')+'">'+
  (m.completo?'✓':'')+'</span><span>'+m.item+
  (m.responsavel?' <span class="nota">· com '+m.responsavel+'</span>':'')+
  '</span><span class="qtd">'+m.conseguido+'/'+m.necessario+'</span></div>').join('');
}
fetch('/api/demo').then(r=>r.json()).then(render);
async function planejar(){
 const saida=document.getElementById('saida');
 try{
  const corpo=JSON.parse(document.getElementById('entrada').value);
  const resp=await fetch('/api/planejar',{method:'POST',
   headers:{'content-type':'application/json'},body:JSON.stringify(corpo)});
  const dados=await resp.json();
  if(!resp.ok) throw new Error(dados.erro||'erro');
  render(dados); saida.textContent='Quadro e checklist atualizados acima.';
 }catch(e){ saida.textContent='Não deu: '+e.message; }
}
</script></body></html>
`
