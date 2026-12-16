package main

// PaginaHTML: ateliê escuro premium — fita métrica no topo, cartões de
// tecido, seletor de reparo em pílulas, acento rosa/magenta neon.
func PaginaHTML() string {
	return `<!doctype html>
<html lang="pt-BR"><head><meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>ARA 180 · Costura Básica</title>
<style>
:root{--acc:#ff2e88;--bg:#0b0f1a;--card:rgba(255,255,255,.06);--line:rgba(255,255,255,.12);--txt:#f8fafc;--mut:#94a3b8}
*{box-sizing:border-box}body{margin:0;font-family:system-ui,sans-serif;background:radial-gradient(900px 500px at 85% -10%,rgba(255,46,136,.28),transparent),var(--bg);color:var(--txt)}
.fita{height:44px;background:linear-gradient(180deg,#ffd94d,#f5c542);color:#3c2d05;display:flex;align-items:flex-end;gap:0;overflow:hidden;font-size:11px;font-weight:700}
.fita span{flex:1;text-align:center;border-left:2px solid rgba(60,45,5,.55);height:18px;line-height:1}
.fita span:nth-child(5n+1){height:30px}
main{max-width:1080px;margin:0 auto;padding:28px 20px 60px}
h1{font-size:44px;margin:6px 0 4px}h1 b{color:var(--acc)}
.sub{color:var(--mut);font-size:18px;margin:0 0 22px}
.pills{display:flex;flex-wrap:wrap;gap:10px;margin:18px 0}
.pill{border:1px solid var(--line);background:var(--card);color:var(--txt);padding:10px 20px;border-radius:999px;cursor:pointer;font-size:16px;backdrop-filter:blur(8px)}
.pill.on{background:var(--acc);color:#16040d;font-weight:800;border-color:var(--acc);box-shadow:0 0 24px rgba(255,46,136,.55)}
.grade{display:grid;grid-template-columns:repeat(auto-fit,minmax(210px,1fr));gap:16px}
.tecido{border-radius:22px;padding:20px;border:1px solid var(--line);min-height:150px;position:relative;overflow:hidden}
.tecido::after{content:"";position:absolute;inset:0;background:repeating-linear-gradient(45deg,rgba(255,255,255,.05) 0 6px,transparent 6px 12px)}
.tecido h3{margin:0 0 6px;font-size:20px;position:relative;z-index:1}
.tecido p{margin:0;color:#e2e8f0;position:relative;z-index:1}
.jeans{background:linear-gradient(140deg,#1d3a6e,#12233f)}.algodao{background:linear-gradient(140deg,#3f3f46,#1c1c22)}
.malha{background:linear-gradient(140deg,#5b21b6,#2e1065)}.seda{background:linear-gradient(140deg,#9d174d,#500f2c)}
.linho{background:linear-gradient(140deg,#854d0e,#422006)}
.painel{margin-top:22px;background:var(--card);border:1px solid var(--line);border-radius:26px;padding:24px;backdrop-filter:blur(12px)}
label{display:block;color:var(--mut);font-size:14px;margin:12px 0 6px}
select,input{width:100%;padding:12px 14px;border-radius:14px;border:1px solid var(--line);background:#121a2e;color:var(--txt);font-size:16px}
.cols{display:grid;grid-template-columns:repeat(auto-fit,minmax(200px,1fr));gap:16px}
button.go{margin-top:20px;background:var(--acc);color:#16040d;border:0;padding:14px 30px;border-radius:999px;font-size:17px;font-weight:800;cursor:pointer;box-shadow:0 0 28px rgba(255,46,136,.5)}
.nums{display:grid;grid-template-columns:repeat(auto-fit,minmax(160px,1fr));gap:16px;margin:20px 0}
.num{background:rgba(255,255,255,.05);border:1px solid var(--line);border-radius:20px;padding:18px}
.num small{color:var(--acc);font-weight:800;letter-spacing:.08em;text-transform:uppercase}
.num strong{display:block;font-size:44px;margin-top:4px}
ol,ul{line-height:1.65}footer{color:#64748b;margin-top:34px}
</style></head><body>
<div class="fita" aria-hidden="true">` + fitaHTML() + `</div>
<main>
<h1>ARA 180 · <b>Costura Básica</b></h1>
<p class="sub">Pontos, ajustes e reparos em roupas — plano sob medida, sem sair da sua máquina.</p>
<div class="pills" id="pills" role="tablist"></div>
<div class="grade">
 <div class="tecido jeans"><h3>Jeans</h3><p>Agulha 100/16, paciência nas dobras.</p></div>
 <div class="tecido algodao"><h3>Algodão</h3><p>O tecido-escola de quem está começando.</p></div>
 <div class="tecido malha"><h3>Malha</h3><p>Ponta bola e ponto que acompanha o elastano.</p></div>
 <div class="tecido seda"><h3>Seda</h3><p>Microtex fina, alfinete só na margem.</p></div>
 <div class="tecido linho"><h3>Linho</h3><p>Acabe as bordas antes: ele desfia fácil.</p></div>
</div>
<section class="painel">
 <h2>Monte seu plano de reparo</h2>
 <div class="cols">
  <div><label for="tecido">Tecido</label><select id="tecido">
   <option value="jeans">Jeans</option><option value="algodao">Algodão</option>
   <option value="malha">Malha</option><option value="seda">Seda</option><option value="linho">Linho</option></select></div>
  <div><label for="medida">Medida a costurar (cm)</label><input id="medida" type="number" value="84" min="1" max="400"></div>
  <div><label for="exp">Experiência</label><select id="exp">
   <option value="iniciante">Iniciante</option><option value="intermediario">Intermediária</option>
   <option value="avancado">Avançada</option></select></div>
 </div>
 <button class="go" id="go">Planejar reparo</button>
 <div id="saida"></div>
</section>
<footer>127.0.0.1:1800 · local e privado · estimativas para aprender e planejar</footer>
</main>
<script>
const reparos=[["barra","Barra"],["botao","Botão"],["ziper","Zíper"],["remendo","Remendo"],["ajuste","Ajuste"]];
let atual="barra";
const pills=document.getElementById("pills");
reparos.forEach(([v,n])=>{const b=document.createElement("button");b.className="pill"+(v===atual?" on":"");
 b.textContent=n;b.onclick=()=>{atual=v;document.querySelectorAll(".pill").forEach(p=>p.classList.remove("on"));b.classList.add("on")};
 pills.appendChild(b)});
async function planejar(){
 const corpo={reparo:atual,tecido:document.getElementById("tecido").value,
  medida_cm:Number(document.getElementById("medida").value),experiencia:document.getElementById("exp").value};
 const r=await fetch("/api/planejar",{method:"POST",headers:{"Content-Type":"application/json"},body:JSON.stringify(corpo)});
 const d=await r.json();const s=document.getElementById("saida");
 if(!r.ok){s.innerHTML="<p>"+d.erro+"</p>";return}
 s.innerHTML='<div class="nums">'
  +'<div class="num"><small>Tempo</small><strong>'+d.tempo_min+' min</strong></div>'
  +'<div class="num"><small>Pontos</small><strong>'+d.pontos+'</strong></div>'
  +'<div class="num"><small>Linha</small><strong>'+d.linha_metros.toFixed(2).replace(".",",")+' m</strong></div>'
  +'<div class="num"><small>Dificuldade</small><strong style="font-size:26px">'+d.dificuldade+'</strong></div></div>'
  +"<p><b>"+d.nome+"</b> · "+d.ponto+" · "+d.agulha+"</p>"
  +"<h3>Materiais</h3><ul>"+d.materiais.map(m=>"<li>"+m+"</li>").join("")+"</ul>"
  +"<h3>Passo a passo</h3><ol>"+d.passos.map(p=>"<li>"+p+"</li>").join("")+"</ol>"
  +"<h3>Dicas</h3><ul>"+d.dicas.map(x=>"<li>"+x+"</li>").join("")+"</ul>";
}
document.getElementById("go").onclick=planejar;planejar();
</script></body></html>`
}

func fitaHTML() string {
	s := ""
	for i := 0; i < 40; i++ {
		if i%5 == 0 {
			s += "<span>" + itoa(i) + "</span>"
		} else {
			s += "<span></span>"
		}
	}
	return s
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	d := ""
	for n > 0 {
		d = string(rune('0'+n%10)) + d
		n /= 10
	}
	return d
}
