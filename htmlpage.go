package main

// Single-page UI served at "/". Light, restrained, product-grade design.
// Bilingual (中文 default / English toggle). Sections: Setup, Backup, Docs.
// NOTE: no backticks inside this raw string.
const htmlPage = `<!doctype html>
<html lang="zh">
<head>
<meta charset="utf-8" />
<meta name="viewport" content="width=device-width, initial-scale=1" />
<title>AI 网关切换器</title>
<style>
  :root{
    --bg:#f4f5f7; --panel:#ffffff; --ink:#16181d; --body:#41454e; --mut:#8a909c;
    --line:#e7e9ee; --line2:#eef0f3; --accent:#16181d; --accent-h:#33363d;
    --ok:#0f7a43; --ok-bg:#e9f6ef; --danger:#b23b3b; --chip:#f2f3f5;
    --shadow:0 1px 2px rgba(16,24,40,.04),0 4px 16px rgba(16,24,40,.05);
    --radius:14px;
  }
  *{box-sizing:border-box}
  html{scroll-behavior:smooth}
  body{margin:0;background:var(--bg);color:var(--body);
    font:14.5px/1.65 -apple-system,"Segoe UI","Microsoft YaHei",Roboto,Helvetica,Arial,sans-serif;
    -webkit-font-smoothing:antialiased}
  a{color:inherit}
  .mono{font-family:ui-monospace,"SF Mono",Consolas,Menlo,monospace}
  code{font-family:ui-monospace,"SF Mono",Consolas,monospace;background:var(--chip);
    border:1px solid var(--line);border-radius:6px;padding:1px 6px;font-size:.86em;color:#24262c}

  /* top bar */
  .topbar{position:sticky;top:0;z-index:20;background:rgba(255,255,255,.82);
    backdrop-filter:saturate(180%) blur(10px);border-bottom:1px solid var(--line)}
  .tb{max-width:1080px;margin:0 auto;display:flex;align-items:center;gap:22px;padding:13px 22px}
  .brand{display:flex;align-items:center;gap:10px;font-weight:650;color:var(--ink);letter-spacing:-.2px}
  .brand .dot{width:22px;height:22px;border-radius:7px;background:var(--ink);position:relative}
  .brand .dot::after{content:"";position:absolute;inset:6px;border:2px solid #fff;border-radius:50%;
    border-right-color:transparent;transform:rotate(-45deg)}
  .ver{font-size:11px;color:var(--mut);border:1px solid var(--line);padding:1px 8px;border-radius:999px;
    margin-left:4px;font-weight:500;font-variant-numeric:tabular-nums}
  nav.sec{display:flex;gap:4px;margin-left:8px}
  nav.sec a{font-size:13.5px;color:var(--mut);text-decoration:none;padding:6px 11px;border-radius:8px}
  nav.sec a:hover{color:var(--ink);background:var(--chip)}
  .tb .sp{flex:1}
  #lang{background:#fff;border:1px solid var(--line);color:var(--body);border-radius:8px;
    padding:6px 12px;cursor:pointer;font-size:12.5px}
  #lang:hover{border-color:#cfd3da}

  .wrap{max-width:1080px;margin:0 auto;padding:34px 22px 90px}
  .hero{margin:6px 0 26px}
  .hero h1{margin:0 0 6px;font-size:26px;line-height:1.25;color:var(--ink);font-weight:680;letter-spacing:-.4px}
  .hero p{margin:0;color:var(--mut);font-size:15px;max-width:640px}

  .sectitle{display:flex;align-items:baseline;gap:10px;margin:38px 0 15px}
  .sectitle h2{margin:0;font-size:15px;font-weight:660;color:var(--ink);text-transform:none;letter-spacing:.2px}
  .sectitle .n{font-size:12px;color:var(--mut);font-variant-numeric:tabular-nums}
  .sectitle .ln{flex:1;height:1px;background:var(--line)}

  .grid{display:grid;grid-template-columns:1fr 1fr;gap:18px}
  @media(max-width:800px){.grid{grid-template-columns:1fr}}
  .card{background:var(--panel);border:1px solid var(--line);border-radius:var(--radius);
    box-shadow:var(--shadow);padding:20px 20px 22px}
  .ch{display:flex;align-items:center;gap:11px;margin-bottom:4px}
  .ch .ico{width:30px;height:30px;border-radius:9px;display:grid;place-items:center;color:#fff;font-weight:700;font-size:13px;flex:none}
  .i-claude{background:#c8623a}.i-codex{background:#0e996f}
  .ch h3{margin:0;font-size:16px;color:var(--ink);font-weight:640}
  .ch .sub{font-size:12px;color:var(--mut);margin-top:1px}
  .badge{margin-left:auto;font-size:11.5px;font-weight:600;padding:4px 10px;border-radius:999px;letter-spacing:.2px}
  .b-on{background:var(--ok-bg);color:var(--ok);border:1px solid #bfe6cf}
  .b-off{background:var(--chip);color:#7c828e;border:1px solid var(--line)}

  label{display:block;font-size:12.5px;color:#6b7180;margin:15px 0 6px;font-weight:550}
  label .hint{color:var(--mut);font-weight:400}
  .row{display:flex;gap:8px}
  input[type=text],input[type=password]{width:100%;background:#fcfcfd;border:1px solid var(--line);
    color:var(--ink);border-radius:9px;padding:10px 12px;font-size:13px;
    font-family:ui-monospace,Consolas,monospace;transition:border-color .12s,box-shadow .12s}
  input:focus{outline:none;border-color:#c3c7ce;box-shadow:0 0 0 3px rgba(22,24,29,.06);background:#fff}
  .ghost{background:#fff;border:1px solid var(--line);color:var(--mut);border-radius:9px;
    padding:0 13px;cursor:pointer;font-size:12px;white-space:nowrap}
  .ghost:hover{color:var(--ink);border-color:#cfd3da}
  .btns{display:flex;gap:10px;margin-top:20px}
  button.act{flex:1;border:0;border-radius:9px;padding:11px;font-size:13px;font-weight:600;cursor:pointer;transition:.12s}
  .apply{background:var(--accent);color:#fff}
  .apply:hover{background:var(--accent-h)}
  .reset{background:#fff;color:#40444c;border:1px solid var(--line)}
  .reset:hover{border-color:#d6b0b0;color:var(--danger);background:#fdf6f6}
  .meta{margin-top:13px;font-size:11.5px;color:var(--mut);word-break:break-all}
  .cur{margin-top:9px;font-size:12.5px;color:#6b7180}
  .cur b{color:var(--ink);font-weight:600}

  /* backup */
  .bkp{background:var(--panel);border:1px solid var(--line);border-radius:var(--radius);
    box-shadow:var(--shadow);padding:20px 22px}
  .bkp .lead{color:var(--body);font-size:13.5px;margin:0 0 16px}
  .bkp .lead b{color:var(--ink)}
  .bkrow{display:flex;flex-wrap:wrap;gap:12px;align-items:center}
  .bkrow select{flex:1;min-width:200px;background:#fcfcfd;border:1px solid var(--line);border-radius:9px;
    padding:10px 12px;font-size:12.5px;color:var(--ink);font-family:ui-monospace,Consolas,monospace}
  .btn-dark{background:var(--accent);color:#fff;border:0;border-radius:9px;padding:10px 16px;font-size:13px;font-weight:600;cursor:pointer}
  .btn-dark:hover{background:var(--accent-h)}
  .btn-line{background:#fff;color:#40444c;border:1px solid var(--line);border-radius:9px;padding:10px 16px;font-size:13px;font-weight:600;cursor:pointer}
  .btn-line:hover{border-color:#cfd3da;color:var(--ink)}
  .opt{display:flex;align-items:center;gap:9px;margin:16px 0 4px;font-size:13px;color:#5b616c;cursor:pointer;user-select:none}
  .opt input{width:16px;height:16px;accent-color:var(--accent)}
  .bkp .note2{margin-top:14px;font-size:12px;color:var(--mut)}

  /* docs */
  .docs{background:var(--panel);border:1px solid var(--line);border-radius:var(--radius);
    box-shadow:var(--shadow);padding:8px 30px 30px}
  .docs h3{color:var(--ink);font-size:17px;font-weight:660;margin:30px 0 8px;letter-spacing:-.2px}
  .docs h4{color:var(--ink);font-size:14px;font-weight:640;margin:22px 0 6px}
  .docs p{margin:8px 0}
  .docs ol,.docs ul{margin:8px 0;padding-left:22px}
  .docs li{margin:5px 0}
  .docs table{border-collapse:collapse;width:100%;margin:14px 0;font-size:13px}
  .docs th,.docs td{border:1px solid var(--line);padding:9px 12px;text-align:left;vertical-align:top}
  .docs th{background:#fafbfc;color:var(--ink);font-weight:600}
  .docs .tip{background:#fafbfc;border:1px solid var(--line);border-left:3px solid var(--accent);
    border-radius:8px;padding:11px 15px;margin:14px 0;font-size:13px;color:#4b505a}
  .docs .warn{border-left-color:#d99a3a;background:#fdfaf4}
  .docs pre{background:#fafbfc;border:1px solid var(--line);border-radius:9px;padding:13px 15px;
    overflow:auto;font-size:12.5px;line-height:1.6;color:#24262c}
  .docs .hr{height:1px;background:var(--line);margin:26px 0}
  .hidden{display:none}

  /* reward modal */
  .mask{position:fixed;inset:0;background:rgba(16,18,22,.55);backdrop-filter:blur(3px);
    display:none;align-items:center;justify-content:center;z-index:50}
  .mask.show{display:flex}
  .modal{background:#fff;border-radius:16px;box-shadow:0 24px 70px rgba(16,24,40,.28);
    width:min(360px,86vw);padding:22px 20px;text-align:center;position:relative;animation:pop .18s ease}
  @keyframes pop{from{transform:scale(.94);opacity:0}to{transform:scale(1);opacity:1}}
  .modal h4{margin:0 0 3px;font-size:16px;color:var(--ink);font-weight:660}
  .modal .cap{margin:0 0 15px;font-size:12.5px;color:var(--mut)}
  .modal img{width:100%;border-radius:12px;display:block}
  .modal .x{position:absolute;top:12px;right:13px;width:28px;height:28px;border:0;background:var(--chip);
    border-radius:8px;color:#6b7180;cursor:pointer;font-size:17px;line-height:26px}
  .modal .x:hover{background:#e7e9ee;color:var(--ink)}
  .modal .cbtn{margin-top:14px;width:100%;background:var(--accent);color:#fff;border:0;border-radius:9px;
    padding:10px;font-size:13px;font-weight:600;cursor:pointer}
  .modal .cbtn:hover{background:var(--accent-h)}

  /* toast */
  #toast{position:fixed;left:50%;bottom:28px;transform:translateX(-50%) translateY(16px);
    opacity:0;transition:.22s;max-width:82vw;padding:12px 18px;border-radius:11px;font-size:13px;
    color:#fff;box-shadow:0 12px 34px rgba(16,24,40,.22);pointer-events:none;text-align:center;font-weight:500}
  #toast.show{opacity:1;transform:translateX(-50%) translateY(0)}
  #toast.ok{background:#16181d}#toast.err{background:#a4342f}
</style>
</head>
<body>
<div class="topbar"><div class="tb">
  <div class="brand"><span class="dot"></span> <span data-i18n="brand"></span> <span class="ver">v1.0.0</span></div>
  <nav class="sec">
    <a href="#setup" data-i18n="nav_setup"></a>
    <a href="#backup" data-i18n="nav_backup"></a>
    <a href="#docs" data-i18n="nav_docs"></a>
  </nav>
  <span class="sp"></span>
  <button id="lang" onclick="toggleLang()">EN</button>
</div></div>

<div class="wrap">
  <div class="hero">
    <h1 data-i18n="hero_h"></h1>
    <p data-i18n="hero_p"></p>
  </div>

  <!-- SETUP -->
  <div class="sectitle" id="setup"><span class="n">01</span><h2 data-i18n="nav_setup"></h2><span class="ln"></span></div>
  <div class="grid">
    <div class="card">
      <div class="ch"><span class="ico i-claude">C</span>
        <div><h3>Claude Code</h3><div class="sub" data-i18n="c_sub"></div></div>
        <span id="st-claude" class="badge b-off"></span>
      </div>
      <label data-i18n="apikey"></label>
      <div class="row">
        <input id="claude-key" type="password" placeholder="sk-..." autocomplete="off" spellcheck="false" />
        <button class="ghost" id="tg-claude-key" onclick="toggle('claude-key',this)"></button>
      </div>
      <label data-i18n="baseurl"></label>
      <input id="claude-url" type="text" data-i18n-ph="ph_claude" autocomplete="off" spellcheck="false" />
      <div id="cur-claude" class="cur"></div>
      <div class="btns">
        <button class="act apply" data-i18n="apply" onclick="apply('claude')"></button>
        <button class="act reset" data-i18n="reset" onclick="reset('claude')"></button>
      </div>
      <div id="path-claude" class="meta"></div>
    </div>

    <div class="card">
      <div class="ch"><span class="ico i-codex">O</span>
        <div><h3>Codex</h3><div class="sub" data-i18n="x_sub"></div></div>
        <span id="st-codex" class="badge b-off"></span>
      </div>
      <label data-i18n="apikey"></label>
      <div class="row">
        <input id="codex-key" type="password" placeholder="sk-..." autocomplete="off" spellcheck="false" />
        <button class="ghost" id="tg-codex-key" onclick="toggle('codex-key',this)"></button>
      </div>
      <label data-i18n="baseurl_v1"></label>
      <input id="codex-url" type="text" data-i18n-ph="ph_codex" autocomplete="off" spellcheck="false" />
      <div id="cur-codex" class="cur"></div>
      <div class="btns">
        <button class="act apply" data-i18n="apply" onclick="apply('codex')"></button>
        <button class="act reset" data-i18n="reset" onclick="reset('codex')"></button>
      </div>
      <div id="path-codex" class="meta"></div>
    </div>
  </div>

  <!-- BACKUP -->
  <div class="sectitle" id="backup"><span class="n">02</span><h2 data-i18n="nav_backup"></h2><span class="ln"></span></div>
  <div class="bkp">
    <p class="lead" data-i18n="bk_lead"></p>
    <div class="bkrow">
      <button class="btn-dark" onclick="backup()" data-i18n="bk_now"></button>
      <span style="flex:1"></span>
    </div>
    <label class="opt"><input type="checkbox" id="autobk" /> <span data-i18n="bk_auto"></span></label>
    <div class="hr" style="height:1px;background:var(--line);margin:18px 0"></div>
    <label data-i18n="bk_restore_l" style="margin-top:0"></label>
    <div class="bkrow">
      <select id="restore-list"></select>
      <button class="btn-line" onclick="restore()" data-i18n="bk_restore_btn"></button>
    </div>
    <div class="note2" id="bk-note"></div>
  </div>

  <!-- DOCS -->
  <div class="sectitle" id="docs"><span class="n">03</span><h2 data-i18n="nav_docs"></h2><span class="ln"></span></div>
  <div class="docs">
    <div id="doc-zh">
      <h3>这个工具是什么</h3>
      <p>Relay Switcher 让你把 <b>Claude Code</b> 和 <b>Codex</b> 一键切换到指定的中转站（API 网关），或一键切回官方。它同时覆盖<b>终端命令行</b>和 <b>VS Code 插件</b>两种用法，改动都写在你本机的标准配置里，随时可恢复。</p>

      <h3>快速开始</h3>
      <ol>
        <li>在上方 <b>Claude Code</b> / <b>Codex</b> 卡片里，填入你的 <b>API 密钥</b>和<b>中转站地址</b>。</li>
        <li>点 <b>接入中转</b>。工具会把配置写进对应的本机文件。</li>
        <li>按下表让它生效。</li>
      </ol>

      <h3>四种用法怎么生效</h3>
      <table>
        <tr><th>用法</th><th>写入位置</th><th>如何生效</th></tr>
        <tr><td>终端里的 Claude Code</td><td class="mono">~/.claude/settings.json</td><td>重启 Claude Code</td></tr>
        <tr><td>VS Code 的 Claude 插件</td><td class="mono">VS Code 用户设置 claudeCode.environmentVariables</td><td><b>完全退出并重开 VS Code</b></td></tr>
        <tr><td>终端里的 Codex</td><td class="mono">~/.codex/config.toml（含密钥）</td><td>新开一个终端窗口</td></tr>
        <tr><td>VS Code 的 Codex 插件</td><td class="mono">同上（插件与 CLI 共用 config.toml）</td><td>新开一个 Codex 会话</td></tr>
      </table>
      <div class="tip warn"><b>Claude 插件</b>走的是 VS Code 环境变量，必须<b>完全退出（Quit）再重开</b>，Reload Window 不够——环境变量只在进程启动时继承一次。<b>Codex 不受此限</b>：密钥直接写在 config.toml 里，每开一个新会话都会重读。</div>

      <h3>密钥和中转站地址从哪来</h3>
      <p>由你的管理员在网关后台为你分配。通常是一把 <code>sk-</code> 开头的密钥，加一个地址：</p>
      <ul>
        <li><b>Claude Code</b> 的地址填网关根，例如 <code>https://网关域名</code></li>
        <li><b>Codex</b> 的地址要以 <code>/v1</code> 结尾，例如 <code>https://网关域名/v1</code></li>
      </ul>

      <h3>备份与恢复</h3>
      <p>切换前想保个底，点 <b>立即备份到桌面</b>：工具会把当前所有相关配置（Claude、Codex、VS Code 设置、密钥）打包成一个文件存到你的<b>桌面</b>。默认<b>不会</b>自动备份，全凭你手动点。</p>
      <p>要还原时，在<b>恢复</b>下拉里选一个备份，点 <b>恢复所选备份</b>，即可把本机配置一字不差地还原到那个时间点。若勾选“应用前自动备份”，则每次点接入中转前会先自动存一份。</p>

      <h3>切回官方 / 停用中转</h3>
      <p>点对应卡片的 <b>恢复默认</b>：Claude 回到 Anthropic 官方、Codex 回到 OpenAI 官方，并清除写入的 CLI 配置、VS Code 设置、内联密钥和历史遗留的环境变量。Codex 的官方登录态（<span class="mono">~/.codex/auth.json</span>）不会被动，切回去即可继续用。Claude 需重启终端 / 完全重启 VS Code；Codex 新开会话即可。</p>

      <h3>常见问题</h3>
      <h4>切了之后不出货 / 报错</h4>
      <ul>
        <li><b>模型不存在（404）</b>：网关的上游账号只服务当代模型，客户端默认即用当代模型，一般无需手动指定旧型号。</li>
        <li><b>Codex 报 model 404</b>：网关侧需要有对应的上游账号；若只配了 Claude 上游，Codex 暂时不出货，属正常。</li>
        <li><b>Claude 插件在 VS Code 里没生效</b>：确认是<b>完全退出</b>后重开，不是 Reload Window。</li>
        <li><b>Codex 报 Missing environment variable</b>：这是本工具旧版本留下的配置（当时密钥走环境变量，必须完全退出 VS Code 才生效）。重新点一次 <b>接入中转</b> 即可改成内联密钥，之后新开会话就行。</li>
      </ul>
      <h4>服务与端口</h4>
      <p>本页由本机小程序在 <code>127.0.0.1</code> 提供，只监听本地、不对外。控制台窗口可启动 / 停止 / 重启 / 打开本页。</p>
      <h4>安全</h4>
      <p>密钥只写入你本机的配置文件和桌面备份，不上传任何服务器。备份文件里含明文密钥，请妥善保管。</p>
    </div>

    <div id="doc-en" class="hidden">
      <h3>What this is</h3>
      <p>Relay Switcher points <b>Claude Code</b> and <b>Codex</b> at a chosen relay (API gateway) in one click, or resets them to the official vendor. It covers both the <b>terminal CLI</b> and the <b>VS Code extensions</b>, writing to your machine's standard config files, and everything is reversible.</p>

      <h3>Quick start</h3>
      <ol>
        <li>In the <b>Claude Code</b> / <b>Codex</b> card above, enter your <b>API key</b> and <b>relay base URL</b>.</li>
        <li>Click <b>Apply Relay</b>. The tool writes the config to the right local file.</li>
        <li>Make it take effect per the table below (reopen the terminal, or fully restart VS Code).</li>
      </ol>

      <h3>How each surface takes effect</h3>
      <table>
        <tr><th>Surface</th><th>Written to</th><th>To take effect</th></tr>
        <tr><td>Claude Code (terminal)</td><td class="mono">~/.claude/settings.json</td><td>Restart Claude Code</td></tr>
        <tr><td>Claude VS Code extension</td><td class="mono">VS Code settings claudeCode.environmentVariables</td><td><b>Fully quit &amp; reopen VS Code</b></td></tr>
        <tr><td>Codex (terminal)</td><td class="mono">~/.codex/config.toml + env var</td><td>Open a new terminal</td></tr>
        <tr><td>Codex VS Code extension</td><td class="mono">same (extension shares config.toml)</td><td><b>Fully quit &amp; reopen VS Code</b></td></tr>
      </table>
      <div class="tip warn">In VS Code you must <b>fully quit and reopen</b>, not Reload Window — the extensions read config and environment only once at launch.</div>

      <h3>Where to get the key &amp; URL</h3>
      <p>Your administrator issues them from the gateway. Usually an <code>sk-</code> key plus a URL:</p>
      <ul>
        <li><b>Claude Code</b> uses the gateway root, e.g. <code>https://your-gateway</code></li>
        <li><b>Codex</b> must end with <code>/v1</code>, e.g. <code>https://your-gateway/v1</code></li>
      </ul>

      <h3>Backup &amp; restore</h3>
      <p>Before switching, click <b>Backup to Desktop</b>: the tool snapshots every relevant config (Claude, Codex, VS Code settings, key env var) into one file on your <b>Desktop</b>. Nothing is backed up automatically — it is entirely manual.</p>
      <p>To roll back, pick a backup in the <b>Restore</b> dropdown and click <b>Restore</b>; your machine returns byte-for-byte to that moment. Tick "auto-backup before apply" to snapshot automatically before each Apply.</p>

      <h3>Reset to official</h3>
      <p>Click <b>Reset to Default</b> on a card to return Claude to Anthropic and Codex to OpenAI, clearing the config, VS Code settings and env var. Restart the terminal / VS Code afterward.</p>

      <h3>Troubleshooting</h3>
      <h4>Switched but no response / errors</h4>
      <ul>
        <li><b>Model not found (404)</b>: the gateway upstream serves current models; clients use current models by default, so don't force old model IDs.</li>
        <li><b>Codex model 404</b>: the gateway needs a matching upstream account; with only a Claude upstream, Codex won't respond yet — that's expected.</li>
        <li><b>No effect in VS Code</b>: make sure you fully quit &amp; reopened (not Reload Window); on the Codex extension choose <b>Use API Key</b>, not account login.</li>
      </ul>
      <h4>Service &amp; port</h4>
      <p>This page is served by a small local app on <code>127.0.0.1</code>, localhost only. The console window can start / stop / restart / open this page.</p>
      <h4>Security</h4>
      <p>Keys are written only to your local config and desktop backups — nothing is uploaded. Backup files contain the key in plain text; keep them safe.</p>
    </div>
  </div>
</div>

<div class="mask" id="mask">
  <div class="modal">
    <button class="x" onclick="closeTip()" aria-label="close">&times;</button>
    <h4 data-i18n="tip_title"></h4>
    <p class="cap" data-i18n="tip_sub"></p>
    <img src="/reward.png" alt="reward code" />
    <button class="cbtn" onclick="closeTip()" data-i18n="tip_close"></button>
  </div>
</div>

<div id="toast"></div>

<script>
var I18N={
 zh:{
  brand:"AI 网关切换器",
  nav_setup:"配置",nav_backup:"备份",nav_docs:"使用文档",
  hero_h:"一键切换 Claude Code 与 Codex 的中转",
  hero_p:"填入密钥与中转地址即可接入网关，随时可一键恢复官方；终端与 VS Code 插件都覆盖。",
  c_sub:"终端 + VS Code 插件",x_sub:"终端 + VS Code 插件",
  apikey:"API 密钥",baseurl:"中转站地址 (Base URL)",
  baseurl_v1:"中转站地址 (Base URL) <span class='hint'>· 须以 /v1 结尾</span>",
  ph_claude:"https://你的中转站地址",ph_codex:"https://你的中转站地址/v1",
  apply:"接入中转",reset:"恢复默认",show:"显示",hide:"隐藏",on:"已接入",off:"官方",
  cur_official:"当前使用官方默认端点。",cur_prefix:"当前：",cur_key:"密钥",file:"文件：",
  bk_lead:"切换前可先备份当前所有配置到<b>桌面</b>，需要时一键还原。默认<b>不会</b>自动备份，由你手动操作。",
  bk_now:"立即备份到桌面",bk_auto:"每次“接入中转”前，自动备份一份到桌面",
  bk_restore_l:"从备份恢复",bk_restore_btn:"恢复所选备份",bk_none:"（桌面暂无备份）",
  need:"请把 API 密钥和中转站地址都填上。",reqfail:"请求失败。",
  claude_apply:"Claude Code 已接入中转，请重启 Claude Code 生效。",
  claude_reset:"Claude Code 已恢复 Anthropic 官方，请重启 Claude Code 生效。",
  codex_apply:"Codex 已接入中转，密钥已写入 config.toml。新开一个 Codex 会话即可生效，无需重启 VS Code。",
  codex_reset:"Codex 已恢复 OpenAI 官方（官方登录态未改动）。新开一个 Codex 会话即可生效。",
  vscode_ok:"VS Code 的 Claude 插件也已配置，请完全重启 VS Code。",
  vscode_none:"（未检测到 VS Code，已跳过插件配置。）",vscode_err:"⚠ VS Code 插件写入失败：",
  tip_title:"赞赏支持",tip_sub:"觉得好用的话，扫码请作者喝杯咖啡 ☕",tip_close:"关闭",
  bk_ok:"已备份到桌面：",bk_fail:"备份失败：",
  rs_none:"请先选择一个备份。",rs_ok:"已从备份恢复。请重启终端 / 完全重启 VS Code 生效。",rs_fail:"恢复失败：",
  auto_done:"（已自动备份到桌面）"
 },
 en:{
  brand:"AI Gateway Switcher",
  nav_setup:"Setup",nav_backup:"Backup",nav_docs:"Docs",
  hero_h:"Switch Claude Code & Codex to your relay, in one click",
  hero_p:"Enter a key and base URL to route through the gateway, and reset to official anytime. Covers both the terminal and the VS Code extensions.",
  c_sub:"Terminal + VS Code extension",x_sub:"Terminal + VS Code extension",
  apikey:"API Key",baseurl:"Relay Base URL",
  baseurl_v1:"Relay Base URL <span class='hint'>· must end with /v1</span>",
  ph_claude:"https://your-relay",ph_codex:"https://your-relay/v1",
  apply:"Apply Relay",reset:"Reset to Default",show:"Show",hide:"Hide",on:"RELAY ON",off:"OFFICIAL",
  cur_official:"Currently on the official default endpoint.",cur_prefix:"Current: ",cur_key:"key",file:"File: ",
  bk_lead:"Before switching, snapshot every current config to your <b>Desktop</b> and roll back anytime. Nothing is backed up automatically — it is manual.",
  bk_now:"Backup to Desktop",bk_auto:"Auto-backup to Desktop before each Apply",
  bk_restore_l:"Restore from a backup",bk_restore_btn:"Restore",bk_none:"(No backups on Desktop yet)",
  need:"Please fill in both API Key and Base URL.",reqfail:"Request failed.",
  claude_apply:"Claude Code now uses the relay. Restart Claude Code to apply.",
  claude_reset:"Claude Code reset to official Anthropic. Restart Claude Code to apply.",
  codex_apply:"Codex now uses the relay. Open a new terminal; for the VS Code extension fully restart VS Code.",
  codex_reset:"Codex reset to official OpenAI. Open a new terminal / restart VS Code to apply.",
  vscode_ok:"The Claude VS Code extension is configured too — fully restart VS Code.",
  vscode_none:"(No VS Code detected; extension step skipped.)",vscode_err:"⚠ VS Code write failed: ",
  tip_title:"Support the author",tip_sub:"If this helped, scan to buy the author a coffee ☕",tip_close:"Close",
  bk_ok:"Backed up to Desktop: ",bk_fail:"Backup failed: ",
  rs_none:"Pick a backup first.",rs_ok:"Restored from backup. Restart terminal / fully restart VS Code to apply.",rs_fail:"Restore failed: ",
  auto_done:"(auto-backed up to Desktop)"
 }
};
var LANG=localStorage.getItem("relay_lang")||"zh",LAST=null;
function $(id){return document.getElementById(id)}
function t(k){return (I18N[LANG]&&I18N[LANG][k])||I18N.en[k]||k}
function applyI18n(){
  document.documentElement.lang=LANG;
  document.title=t("brand")+" v1.0.0";
  $("lang").textContent=(LANG==="zh")?"EN":"中文";
  document.querySelectorAll("[data-i18n]").forEach(function(e){e.innerHTML=t(e.getAttribute("data-i18n"))});
  document.querySelectorAll("[data-i18n-ph]").forEach(function(e){e.setAttribute("placeholder",t(e.getAttribute("data-i18n-ph")))});
  $("doc-zh").className=(LANG==="zh")?"":"hidden";
  $("doc-en").className=(LANG==="en")?"":"hidden";
  ["claude","codex"].forEach(function(x){var i=$(x+"-key");$("tg-"+x+"-key").textContent=(i.type==="password")?t("show"):t("hide")});
  if(LAST){paint("claude",LAST.claude);paint("codex",LAST.codex)}
  loadBackups();
}
function toggleLang(){LANG=(LANG==="zh")?"en":"zh";localStorage.setItem("relay_lang",LANG);applyI18n()}
function toggle(id,b){var e=$(id);if(e.type==="password"){e.type="text";b.textContent=t("hide")}else{e.type="password";b.textContent=t("show")}}
function toast(ok,msg){var x=$("toast");x.textContent=msg;x.className=(ok?"ok":"err")+" show";clearTimeout(x._t);x._t=setTimeout(function(){x.className=x.className.replace(" show","")},4600)}
function warnText(w){if(!w)return"";if(w==="ok_vscode")return t("vscode_ok");if(w==="novscode")return t("vscode_none");if(w.indexOf("err:")===0)return t("vscode_err")+w.slice(4);return""}

function paint(tool,s){
  var b=$("st-"+tool);
  if(s.active){b.textContent=t("on");b.className="badge b-on"}else{b.textContent=t("off");b.className="badge b-off"}
  $("path-"+tool).textContent=t("file")+s.path;
  var c=$("cur-"+tool);
  if(s.active){c.innerHTML=t("cur_prefix")+"<b>"+(s.base_url||"-")+"</b>"+(s.token_masked?("  ·  "+t("cur_key")+" <b>"+s.token_masked+"</b>"):"");if(!$(tool+"-url").value)$(tool+"-url").value=s.base_url||""}
  else{c.textContent=t("cur_official")}
}
function refresh(){fetch("/api/status").then(function(r){return r.json()}).then(function(d){LAST=d;paint("claude",d.claude);paint("codex",d.codex)}).catch(function(){})}

function maybeAutoBackup(){
  return new Promise(function(res){
    if(!$("autobk").checked){res("");return}
    fetch("/api/backup",{method:"POST"}).then(function(r){return r.json()}).then(function(d){res(d.ok?t("auto_done"):"")}).catch(function(){res("")});
  });
}
function apply(tool){
  var key=$(tool+"-key").value.trim(),url=$(tool+"-url").value.trim();
  if(!key||!url){toast(false,t("need"));return}
  maybeAutoBackup().then(function(extra){
    fetch("/api/"+tool+"/apply",{method:"POST",headers:{"Content-Type":"application/json"},body:JSON.stringify({base_url:url,token:key})})
    .then(function(r){return r.json()}).then(function(d){
      var m=d.ok?t(tool+"_apply"):(d.msg||t("reqfail"));var wt=warnText(d.warn);if(wt)m+="  "+wt;if(extra)m+="  "+extra;
      toast(d.ok,m);if(d.ok)$(tool+"-key").value="";refresh();loadBackups();
    }).catch(function(){toast(false,t("reqfail"))});
  });
}
function reset(tool){
  fetch("/api/"+tool+"/reset",{method:"POST"}).then(function(r){return r.json()}).then(function(d){
    var m=d.ok?t(tool+"_reset"):(d.msg||t("reqfail"));var wt=warnText(d.warn);if(wt)m+="  "+wt;
    toast(d.ok,m);$(tool+"-url").value="";$(tool+"-key").value="";refresh();
  }).catch(function(){toast(false,t("reqfail"))});
}
function backup(){
  fetch("/api/backup",{method:"POST"}).then(function(r){return r.json()}).then(function(d){
    toast(d.ok,d.ok?(t("bk_ok")+d.msg):(t("bk_fail")+d.msg));loadBackups();
  }).catch(function(){toast(false,t("reqfail"))});
}
function loadBackups(){
  fetch("/api/backups").then(function(r){return r.json()}).then(function(d){
    var sel=$("restore-list");sel.innerHTML="";
    if(!d.items||!d.items.length){var o=document.createElement("option");o.value="";o.textContent=t("bk_none");sel.appendChild(o)}
    else{d.items.forEach(function(it){var o=document.createElement("option");o.value=it.name;o.textContent=(it.created_at||it.name)+"  ·  "+it.name;sel.appendChild(o)})}
    $("bk-note").textContent=(d.desktop||"");
  }).catch(function(){});
}
function restore(){
  var f=$("restore-list").value;
  if(!f){toast(false,t("rs_none"));return}
  fetch("/api/restore",{method:"POST",headers:{"Content-Type":"application/json"},body:JSON.stringify({file:f})})
   .then(function(r){return r.json()}).then(function(d){toast(d.ok,d.ok?t("rs_ok"):(t("rs_fail")+d.msg));refresh()})
   .catch(function(){toast(false,t("reqfail"))});
}
function closeTip(){$("mask").className="mask"}
function openTip(){$("mask").className="mask show"}
$("mask").addEventListener("click",function(e){if(e.target===$("mask"))closeTip()});
document.addEventListener("keydown",function(e){if(e.key==="Escape")closeTip()});
applyI18n();refresh();openTip();
</script>
</body>
</html>`
