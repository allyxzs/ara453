package main

// The interface is a spiral notebook page: metal rings down the left edge,
// blue ruled lines, the red margin, hand-written headings and status
// stickers stuck at slight angles. No CDN, no external font or image.
const indexHTML = `<!DOCTYPE html>
<html lang="pt-BR">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>ARA 453 · Caderno — cada decisão, na sua página</title>
<style>
  * { box-sizing: border-box; }
  body {
    margin: 0; padding: 28px 14px 44px;
    background: #7a5c3e;
    background-image:
      radial-gradient(ellipse at 20% 10%, rgba(255,235,200,.18), transparent 55%),
      repeating-linear-gradient(93deg, rgba(0,0,0,.06) 0 2px, transparent 2px 90px);
    font-family: Georgia, "Times New Roman", serif; color: #2b3245;
  }
  .caderno {
    position: relative; max-width: 880px; margin: 0 auto;
    background: #fdfcf4;
    background-image: repeating-linear-gradient(#fdfcf4 0 30px, #b9cfe8 30px 31px);
    border-radius: 4px 14px 14px 4px;
    box-shadow: 0 18px 40px rgba(0,0,0,.45), inset 0 0 60px rgba(180,160,110,.15);
    padding: 34px 42px 40px 104px;
  }
  /* red margin, double like school paper */
  .caderno::before {
    content: ""; position: absolute; top: 0; bottom: 0; left: 82px; width: 5px;
    border-left: 2px solid rgba(214,69,65,.65); border-right: 1px solid rgba(214,69,65,.4);
  }
  /* spiral rings */
  .argolas { position: absolute; left: 10px; top: 18px; bottom: 18px; width: 56px;
    display: flex; flex-direction: column; justify-content: space-between; }
  .argola { width: 52px; height: 20px; border: 4px solid #9aa3ad; border-left-color: #6e7780;
    border-radius: 50%; background: transparent; box-shadow: 1px 2px 3px rgba(0,0,0,.35);
    transform: rotate(-6deg); }
  .furo { position: absolute; left: 58px; width: 13px; height: 13px; border-radius: 50%;
    background: #7a5c3e; box-shadow: inset 0 1px 3px rgba(0,0,0,.6); }
  h1 { font-family: "Segoe Print", "Bradley Hand", "Comic Sans MS", cursive;
    font-size: 40px; margin: 0; color: #1e3a8a; transform: rotate(-1deg); }
  .slogan { font-family: "Segoe Print", "Bradley Hand", cursive; font-size: 19px;
    color: #b91c1c; margin: 2px 0 4px; transform: rotate(-.6deg); }
  .sub { font-size: 15px; line-height: 31px; margin: 0 0 6px; }
  h2 { font-family: "Segoe Print", "Bradley Hand", cursive; color: #1e3a8a;
    font-size: 24px; margin: 26px 0 4px; transform: rotate(-.5deg); }
  label { display: block; font-size: 13px; letter-spacing: .04em; color: #475069;
    text-transform: uppercase; margin-top: 10px; }
  input, textarea, select {
    width: 100%; font: inherit; font-size: 16px; color: #1e3a8a;
    background: rgba(255,255,255,.55); border: none; border-bottom: 2px dotted #8fa8c4;
    padding: 4px 6px; outline: none; border-radius: 3px 3px 0 0;
  }
  input:focus, textarea:focus, select:focus { border-bottom: 2px solid #b91c1c; background: #fff; }
  textarea { min-height: 56px; resize: vertical; line-height: 1.45; }
  .linha2 { display: grid; grid-template-columns: 1fr 1fr; gap: 18px; }
  button {
    font-family: "Segoe Print", "Bradley Hand", cursive; font-size: 17px; cursor: pointer;
    background: #fde68a; color: #713f12; border: 2px solid #d97706; border-radius: 8px;
    padding: 6px 18px; margin: 14px 10px 0 0; box-shadow: 2px 3px 0 rgba(0,0,0,.25);
    transform: rotate(-1deg);
  }
  button:hover { transform: rotate(0) translateY(-1px); }
  button.azul { background: #bfdbfe; border-color: #2563eb; color: #1e3a8a; transform: rotate(1deg); }
  .adesivos { display: flex; flex-wrap: wrap; gap: 12px; margin: 14px 0 2px; }
  .adesivo {
    font-family: "Segoe Print", "Bradley Hand", cursive; font-size: 15px;
    padding: 7px 14px; border-radius: 999px; border: 2px dashed rgba(255,255,255,.9);
    box-shadow: 0 3px 6px rgba(0,0,0,.3); color: #fff;
  }
  .adesivo b { font-size: 19px; }
  .a-aceita { background: #16a34a; transform: rotate(-2deg); }
  .a-proposta { background: #d97706; transform: rotate(1.6deg); }
  .a-substituida { background: #6b7280; transform: rotate(-1.2deg); }
  .a-rejeitada, .a-obsoleta { background: #7c3aed; transform: rotate(2deg); }
  .a-outro { background: #b91c1c; transform: rotate(-2.4deg); }
  .a-nota { background: #1e3a8a; transform: rotate(1deg); }
  .pagina { border-bottom: 1px dashed #b9cfe8; padding: 8px 0 6px; line-height: 1.5; }
  .pagina .num { font-family: "Segoe Print", cursive; color: #b91c1c; font-size: 18px; }
  .pagina .tit { font-weight: bold; font-size: 17px; }
  .pagina .arq { font-family: "Courier New", monospace; font-size: 12.5px; color: #5b6478; }
  .caneta { color: #b91c1c; font-family: "Segoe Print", "Bradley Hand", cursive; font-size: 15px; }
  .achado { margin: 5px 0 5px 18px; line-height: 1.5; font-size: 15.5px; }
  .grav-alta { color: #b91c1c; font-weight: bold; }
  .grav-media { color: #b45309; font-weight: bold; }
  .grav-baixa { color: #5b6478; font-weight: bold; }
  pre.previa {
    background: #fffdf0; border: 1px solid #d6cfa8; border-radius: 6px; padding: 14px 16px;
    font-family: "Courier New", monospace; font-size: 13.5px; line-height: 1.55;
    white-space: pre-wrap; word-break: break-word; max-height: 420px; overflow: auto;
  }
  .erro { color: #b91c1c; font-family: "Segoe Print", cursive; font-size: 17px; margin-top: 12px; }
  .rodape { margin-top: 30px; font-size: 13.5px; color: #5b6478; line-height: 1.6; }
  .estrela { color: #d97706; }
  @media (max-width: 640px) {
    .caderno { padding: 26px 18px 32px 74px; }
    .caderno::before { left: 58px; }
    .linha2 { grid-template-columns: 1fr; }
    h1 { font-size: 30px; }
  }
</style>
</head>
<body>
<main class="caderno">
  <div class="argolas" id="argolas" aria-hidden="true"></div>
  <h1>Caderno <span class="estrela">★</span> ARA 453</h1>
  <p class="slogan">cada decisão, na sua página</p>
  <p class="sub">Gerador e auditor de <b>ADRs</b> (registros de decisão arquitetural) que roda
  só nesta máquina: confere numeração, status e links de substituição das suas
  decisões em Markdown — e escreve a próxima página a partir do template.</p>

  <h2>1 · Conferir o caderno</h2>
  <label for="pasta">Pasta do projeto (com docs/adr/ dentro, ou a própria pasta de ADRs)</label>
  <input id="pasta" type="text" placeholder="/home/voce/projeto" autocomplete="off">
  <button id="btn-scan">conferir páginas</button>
  <button id="btn-demo" class="azul">ver o exemplo</button>
  <div id="resultado"></div>

  <h2>2 · Escrever a próxima página</h2>
  <label for="titulo">Título da decisão</label>
  <input id="titulo" type="text" placeholder="Usar fila de mensagens para e-mails" autocomplete="off">
  <label for="contexto">Contexto e problema</label>
  <textarea id="contexto" placeholder="Qual força motiva esta decisão?"></textarea>
  <label for="decisao">Decisão</label>
  <textarea id="decisao" placeholder="Decidimos ..."></textarea>
  <label for="consequencias">Consequências</label>
  <textarea id="consequencias" placeholder="- Positivas: ...&#10;- Custos aceitos: ..."></textarea>
  <div class="linha2">
    <div>
      <label for="status">Status</label>
      <select id="status">
        <option value="proposta">proposta</option>
        <option value="aceita">aceita</option>
        <option value="rascunho">rascunho</option>
      </select>
    </div>
    <div>
      <label for="substitui">Substitui o ADR nº (opcional)</label>
      <input id="substitui" type="number" min="1" placeholder="—">
    </div>
  </div>
  <button id="btn-gerar">gerar prévia da página</button>
  <button id="btn-baixar" class="azul" hidden>baixar o .md</button>
  <div id="previa"></div>

  <p class="rodape">100% local e privado: o servidor escuta só em 127.0.0.1:4530, nada sai
  desta máquina e a prévia <b>não escreve arquivo nenhum</b> — para gravar de verdade use
  <code>bin/ara453 novo "Título"</code> no terminal ou baixe o .md acima.
  A auditoria apenas lê os seus Markdown; nunca executa código do projeto.</p>
</main>
<script>
"use strict";
const $ = id => document.getElementById(id);
for (let i = 0; i < 12; i++) {
  const a = document.createElement("div"); a.className = "argola"; $("argolas").appendChild(a);
}
function esc(s) {
  return String(s == null ? "" : s).replace(/[&<>"']/g, c =>
    ({"&":"&amp;","<":"&lt;",">":"&gt;",'"':"&quot;","'":"&#39;"}[c]));
}
let ultimoGerado = null;

function mostrarRelatorio(rep) {
  const cor = {aceita:"a-aceita", proposta:"a-proposta", substituida:"a-substituida",
    rejeitada:"a-rejeitada", obsoleta:"a-obsoleta"};
  let h = '<div class="adesivos">';
  h += '<span class="adesivo a-nota">nota <b>' + rep.nota + '</b>/100</span>';
  h += '<span class="adesivo a-nota" style="transform:rotate(-1.4deg)"><b>' + rep.total +
       '</b> páginas</span>';
  for (const sc of rep.por_status) {
    h += '<span class="adesivo ' + (cor[sc.status] || "a-outro") + '">' + esc(sc.status) +
         ' <b>' + sc.quantidade + '</b></span>';
  }
  h += '<span class="adesivo a-proposta" style="transform:rotate(2.2deg)">próxima: <b>' +
       String(rep.proximo_numero).padStart(4, "0") + '</b></span></div>';
  if (!rep.adrs.length) {
    h += '<p class="caneta">nenhuma página de ADR encontrada nessa pasta — ' +
         'procurei arquivos NNNN-*.md e pastas adr/decisions.</p>';
  }
  for (const a of rep.adrs) {
    h += '<div class="pagina"><span class="num">' + String(a.numero).padStart(4, "0") +
      '</span> <span class="tit">' + esc(a.titulo || "(sem título)") + '</span> ' +
      '<span class="caneta">[' + esc(a.status || "sem status") + ']</span><br>' +
      '<span class="arq">' + esc(a.arquivo) + (a.data ? " · " + esc(a.data) : "") + '</span>';
    if (a.substituida_por.length) h += ' <span class="caneta">→ substituída por ' +
      a.substituida_por.map(n => String(n).padStart(4, "0")).join(", ") + '</span>';
    if (a.substitui.length) h += ' <span class="caneta">→ substitui ' +
      a.substitui.map(n => String(n).padStart(4, "0")).join(", ") + '</span>';
    h += '</div>';
  }
  h += '<h2>anotações da professora (' + rep.achados.length + ')</h2>';
  if (!rep.achados.length) h += '<p class="caneta">caderno impecável, sem uma rasura ★</p>';
  for (const is of rep.achados) {
    h += '<p class="achado"><span class="grav-' + esc(is.gravidade) + '">[' +
      esc(is.gravidade) + ']</span> ' + esc(is.mensagem) +
      (is.arquivo ? ' <span class="arq">(' + esc(is.arquivo) + ')</span>' : '') + '</p>';
  }
  $("resultado").innerHTML = h;
}

async function chamar(url, opts, alvo) {
  try {
    const r = await fetch(url, opts);
    const dados = await r.json();
    if (!r.ok) throw new Error(dados.erro || ("HTTP " + r.status));
    return dados;
  } catch (e) {
    $(alvo).innerHTML = '<p class="erro">ops: ' + esc(e.message) + '</p>';
    return null;
  }
}

$("btn-demo").onclick = async () => {
  const rep = await chamar("/api/demo", {}, "resultado");
  if (rep) mostrarRelatorio(rep);
};
$("btn-scan").onclick = async () => {
  const pasta = $("pasta").value.trim();
  if (!pasta) { $("resultado").innerHTML =
    '<p class="erro">escreva o caminho da pasta primeiro</p>'; return; }
  const rep = await chamar("/api/scan", {
    method: "POST", headers: {"Content-Type": "application/json"},
    body: JSON.stringify({pasta})
  }, "resultado");
  if (rep) mostrarRelatorio(rep);
};
$("btn-gerar").onclick = async () => {
  const sub = parseInt($("substitui").value, 10);
  const dados = await chamar("/api/gerar", {
    method: "POST", headers: {"Content-Type": "application/json"},
    body: JSON.stringify({
      pasta: $("pasta").value.trim(), titulo: $("titulo").value,
      contexto: $("contexto").value, decisao: $("decisao").value,
      consequencias: $("consequencias").value, status: $("status").value,
      substitui: isNaN(sub) ? 0 : sub
    })
  }, "previa");
  if (!dados) { $("btn-baixar").hidden = true; return; }
  ultimoGerado = dados;
  $("previa").innerHTML = '<p class="caneta">página ' +
    String(dados.numero).padStart(4, "0") + ' · ' + esc(dados.arquivo) +
    ' — ' + esc(dados.aviso) + '</p><pre class="previa">' + esc(dados.conteudo) + '</pre>';
  $("btn-baixar").hidden = false;
};
$("btn-baixar").onclick = () => {
  if (!ultimoGerado) return;
  const blob = new Blob([ultimoGerado.conteudo], {type: "text/markdown"});
  const a = document.createElement("a");
  a.href = URL.createObjectURL(blob);
  a.download = ultimoGerado.arquivo;
  a.click();
  URL.revokeObjectURL(a.href);
};
$("btn-demo").click();
</script>
</body>
</html>
`
