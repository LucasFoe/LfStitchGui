import {
  GetAppInfo,
  LoadOptions,
  LoadOptionsFromFile,
  SaveOptions,
  BrowseInputDir,
  BrowseOutputDir,
  ListInputFiles,
  ListOutputFiles,
  OpenInExplorer,
  OpenExternal,
  CopyFileToClipboard,
  DragFileOut,
  RunStitch,
  StopStitch,
  StatPath,
} from '../wailsjs/go/main/App';
import { EventsOn, OnFileDrop } from '../wailsjs/runtime/runtime';

const $ = (id) => document.getElementById(id);

const state = {
  inputFiles: [],
  inputIndex: 0,
  outputFiles: [],
  activeTab: 'input', // 'input' or output path
  currentPath: '',
  zoom: 1,
  panX: 0,
  panY: 0,
  isPanning: false,
  dragStartX: 0,
  dragStartY: 0,
  logLines: 0,
  running: false,
};

function applyTheme(theme) {
  if (theme === 'dark' || theme === 'light') {
    document.documentElement.setAttribute('data-theme', theme);
  } else {
    document.documentElement.removeAttribute('data-theme');
  }
  localStorage.setItem('lfstitch-theme', theme);
}

function setStatus(label, cls = '') {
  const pill = $('status-pill');
  pill.textContent = label;
  pill.className = 'status-pill' + (cls ? ' ' + cls : '');
}

function appendLog(line) {
  const pre = $('log-output');
  pre.textContent += (pre.textContent ? '\n' : '') + line;
  pre.scrollTop = pre.scrollHeight;
  state.logLines++;
  $('log-count').textContent = `${state.logLines} lines`;
}

function readFormOptions() {
  return {
    imgDir: $('input-dir').value.trim() || 'img',
    outDir: $('output-dir').value.trim() || 'result',
    output: $('output-name').value.trim() || 'output',
    detector: $('detector').value || 'sift',
    confidenceThreshold: parseFloat($('confidence').value) || 0.5,
    finalMegapix: Math.max(0, parseFloat($('megapix').value) || 0),
    fixBorder: $('fixborder').checked,
    correctGradient: $('correct-gradient').checked,
    vignetteCorrection: $('vignette-correction').checked,
    bgWhiteBalance: $('bg-white-balance').checked,
    defringe: $('defringe').checked,
    localContrast: $('local-contrast').checked,
    denoise: $('denoise').checked,
  };
}

function writeFormOptions(opts) {
  if (!opts) return;
  $('input-dir').value = opts.imgDir ?? 'img';
  $('output-dir').value = opts.outDir ?? 'result';
  $('output-name').value = opts.output ?? 'output';
  $('detector').value = opts.detector || 'sift';
  $('confidence').value = opts.confidenceThreshold ?? 0.5;
  $('megapix').value = opts.finalMegapix ?? 5;
  $('fixborder').checked = !!opts.fixBorder;
  $('correct-gradient').checked = !!opts.correctGradient;
  $('vignette-correction').checked = !!opts.vignetteCorrection;
  $('bg-white-balance').checked = !!opts.bgWhiteBalance;
  $('defringe').checked = !!opts.defringe;
  $('local-contrast').checked = !!opts.localContrast;
  $('denoise').checked = !!opts.denoise;
}

function fmtSize(bytes) {
  if (bytes >= 1024 * 1024) return (bytes / (1024 * 1024)).toFixed(1) + ' MB';
  if (bytes >= 1024) return (bytes / 1024).toFixed(0) + ' KB';
  return bytes + ' B';
}

function updateTransform() {
  const img = $('viewer-img');
  img.style.transform = `translate(${state.panX}px, ${state.panY}px) scale(${state.zoom})`;
}

function fitToWindow() {
  const img = $('viewer-img');
  const viewer = $('viewer');
  if (img.hidden || !img.naturalWidth || !img.naturalHeight) return;
  const vw = viewer.clientWidth - 20;
  const vh = viewer.clientHeight - 20;
  const scale = Math.min(vw / img.naturalWidth, vh / img.naturalHeight, 1);
  state.zoom = scale > 0 ? scale : 1;
  state.panX = 0;
  state.panY = 0;
  updateTransform();
}

