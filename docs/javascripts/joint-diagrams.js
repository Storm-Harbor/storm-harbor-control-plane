import {dia, shapes} from "@joint/core";
import {graphlib, layout} from "@dagrejs/dagre";

  const clean = (value = "") => value
    .replace(/<br\s*\/?\s*>/gi, "\n")
    .replace(/^['"]|['"]$/g, "")
    .trim();

  function readNode(token, model, role = "node") {
    let value = token.trim().replace(/;$/, "");
    let edgeLabel = "";
    const colon = value.indexOf(":");
    if (colon > -1 && !/[\[({]/.test(value.slice(colon))) {
      edgeLabel = clean(value.slice(colon + 1));
      value = value.slice(0, colon).trim();
    }

    if (value === "[*]") {
      const id = role === "source" ? "__start" : "__end";
      if (!model.nodes.has(id)) model.nodes.set(id, { id, label: role === "source" ? "START" : "END", kind: "terminal", order: model.nodes.size });
      return { id, edgeLabel };
    }

    const match = value.match(/^([\w.-]+)\s*(?:\[\((.*?)\)\]|\[(.*?)\]|\{(.*?)\}|\((.*?)\))?$/);
    if (!match) return { id: value.replace(/\W/g, "_"), edgeLabel };
    const id = match[1];
    const label = clean(match[2] || match[3] || match[4] || match[5] || id);
    const kind = match[4] ? "decision" : match[2] ? "data" : "node";
    if (!model.nodes.has(id)) model.nodes.set(id, { id, label, kind, group: model.group, groupLabel: model.groups.get(model.group) || "", order: model.nodes.size });
    else if (label !== id) Object.assign(model.nodes.get(id), { label, kind });
    return { id, edgeLabel };
  }

  function parse(source) {
    const model = { direction: "TB", nodes: new Map(), edges: [], groups: new Map(), group: "", sequence: false };
    const lines = source.split("\n").map((line) => line.trim()).filter(Boolean);
    const first = lines.shift() || "";
    if (/^flowchart\s+/.test(first)) model.direction = first.split(/\s+/)[1];
    else if (/^sequenceDiagram/.test(first)) model.sequence = true;
    else if (/^stateDiagram/.test(first)) model.direction = "TB";
    else lines.unshift(first);

    for (const line of lines) {
      if (/^(classDef|class|style|linkStyle)\s/.test(line)) {
        const assignment = line.match(/^class\s+([^\s]+)\s+([\w-]+)/);
        if (assignment) assignment[1].split(",").forEach((id) => {
          if (model.nodes.has(id)) model.nodes.get(id).theme = assignment[2];
        });
        continue;
      }
      const group = line.match(/^subgraph\s+([\w.-]+)(?:\[(.*?)\])?/);
      if (group) {
        model.group = group[1];
        model.groups.set(group[1], clean(group[2] || group[1]));
        continue;
      }
      if (line === "end") { model.group = ""; continue; }

      const participant = line.match(/^participant\s+([\w.-]+)(?:\s+as\s+(.+))?/);
      if (participant) {
        model.nodes.set(participant[1], { id: participant[1], label: clean(participant[2] || participant[1]), kind: "participant", order: model.nodes.size });
        continue;
      }

      const sequenceEdge = line.match(/^([\w.-]+?)\s*(-{1,2}>>?)\s*([\w.-]+)\s*:\s*(.+)$/);
      if (model.sequence && sequenceEdge) {
        model.edges.push({ source: sequenceEdge[1], target: sequenceEdge[3], label: clean(sequenceEdge[4]), dashed: sequenceEdge[2].startsWith("--") });
        continue;
      }

      if (/-->|==>|-.->/.test(line)) {
        const parts = line.split(/\s*(?:-->|==>|-.->)\s*/);
        let previous = readNode(parts.shift(), model, "source");
        for (const part of parts) {
          const next = readNode(part, model, "target");
          model.edges.push({ source: previous.id, target: next.id, label: next.edgeLabel });
          previous = next;
        }
        continue;
      }

      if (/^[\w.-]+\s*(?:\[|\{|\()/.test(line)) readNode(line, model);
    }
    return model;
  }


const instances = new Set();
const palette = {
  component: ['var(--joint-surface-blue)', 'var(--joint-blue)', 'Component'],
  decision: ['var(--joint-surface-gold)', 'var(--joint-gold)', 'Decision'],
  evidence: ['var(--joint-surface-green)', 'var(--joint-green)', 'Evidence'],
  rejection: ['var(--joint-surface-red)', 'var(--joint-red)', 'Stop / reject'],
};
const element = (tag, className = '', text) => {
  const node = document.createElement(tag);
  if(className) node.className = className;
  if (text !== undefined) node.textContent = text;
  return node;
};
function category(node) {
  const value = `${node.id} ${node.theme || ''}`.toLowerCase();
  if (/reject|fail|cancel/.test(value)) return 'rejection';
  if (/proof|evidence|persist|record|business/.test(value)) return 'evidence';
  if (node.kind === 'decision' || /gate|policy|govern/.test(value)) return 'decision';
  return 'component';
}
function addCard(graph, node, position, width = 228, height = 108) {
  const [fill, stroke, kind] = palette[category(node)];
  const cell = new shapes.standard.Rectangle({
    id: node.id, position, size: {width, height},
    markup: [{tagName:'rect',selector:'body'}, {tagName:'rect',selector:'accent'}, {tagName:'text',selector:'kind'}, {tagName:'text',selector:'label'}],
    attrs: {
      body: {width:'calc(w)',height:'calc(h)',rx:8,ry:8,fill,stroke,strokeWidth:1.3,cursor:'pointer'},
      accent: {x:0,y:14,width:3,height:height-28,fill:stroke,rx:1},
      kind: {text:kind.toUpperCase(),x:16,y:24,fontSize:10,fontWeight:700,fontFamily:'system-ui, sans-serif',fill:stroke,letterSpacing:1},
      label: {class:'joint-card-label',textWrap:{text:node.label,width:width-32,height:height-43},x:16,y:39,textAnchor:'start',textVerticalAnchor:'top',fontSize:14,fontWeight:600,fontFamily:'system-ui, sans-serif',fill:'var(--joint-ink)',cursor:'pointer'},
    },
  });
  graph.addCell(cell);
  return cell;
}
function addLink(graph, edge, options = {}) {
  const link = new shapes.standard.Link({
    ...options,
    attrs:{line:{stroke:'var(--joint-line)',strokeWidth:1.6,strokeDasharray:edge.dashed?'6 5':'0',targetMarker:{type:'path',d:'M 8 -4 0 0 8 4 z',fill:'var(--joint-line)',stroke:'none'}}},
    connector:{name:'rounded',args:{radius:10}},
  });
  if (edge.label) link.appendLabel({attrs:{text:{text:edge.label,fill:'var(--joint-ink)',fontFamily:'system-ui, sans-serif',fontSize:12,fontWeight:500},rect:{fill:'var(--joint-canvas)',stroke:'var(--joint-border)',rx:4,ry:4}},position:{distance:.5,offset:-14}});
  graph.addCell(link);
  link.toBack();
}
function renderGraph(model, graph, narrow) {
  const engine = new graphlib.Graph({multigraph:true,compound:true});
  const declared = model.direction === 'TD' ? 'TB' : model.direction;
  engine.setGraph({rankdir:(narrow||model.nodes.size>8) && /LR|RL/.test(declared)?'TB':declared,nodesep:44,ranksep:110,edgesep:28,marginx:40,marginy:56});
  engine.setDefaultEdgeLabel(() => ({}));
  for (const [id,label] of model.groups) engine.setNode(`group:${id}`, {label});
  for (const node of model.nodes.values()) {
    engine.setNode(node.id,{width:228,height:108});
    if (node.group) engine.setParent(node.id,`group:${node.group}`);
  }
  model.edges.forEach((edge,index) => engine.setEdge(edge.source,edge.target,{width:edge.label?Math.min(300,edge.label.length*7+24):0,height:edge.label?36:0},String(index)));
  layout(engine);
  for (const [id,label] of model.groups) {
    const group = engine.node(`group:${id}`);
    if (!group.width) continue;
    graph.addCell(new shapes.standard.Rectangle({id:`group:${id}`,position:{x:group.x-group.width/2,y:group.y-group.height/2},size:{width:group.width,height:group.height},attrs:{body:{fill:'var(--joint-group)',stroke:'var(--joint-border)',strokeDasharray:'6 5',rx:12,ry:12},label:{text:label,x:16,y:20,textAnchor:'start',textVerticalAnchor:'top',textWrap:{width:group.width-32,height:28},fontSize:11,fontWeight:700,fontFamily:'system-ui, sans-serif',fill:'var(--joint-muted)'},root:{pointerEvents:'none'}}}));
  }
  for (const node of model.nodes.values()) {
    const point = engine.node(node.id);
    addCard(graph,node,{x:point.x-114,y:point.y-54});
  }
  model.edges.forEach((edge,index) => {
    const route = engine.edge(edge.source,edge.target,String(index));
    addLink(graph,edge,{source:{id:edge.source},target:{id:edge.target},vertices:route.points.slice(1,-1)});
  });
  // Containers stay behind links and cards.
  for (const id of model.groups.keys()) graph.getCell(`group:${id}`)?.toBack();
}
function renderSequence(model, graph, narrow) {
  const nodes = [...model.nodes.values()];
  if (narrow) {
    // A readable chronological trace complements the wide participant-lane view.
    let y = 28;
    model.edges.forEach((edge,index) => {
      const from = model.nodes.get(edge.source).label;
      const to = model.nodes.get(edge.target).label;
      addCard(graph,{id:`message:${index}`,label:`${index+1}. ${from}\n→ ${to}\n${edge.label}`,kind:'node'},{x:30,y},310,142);
      if (index) addLink(graph,{},{source:{id:`message:${index-1}`},target:{id:`message:${index}`}});
      y += 180;
    });
    return;
  }
  const gap = 286;
  nodes.forEach((node,index) => addCard(graph,node,{x:28+index*gap,y:28}));
  nodes.forEach((node,index) => {
    const x = 142 + index*gap;
    const line = new shapes.standard.Link({source:{x,y:136},target:{x,y:180+model.edges.length*84},attrs:{line:{stroke:'var(--joint-border)',strokeDasharray:'5 5',targetMarker:null}}});
    graph.addCell(line); line.toBack();
  });
  model.edges.forEach((edge,index) => {
    const source = nodes.findIndex(node=>node.id===edge.source);
    const target = nodes.findIndex(node=>node.id===edge.target);
    const y = 186 + index*84;
    const x = 142 + source*gap;
    addLink(graph,edge,{source:{x,y},target:{x:142+target*gap,y:source===target?y+32:y},vertices:source===target?[{x:x+90,y},{x:x+90,y:y+32}]:[]});
  });
}
function titleBefore(source, index) {
  const headings = [...document.querySelectorAll('h1,h2,h3')];
  const before = headings.filter(heading => heading.compareDocumentPosition(source) & Node.DOCUMENT_POSITION_FOLLOWING);
  return before.at(-1)?.textContent.replace(/¶/g,'').trim() || `Diagram ${index+1}`;
}
function renderDiagram(source, index) {
  const model = parse(source.textContent);
  if (!model.nodes.size) return;
  for (const edge of model.edges) if (!model.nodes.has(edge.source) || !model.nodes.has(edge.target)) throw new Error('Undefined diagram endpoint');
  const title = titleBefore(source,index);
  const shell = element('figure','joint-diagram');
  shell.setAttribute('aria-label',title);
  shell.dataset.nodes = model.nodes.size;
  shell.dataset.edges = model.edges.length;
  const toolbar = element('div','joint-diagram__toolbar');
  const heading = element('div','joint-diagram__heading');
  heading.append(element('span','joint-diagram__eyebrow','INTERACTIVE ARCHITECTURE'),element('strong','',title));
  const actions = element('div','joint-diagram__actions');
  function button(text,label,action) {
    const control = element('button','',text); control.type='button';control.setAttribute('aria-label',label);control.addEventListener('click',action);actions.append(control);return control;
  }
  toolbar.append(heading,actions);
  const viewport = element('div','joint-diagram__viewport');
  viewport.tabIndex=0;viewport.setAttribute('role','region');viewport.setAttribute('aria-label','Diagram canvas. Scroll to explore. Use the controls to zoom.');
  const stage = element('div','joint-diagram__stage');
  const host = element('div','joint-diagram__paper');
  stage.append(host);viewport.append(stage);
  const caption = element('figcaption','joint-diagram__caption',`${model.nodes.size} components · ${model.edges.length} connections · design illustration, not live infrastructure`);
  const inspector = element('div','joint-diagram__inspector');
  const selectorLabel = element('label','','Inspect a component');
  const selector = element('select');
  selector.setAttribute('aria-label','Inspect a component');
  for (const node of model.nodes.values()) {const option=element('option','',node.label.replaceAll('\n',' · '));option.value=node.id;selector.append(option);}
  selectorLabel.append(selector);
  const description = element('div','joint-diagram__selection');
  description.setAttribute('aria-live','polite');
  inspector.append(selectorLabel,description);
  const alternative = element('details','joint-diagram__alternative');
  alternative.append(element('summary','','Text alternative and diagram source'));
  const table = element('table');
  const tableHead = element('thead'); const headingRow=element('tr');
  for (const text of ['Source','Target','Relationship']) headingRow.append(element('th','',text));
  tableHead.append(headingRow); table.append(tableHead);
  const tableBody=element('tbody');
  for (const edge of model.edges) {const row=element('tr'); for (const value of [model.nodes.get(edge.source).label,model.nodes.get(edge.target).label,edge.label||'Directed connection']) row.append(element('td','',value));tableBody.append(row);}
  table.append(tableBody);alternative.append(table);
  shell.append(toolbar,caption,viewport,inspector,alternative);
  source.replaceWith(shell);alternative.append(source); source.dataset.rendered='true';
  const graph = new dia.Graph({}, {cellNamespace:shapes});
  const paper = new dia.Paper({el:host,model:graph,width:400,height:300,interactive:false,async:false,cellViewNamespace:shapes,background:{color:'transparent'},defaultConnectionPoint:{name:'boundary'}});
  paper.svg.setAttribute('aria-hidden','true');
  let selected=[...model.nodes.keys()][0];
  let zoom=1,manualZoom=false,paperWidth=400,paperHeight=300,lastWidth=0,origin={x:0,y:0};
  function applyZoom() {
    host.style.transform=`scale(${zoom})`;
    stage.style.width=`${paperWidth*zoom}px`; stage.style.height=`${paperHeight*zoom}px`;
    readout.textContent=`${Math.round(zoom*100)}%`;
    shell.dataset.zoom=String(zoom);
  }
  function inspect(id, reveal=false) {
    selected=id; selector.value=id;
    const node=model.nodes.get(id);
    description.replaceChildren(element('strong','',node.label),element('span','',node.groupLabel||palette[category(node)][2]));
    const connections=model.edges.filter(edge=>edge.source===id||edge.target===id);
    const list=element('ul');
    for (const edge of connections) list.append(element('li','',`${model.nodes.get(edge.source).label.replaceAll('\n',' · ')} → ${model.nodes.get(edge.target).label.replaceAll('\n',' · ')}${edge.label?` — ${edge.label}`:''}`));
    description.append(list);
    for (const item of graph.getElements()) if (model.nodes.has(item.id)) item.attr('body/strokeWidth',item.id===id?3:1.3);
    if (reveal) {
      const message=model.edges.findIndex(edge=>edge.source===id||edge.target===id);
      const cell=graph.getCell(id)||graph.getCell(`message:${message}`);
      if(cell) {
        const point=cell.position(),size=cell.size();
        viewport.scrollTo({left:Math.max(0,(point.x-origin.x)*zoom-(viewport.clientWidth-size.width*zoom)/2),top:Math.max(0,(point.y-origin.y)*zoom-36),behavior:'instant'});
      }
    }
  }
  button('−','Zoom out',()=>{manualZoom=true;zoom=Math.max(.02,zoom-.15);applyZoom();});
  const readout=button('100%','Reset to readable size',()=>{manualZoom=false;zoom=1;applyZoom();inspect(selected,true);});
  button('+','Zoom in',()=>{manualZoom=true;zoom=Math.min(2.5,zoom+.15);applyZoom();});
  button('Fit','Fit whole diagram',()=>{manualZoom=true;zoom=Math.min(1,(viewport.clientWidth-24)/paperWidth,(viewport.clientHeight-24)/paperHeight);zoom=Math.max(.02,zoom);applyZoom();viewport.scrollTo(0,0);});
  const dialog=element('dialog','joint-diagram-dialog md-typeset');
  dialog.setAttribute('aria-label',`${title} — expanded diagram`);
  const close=element('button','joint-diagram-dialog__close','Close expanded view');close.type='button';close.addEventListener('click',()=>dialog.close());dialog.append(close);
  const placeholder=document.createComment('diagram location');
  let expand;
  expand=button('Expand','Expand diagram',()=>{if(dialog.open)return;shell.before(placeholder);document.body.append(dialog);dialog.append(shell);dialog.showModal();expand.disabled=true;expand.textContent='Expanded';expand.setAttribute('aria-expanded','true');close.focus();});
  expand.setAttribute('aria-haspopup','dialog');expand.setAttribute('aria-expanded','false');
  dialog.addEventListener('close',()=>{placeholder.replaceWith(shell);dialog.remove();expand.disabled=false;expand.textContent='Expand';expand.setAttribute('aria-expanded','false');expand.focus();});
  selector.addEventListener('change',()=>inspect(selector.value,true));
  paper.on('element:pointerclick',view=>{if(model.nodes.has(view.model.id))inspect(view.model.id);});
  let start;
  viewport.addEventListener('pointerdown',event=>{if(event.pointerType==='mouse'&&event.button===0&&!event.target.closest('.joint-element')){start={x:event.clientX,y:event.clientY,left:viewport.scrollLeft,top:viewport.scrollTop};viewport.setPointerCapture(event.pointerId);}});
  viewport.addEventListener('pointermove',event=>{if(start){viewport.scrollLeft=start.left-(event.clientX-start.x);viewport.scrollTop=start.top-(event.clientY-start.y);}});
  viewport.addEventListener('pointerup',()=>{start=null;});
  viewport.addEventListener('pointercancel',()=>{start=null;});
  function render() {
    const width=viewport.clientWidth;
    if (!width || Math.abs(width-lastWidth)<2) return;
    lastWidth=width;
    paper.freeze();
    graph.clear();
    if (model.sequence) renderSequence(model,graph,width<700); else renderGraph(model,graph,width<700);
    const bounds=graph.getBBox().inflate(32);
    origin={x:bounds.x,y:bounds.y};
    paperWidth=Math.max(bounds.width,320);paperHeight=Math.max(bounds.height,220);
    paper.setDimensions(paperWidth,paperHeight);paper.translate(-bounds.x,-bounds.y);
    paper.unfreeze();
    if (!manualZoom) zoom=1;
    applyZoom();inspect(selected,true);
    shell.dataset.ready='true';
  }
  const resize=new ResizeObserver(()=>requestAnimationFrame(render));resize.observe(viewport);
  render();
  const instance={shell,dispose(){resize.disconnect();paper.remove();graph.clear();dialog.remove();instances.delete(instance);}};
  instances.add(instance);
}
function install() {
  for (const instance of instances) if(!instance.shell.isConnected) instance.dispose();
  document.querySelectorAll('pre.joint-diagram-source:not([data-rendered])').forEach((source,index)=>{
    try {renderDiagram(source,index);} catch(error) {console.error('Diagram rendering failed:',error);source.before(element('p','joint-diagram__error','The interactive diagram is unavailable. The technical source remains below.'));}
  });
}
if(document.readyState==='loading')window.addEventListener('DOMContentLoaded',install,{once:true});else install();
if(typeof document$!=='undefined') document$.subscribe(install);
