package main

// paginaHTML é a balança de laboratório: travessão de latão que inclina
// conforme a diferença B−A, pratos suspensos e pesos de confiança.
const paginaHTML = `<!DOCTYPE html>
<html lang="pt-BR"><head><meta charset="utf-8">
<meta name="viewport" content="width=device-width,initial-scale=1">
<title>ARA 727 Experimentos — balança A/B</title>
<style>
*{box-sizing:border-box}body{margin:0;font-family:Georgia,'Times New Roman',serif;
background:linear-gradient(#2b2118,#171008);color:#f0e2c4;min-height:100vh}
.bancada{max-width:980px;margin:0 auto;padding:26px 18px 40px}
h1{font-size:30px;margin:0;letter-spacing:.5px}h1 small{display:block;font-size:15px;color:#c9a86a;font-style:italic;margin-top:4px}
.balanca{position:relative;height:340px;margin-top:10px}
.coluna{position:absolute;left:50%;top:60px;width:16px;height:230px;margin-left:-8px;
background:linear-gradient(90deg,#6e5320,#d9b45c,#6e5320);border-radius:6px}
.base{position:absolute;left:50%;bottom:18px;width:300px;height:26px;margin-left:-150px;
background:linear-gradient(#5a3d1e,#33220f);border-radius:6px;box-shadow:0 8px 18px #000a}
.travessao{position:absolute;left:50%;top:66px;width:640px;height:10px;margin-left:-320px;
background:linear-gradient(#e8c877,#9a7a33);border-radius:5px;transform-origin:50% 50%;
transition:transform .9s cubic-bezier(.3,1.4,.5,1)}
.pivo{position:absolute;left:50%;top:48px;width:34px;height:34px;margin-left:-17px;border-radius:50%;
background:radial-gradient(circle at 35% 30%,#ffe9a8,#a87f2e 70%);border:2px solid #5a4517;z-index:2}
.fio{position:absolute;top:76px;width:2px;height:120px;background:#c9a86a;transition:transform .9s}
.prato{position:absolute;top:196px;width:210px;height:34px;border-radius:50%;
background:radial-gradient(ellipse at 50% 30%,#f2d488,#8a6d2e 75%);box-shadow:0 10px 16px #0009;
display:flex;align-items:center;justify-content:center;color:#33270c;font-weight:bold;font-size:19px;
transition:transform .9s}
#pratoA{left:calc(50% - 425px)}#pratoB{left:calc(50% + 215px)}
#fioA{left:calc(50% - 320px)}#fioB{left:calc(50% + 318px)}
.etiqueta{position:absolute;top:238px;width:210px;text-align:center;color:#d8c491;font-size:14px}
#etA{left:calc(50% - 425px)}#etB{left:calc(50% + 215px)}
.paineis{display:grid;grid-template-columns:1fr 1fr;gap:18px;margin-top:6px}
@media(max-width:720px){.paineis{grid-template-columns:1fr}.travessao{width:92vw;margin-left:-46vw}}
.caderno{background:#f6ecd2;color:#3a2c14;border-radius:4px;padding:18px 20px;
box-shadow:0 10px 24px #000a;background-image:repeating-linear-gradient(#0000 0 27px,#b89b5e33 27px 28px)}
.caderno h2{margin:0 0 10px;font-size:19px;border-bottom:2px solid #8a6d3b;padding-bottom:6px}
label{display:block;font-size:13px;margin:8px 0 2px;color:#5a4a28}
input{width:100%;padding:7px 9px;font:inherit;font-size:16px;background:#fffdf4;
border:1px solid #b89b5e;border-radius:3px;color:#3a2c14}
button{margin-top:14px;width:100%;padding:11px;font:inherit;font-size:17px;cursor:pointer;
background:linear-gradient(#8a6d2e,#6e5320);color:#ffeec2;border:1px solid #4a380f;border-radius:4px}
button:hover{filter:brightness(1.12)}
#resultado{font-size:15.5px;line-height:1.55;white-space:pre-wrap}
.peso{display:inline-block;background:radial-gradient(circle at 35% 30%,#ffe9a8,#a87f2e);
color:#33270c;border-radius:50%;width:52px;height:52px;line-height:52px;text-align:center;
font-size:12px;font-weight:bold;margin:4px;border:1px solid #5a4517}
footer{color:#9a865e;font-size:13px;text-align:center;margin-top:22px}
</style></head><body><div class="bancada">
<h1>ARA 727 · Experimentos<small>balança de laboratório — estatística honesta para testes A/B, tudo local</small></h1>
<div class="balanca">
 <div class="coluna"></div><div class="base"></div>
 <div class="travessao" id="travessao"></div><div class="pivo"></div>
 <div class="fio" id="fioA"></div><div class="fio" id="fioB"></div>
 <div class="prato" id="pratoA">A · —</div><div class="prato" id="pratoB">B · —</div>
 <div class="etiqueta" id="etA">controle</div><div class="etiqueta" id="etB">tratamento</div>
</div>
<div class="paineis">
 <section class="caderno"><h2>Caderno de pesagem</h2>
  <label>Visitas A</label><input id="va" type="number" value="12000">
  <label>Conversões A</label><input id="ca" type="number" value="612">
  <label>Visitas B</label><input id="vb" type="number" value="11980">
  <label>Conversões B</label><input id="cb" type="number" value="684">
  <button id="pesar">Pesar na balança</button>
  <div style="margin-top:12px"><span class="peso">IC95</span><span class="peso">z</span><span class="peso">p</span><span class="peso">SRM</span></div>
 </section>
 <section class="caderno"><h2>Leitura da balança</h2><div id="resultado">Carregando a demo…</div></section>
</div>
<footer>Local e privado · 127.0.0.1:7270 · nenhum dado sai desta máquina</footer>
</div>
<script>
const $=id=>document.getElementById(id);
const pct=x=>(x*100).toFixed(2).replace('.',',')+'%';
function mostrar(r){
  const ang=Math.max(-9,Math.min(9,-r.diferenca*900));
  $('travessao').style.transform='rotate('+ang+'deg)';
  const dy=Math.sin(ang*Math.PI/180)*320;
  $('pratoA').style.transform='translateY('+(-dy)+'px)';
  $('pratoB').style.transform='translateY('+dy+'px)';
  $('pratoA').textContent='A · '+pct(r.taxa_a);
  $('pratoB').textContent='B · '+pct(r.taxa_b);
  $('etA').textContent=r.a.conversoes+'/'+r.a.visitas+' · IC95 '+pct(r.wilson_a_inf)+'–'+pct(r.wilson_a_sup);
  $('etB').textContent=r.b.conversoes+'/'+r.b.visitas+' · IC95 '+pct(r.wilson_b_inf)+'–'+pct(r.wilson_b_sup);
  $('resultado').textContent=
   'Diferença B−A: '+(r.diferenca*100>=0?'+':'')+(r.diferenca*100).toFixed(2).replace('.',',')+' p.p. ('+(r.diferenca_rel*100>=0?'+':'')+(r.diferenca_rel*100).toFixed(1).replace('.',',')+'% relativo)\n'+
   'IC95 da diferença: ['+(r.ic_diferenca_inf*100).toFixed(2).replace('.',',')+', '+(r.ic_diferenca_sup*100).toFixed(2).replace('.',',')+'] p.p.\n'+
   'z = '+r.z.toFixed(3)+' · qui-quadrado = '+r.qui_quadrado.toFixed(3)+' · p = '+r.p_valor.toFixed(4)+'\n'+
   'SRM: qui-quadrado = '+r.srm_qui_quadrado.toFixed(4)+' · p = '+r.srm_p_valor.toFixed(4)+'\n\n'+
   r.veredito+'\n\n'+r.avisos.map(a=>'aviso: '+a).join('\n');
}
async function pesar(){
  const corpo={a_visitas:+$('va').value,a_conversoes:+$('ca').value,
               b_visitas:+$('vb').value,b_conversoes:+$('cb').value,esperado_a:0.5};
  const resp=await fetch('/api/analisar',{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify(corpo)});
  const dados=await resp.json();
  if(!resp.ok){$('resultado').textContent='Erro: '+(dados.erro||resp.status);return;}
  mostrar(dados);
}
$('pesar').addEventListener('click',pesar);
fetch('/api/demo').then(r=>r.json()).then(mostrar);
</script></body></html>`