function showImage(filePath) {
  const img = $('viewer-img');
  const empty = $('viewer-empty');
  const info = $('viewer-info');
  state.currentPath = filePath || '';

  if (!filePath) {
    img.hidden = true;
    img.src = '';
    empty.hidden = false;
    info.textContent = '';
    return;
  }

  empty.hidden = true;
  img.hidden = false;
  img.onload = () => {
    const mp = ((img.naturalWidth * img.naturalHeight) / 1e6).toFixed(2);
    info.textContent = `${img.naturalWidth}×${img.naturalHeight} (${mp} MP)`;
    fitToWindow();
  };
  img.onerror = () => {
    img.hidden = true;
    empty.hidden = false;
    empty.textContent = 'Failed to load preview.';
    info.textContent = '';
  };
  img.src = `/local-image?path=${encodeURIComponent(filePath)}&t=${Date.now()}`;
}

function renderInputList() {
  const list = $('file-list');
  list.innerHTML = '';
  const refCount = state.inputFiles.filter((f) => f.isRef).length;
  const imgCount = state.inputFiles.length - refCount;
  $('input-summary').textContent = refCount
    ? `${imgCount} images, ${refCount} ref (w*)`
    : `${imgCount} images`;

  const refNote = $('ref-note');
  if (refCount >= 2) {
    refNote.hidden = false;
    refNote.textContent = `Detected ${refCount} w* reference frames (background correction enabled; gradient correction skipped).`;
  } else {
    refNote.hidden = true;
  }

  if (state.inputFiles.length === 0) {
    const li = document.createElement('li');
    li.className = 'file-empty';
    li.textContent = 'No images found';
    list.appendChild(li);
    $('input-nav').hidden = true;
    return;
  }

  state.inputFiles.forEach((f, idx) => {
    const li = document.createElement('li');
    if (idx === state.inputIndex && state.activeTab === 'input') {
      li.className = 'selected';
    }
    const nameSpan = document.createElement('span');
    nameSpan.textContent = f.name;
    if (f.isRef) {
      const badge = document.createElement('span');
      badge.className = 'ref-badge';
      badge.textContent = 'REF';
      nameSpan.appendChild(badge);
    }
    const sizeSpan = document.createElement('span');
    sizeSpan.className = 'file-size';
    sizeSpan.textContent = fmtSize(f.size);
    li.appendChild(nameSpan);
    li.appendChild(sizeSpan);
    li.addEventListener('click', () => {
      state.inputIndex = idx;
      state.activeTab = 'input';
      renderTabs();
      renderInputList();
      updateInputNav();
      showImage(f.path);
    });
    list.appendChild(li);
  });

  updateInputNav();
}

function updateInputNav() {
  const show = state.activeTab === 'input' && state.inputFiles.length > 0;
  $('input-nav').hidden = !show;
  if (!show) return;
  const slider = $('input-slider');
  slider.max = String(Math.max(0, state.inputFiles.length - 1));
  slider.value = String(state.inputIndex);
  const f = state.inputFiles[state.inputIndex];
  $('input-nav-label').textContent = `${state.inputIndex + 1}/${state.inputFiles.length}  ${f.name}`;
}

function renderTabs() {
  const container = $('output-tabs');
  container.innerHTML = '';

  const inBtn = document.createElement('button');
  inBtn.className = 'tab' + (state.activeTab === 'input' ? ' active' : '');
  inBtn.textContent = 'Input';
  inBtn.addEventListener('click', () => {
    state.activeTab = 'input';
    renderTabs();
    renderInputList();
    updateInputNav();
    showImage(state.inputFiles[state.inputIndex]?.path || '');
  });
  container.appendChild(inBtn);

  state.outputFiles.forEach((out) => {
    const btn = document.createElement('button');
    btn.className = 'tab' + (state.activeTab === out.path ? ' active' : '');
    btn.textContent = out.label;
    btn.title = out.name;
    btn.addEventListener('click', () => {
      state.activeTab = out.path;
      renderTabs();
      updateInputNav();
      showImage(out.path);
    });
    container.appendChild(btn);
  });
}

async function refreshInputs() {
  const dir = $('input-dir').value.trim();
  if (!dir) {
    state.inputFiles = [];
    renderInputList();
    return;
  }
  try {
    state.inputFiles = await ListInputFiles(dir);
    if (state.inputIndex >= state.inputFiles.length) state.inputIndex = 0;
    renderInputList();
    if (state.activeTab === 'input') {
      showImage(state.inputFiles[state.inputIndex]?.path || '');
    }
  } catch (err) {
    state.inputFiles = [];
    renderInputList();
  }
}

async function refreshOutputs(selectFirst = false) {
  const outDir = $('output-dir').value.trim();
  const baseName = $('output-name').value.trim() || 'output';
  try {
    state.outputFiles = await ListOutputFiles(outDir, baseName);
    if (selectFirst && state.outputFiles.length > 0) {
      const preferred = state.outputFiles.find((o) => o.label === 'Fixed') || state.outputFiles[0];
      state.activeTab = preferred.path;
      showImage(preferred.path);
    }
    renderTabs();
    updateInputNav();
  } catch {
    state.outputFiles = [];
    renderTabs();
  }
}

function setRunning(running) {
  state.running = running;
  $('btn-run').disabled = running;
  $('btn-stop').disabled = !running;
  setStatus(running ? 'Running…' : 'Ready', running ? 'running' : '');
}

async function init() {
  const savedTheme = localStorage.getItem('lfstitch-theme') || 'system';
  $('theme-select').value = savedTheme;
  applyTheme(savedTheme);

  const info = await GetAppInfo();
  $('exe-status').textContent = info.exeFound
    ? info.exePath
    : `Missing stitch.exe (${info.exePath})`;
  $('cmd-text').textContent = `${info.exePath}  (cwd: ${info.baseDir})`;
  $('about-exe-path').innerHTML = `<strong>stitch.exe:</strong> <code>${info.exePath}</code> (${info.exeFound ? 'found' : 'missing'})`;
  $('about-ini-path').innerHTML = `<strong>stitch.ini:</strong> <code>${info.iniPath}</code>`;

  try {
    const opts = await LoadOptions();
    writeFormOptions(opts);
  } catch (err) {
    appendLog('Failed to load stitch.ini: ' + err);
  }

  await refreshInputs();
  await refreshOutputs(state.inputFiles.length === 0);

  // Events from Go backend
  EventsOn('stitch:log', (line) => appendLog(line));
  EventsOn('stitch:done', (res) => {
    setRunning(false);
    if (res.cancelled) {
      setStatus('Cancelled', 'error');
    } else if (res.success) {
      setStatus(`Done (${(res.durationMs / 1000).toFixed(1)}s)`, 'done');
      state.outputFiles = res.outputs || [];
      if (state.outputFiles.length > 0) {
        const preferred = state.outputFiles.find((o) => o.label === 'Fixed') || state.outputFiles[0];
        state.activeTab = preferred.path;
        showImage(preferred.path);
      }
      renderTabs();
      updateInputNav();
    } else {
      setStatus('Error', 'error');
    }
  });

  // File drop
  OnFileDrop(async (_x, _y, paths) => {
    $('drop-overlay').hidden = true;
    if (!paths || paths.length === 0) return;
    const dir = await StatPath(paths[0]);
    if (dir) {
      $('input-dir').value = dir;
      await refreshInputs();
    }
  }, false);

  // Theme
  $('theme-select').addEventListener('change', (e) => applyTheme(e.target.value));

  // Help & About modals
  const helpModal = $('help-modal');
  const aboutModal = $('about-modal');
  $('btn-help').addEventListener('click', () => { helpModal.hidden = false; });
  $('btn-close-help').addEventListener('click', () => { helpModal.hidden = true; });
  $('btn-about').addEventListener('click', () => { aboutModal.hidden = false; });
  $('btn-close-about').addEventListener('click', () => { aboutModal.hidden = true; });
  [helpModal, aboutModal].forEach((m) => {
    m.addEventListener('click', (e) => {
      if (e.target === m) m.hidden = true;
    });
  });
  window.addEventListener('keydown', (e) => {
    if (e.key === 'Escape') {
      helpModal.hidden = true;
      aboutModal.hidden = true;
    }
  });

  // Buttons
  $('btn-browse-input').addEventListener('click', async () => {
    const dir = await BrowseInputDir($('input-dir').value);
    if (dir) {
      $('input-dir').value = dir;
      await refreshInputs();
    }
  });
  $('btn-open-input').addEventListener('click', () => OpenInExplorer($('input-dir').value));
  $('btn-refresh-files').addEventListener('click', () => {
    refreshInputs();
    refreshOutputs(false);
  });
  $('btn-browse-output').addEventListener('click', async () => {
    const dir = await BrowseOutputDir($('output-dir').value);
    if (dir) {
      $('output-dir').value = dir;
      await refreshOutputs(false);
    }
  });
  $('btn-open-output').addEventListener('click', () => OpenInExplorer($('output-dir').value));

  $('input-dir').addEventListener('change', () => refreshInputs());
  $('output-dir').addEventListener('change', () => refreshOutputs(false));
  $('output-name').addEventListener('change', () => refreshOutputs(false));

  $('btn-save-ini').addEventListener('click', async () => {
    try {
      const p = await SaveOptions(readFormOptions());
      appendLog(`>>> Saved config to ${p}`);
    } catch (err) {
      appendLog(`>>> Error saving config: ${err}`);
    }
  });

  $('btn-load-ini').addEventListener('click', async () => {
    try {
      const loaded = await LoadOptionsFromFile();
      if (loaded && loaded.options) {
        writeFormOptions(loaded.options);
        await refreshInputs();
        await refreshOutputs(false);
        appendLog(`>>> Loaded INI: ${loaded.path}`);
      }
    } catch (err) {
      appendLog(`>>> Error loading config: ${err}`);
    }
  });

  $('btn-run').addEventListener('click', async () => {
    setRunning(true);
    try {
      await RunStitch(readFormOptions());
    } catch (err) {
      appendLog(`>>> Failed to run stitch.exe: ${err}`);
      setRunning(false);
      setStatus('Error', 'error');
    }
  });

  $('btn-stop').addEventListener('click', () => StopStitch());
  $('btn-clear-log').addEventListener('click', () => {
    $('log-output').textContent = '';
    state.logLines = 0;
    $('log-count').textContent = '0 lines';
  });

  // Input nav
  $('btn-prev-input').addEventListener('click', () => {
    if (state.inputIndex > 0) {
      state.inputIndex--;
      renderInputList();
      showImage(state.inputFiles[state.inputIndex].path);
    }
  });
  $('btn-next-input').addEventListener('click', () => {
    if (state.inputIndex < state.inputFiles.length - 1) {
      state.inputIndex++;
      renderInputList();
      showImage(state.inputFiles[state.inputIndex].path);
    }
  });
  $('input-slider').addEventListener('input', (e) => {
    state.inputIndex = parseInt(e.target.value, 10) || 0;
    renderInputList();
    showImage(state.inputFiles[state.inputIndex].path);
  });

  // Viewer controls
  $('btn-zoom-in').addEventListener('click', () => {
    state.zoom = Math.min(20, state.zoom * 1.25);
    updateTransform();
  });
  $('btn-zoom-out').addEventListener('click', () => {
    state.zoom = Math.max(0.05, state.zoom / 1.25);
    updateTransform();
  });
  $('btn-zoom-fit').addEventListener('click', fitToWindow);
  $('btn-zoom-100').addEventListener('click', () => {
    state.zoom = 1;
    state.panX = 0;
    state.panY = 0;
    updateTransform();
  });
  $('btn-copy-file').addEventListener('click', async () => {
    if (!state.currentPath) return;
    try {
      await CopyFileToClipboard(state.currentPath);
      appendLog(`>>> Copied to clipboard: ${state.currentPath}`);
    } catch (err) {
      appendLog(`>>> Copy failed: ${err}`);
    }
  });
  $('btn-open-external').addEventListener('click', () => {
    if (state.currentPath) OpenExternal(state.currentPath);
  });

  // Pan & zoom on viewer
  const viewer = $('viewer');
  viewer.addEventListener('wheel', (e) => {
    if ($('viewer-img').hidden) return;
    e.preventDefault();
    const factor = e.deltaY < 0 ? 1.15 : 1 / 1.15;
    state.zoom = Math.min(20, Math.max(0.05, state.zoom * factor));
    updateTransform();
  });
  viewer.addEventListener('mousedown', (e) => {
    if (e.button !== 0 || $('viewer-img').hidden) return;
    // Alt+drag starts OLE drag-out to Explorer / Photoshop
    if (e.altKey && state.currentPath) {
      DragFileOut(state.currentPath);
      return;
    }
    state.isPanning = true;
    state.dragStartX = e.clientX - state.panX;
    state.dragStartY = e.clientY - state.panY;
  });
  window.addEventListener('mousemove', (e) => {
    if (!state.isPanning) return;
    state.panX = e.clientX - state.dragStartX;
    state.panY = e.clientY - state.dragStartY;
    updateTransform();
  });
  window.addEventListener('mouseup', () => {
    state.isPanning = false;
  });
  viewer.addEventListener('dblclick', fitToWindow);
}

init();
