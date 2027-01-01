<!--
[INPUT]: 入口模块和选中的指标或模型。来自问数的目标带上原计划的依赖版本。
[OUTPUT]: 展示计算口径和一层双向关系。按字段反查指标，按需展开示例 SQL 与发布引用。
[POS]: PDT 和 PDQ 复用同一个只读弹窗。每次导航复核授权。回退保留字段选择。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import {ref,computed,onMounted,onBeforeUnmount,nextTick} from 'vue'
import {metricRequest} from '../../api/metrics.js'
import {calculation,conditions,fieldName,metricIntent,rule,sourceSQL,usageNames} from './metricLineage.js'
import CodeBlock from '../editor/CodeBlock.vue'

const props=defineProps({module:{type:String,required:true},target:{type:Object,required:true},ask:Boolean})
const emit=defineEmits(['close','ask'])
const dialog=ref(),body=ref(),title=ref(),view=ref(),busy=ref(false),error=ref()
const history=ref([]),current=ref(props.target),field=ref('')
const definition=computed(()=>view.value?.definition)
const outputs=computed(()=>(view.value?.downstream||[]).filter(n=>!field.value||n.fields?.includes(field.value)))
const dimensions=computed(()=>Object.entries(definition.value?.dimensions||{}).map(([k,v])=>k===v?v:k+' → '+v).join('、'))
let pending

async function load(target){
  pending?.abort()
  const ac=pending=new AbortController()
  busy.value=true
  error.value=undefined
  current.value=target
  try{
    const {kind,code,versions}=target
    const result=await metricRequest(props.module,'/lineage',{kind,code,versions},ac.signal)
    if(ac.signal.aborted)return
    view.value=result
    field.value=result.focus.fields?.includes(target.field)?target.field:''
  }catch(e){
    if(!ac.signal.aborted){error.value=e;view.value=undefined}
  }finally{
    if(!ac.signal.aborted){
      busy.value=false
      await nextTick()
      if(body.value)body.value.scrollTop=0
      title.value?.focus({preventScroll:true})
    }
  }
}
function visit(node,up=false){
  if(busy.value)return
  const target={kind:node.kind,code:node.code,field:node.field}
  if(up&&node.kind==='metric')target.versions=view.value.versions
  history.value.push({...current.value,versions:view.value.versions,field:field.value})
  load(target)
}
const back=()=>load(history.value.pop())
onMounted(()=>{dialog.value.showModal();load(props.target)})
onBeforeUnmount(()=>pending?.abort())
</script>
<template>
 <dialog ref="dialog" class="semi-modal lineage" aria-label="口径与血缘" @close="emit('close')" @click.stop>
  <header class="semi-modal-h">
   <button v-if="history.length" type="button" class="op-icon" aria-label="返回上一步" :disabled="busy" @click="back"><i class="fa-solid fa-arrow-left" aria-hidden="true"></i></button>
   <h2 ref="title" tabindex="-1">{{definition?'口径与血缘':view?'模型血缘':'口径与血缘'}}</h2>
   <button class="op-icon ml-auto" type="button" aria-label="关闭" @click="dialog.close()"><i aria-hidden="true" class="fa-solid fa-xmark"></i></button>
  </header>
  <div ref="body" class="semi-modal-b" :aria-busy="busy">
   <div v-if="error" class="feedback" role="alert">
    <span>{{error.status===409?'这次查询引用的口径已变更。请重新确认后再查询。':error.message}}</span>
    <button v-if="error.status===409" type="button" class="minor" @click="load({...current,versions:undefined})">查看最新口径</button>
    <button v-else-if="error.status!==403" type="button" class="minor" @click="load(current)">重试</button>
   </div>
   <p v-else-if="!view" class="feedback" role="status">正在读取口径…</p>
   <section v-else :key="view.focus.kind+view.focus.code" :inert="busy">
    <div v-if="definition" class="meaning">
     <div class="flex items-center flex-wrap gap-2">
      <h3>{{calculation(view)}}</h3><span v-if="view.unit" class="pill">{{view.unit}}</span>
     </div>
     <p v-if="definition.description">{{definition.description}}</p>
     <p v-if="rule(definition)" class="note">{{rule(definition)}}</p>
     <p v-if="definition.filters?.length"><span>固定条件</span><code>{{conditions(definition)}}</code></p>
     <p v-if="dimensions"><span>可用分组</span>{{dimensions}}</p>
     <div v-if="definition.formula" class="sources">
      <span>来源字段</span>
      <button v-for="src in view.sources" :key="fieldName(src)" type="button" class="op" :title="src.name" @click="visit(src)">{{fieldName(src)}}</button>
     </div>
     <details v-else>
      <summary>查看聚合 SQL 示例</summary>
      <CodeBlock :text="sourceSQL(definition)"/>
     </details>
    </div>
    <div class="graph" :class="{model:!definition}" aria-label="直接血缘">
     <div v-if="definition" class="lane">
      <h4>上游来源</h4>
      <button v-for="n in view.upstream" :key="n.code" type="button" class="node" :aria-label="'上游 '+n.name" @click="visit(n,true)">
       <strong>{{n.name}}</strong><small>{{n.field?fieldName(n):n.code}}<template v-if="n.revision"> · v{{n.revision}}</template></small>
      </button>
     </div>
     <i v-if="definition" class="edge" aria-hidden="true"></i>
     <div class="lane">
      <h4>{{definition?'当前指标':'来源模型'}}</h4>
      <div class="node focus">
       <strong>{{view.focus.name}}</strong>
       <small>{{view.focus.code}}<template v-if="view.focus.revision"> · v{{view.focus.revision}}</template></small>
      </div>
      <select v-if="!definition" v-model="field" v-choice aria-label="按来源字段筛选" class="field">
       <option value="">全部字段</option>
       <option v-for="col in view.focus.fields" :key="col" :value="col">{{col}}</option>
      </select>
     </div>
     <i class="edge" aria-hidden="true"></i>
     <div class="lane">
      <h4>下游指标</h4>
      <button v-for="n in outputs" :key="n.code" type="button" class="node" :aria-label="'下游 '+n.name" @click="visit(n)">
       <strong>{{n.name}}</strong>
       <small>{{n.code}} · v{{n.revision}}<template v-if="n.field"> · {{n.field}}</template></small>
      </button>
      <p v-if="!outputs.length" class="none">暂无可见的下游指标</p>
     </div>
    </div>
    <details v-if="view.uses?.length" class="uses">
     <summary>计算任务与 API（{{view.uses.length}}）</summary>
     <div v-for="item in view.uses" :key="item.kind+':'+item.code" class="usage">
      <span>{{usageNames[item.kind]}}</span>
      <div><b>{{item.name}}</b><small>{{item.code}} · v{{item.revision}}</small></div>
      <div class="stamp" :class="{old:item.stale||item.historical}">
       {{item.indirect?'间接引用':'引用'}} v{{item.metricRevision}}<template v-if="item.historical"> · 历史口径</template><template v-if="item.stale"> · 需复核</template>
      </div>
     </div>
    </details>
    <p v-if="busy" role="status">正在读取…</p>
   </section>
  </div>
  <footer v-if="definition&&ask" class="semi-modal-f">
   <button type="button" class="primary" :disabled="busy" @click="emit('ask',metricIntent(view))">
    <i class="fa-solid fa-wand-magic-sparkles" aria-hidden="true"></i>问 AI 小数
   </button>
  </footer>
 </dialog>
</template>
<style scoped>
.lineage{width:780px;--accent:#4c4edb;--muted:#65718a;--line:#e3e7ef;color:#1c2841}
.lineage[open]{display:flex;flex-direction:column;overflow:hidden}
.lineage h2{font-size:16px;font-weight:600;outline:none}
.semi-modal-b{font-size:13px;line-height:1.6;overflow-wrap:anywhere;padding-bottom:20px}
.feedback{min-height:8rem;display:flex;align-items:center;justify-content:center;gap:12px;flex-wrap:wrap}
.meaning{display:grid;gap:6px}
.meaning h3{font-size:16px;font-weight:600}
.meaning p span,.sources span{color:var(--muted);margin-right:12px}
.note,.none,.usage>span{color:var(--muted);font-size:12px}
.sources{display:flex;flex-wrap:wrap;gap:3px 12px;align-items:baseline}
.sources span{margin:0}
.sources button,small,code{font-size:12px;font-family:Consolas,ui-monospace,monospace}
.sources button{min-height:24px;text-decoration:underline;text-decoration-color:#c7c9fa;text-underline-offset:3px;white-space:normal;text-align:left;overflow-wrap:anywhere}
.graph{display:grid;grid-template-columns:minmax(0,1fr) 38px minmax(0,1fr) 38px minmax(0,1fr);align-items:center;border-top:1px solid var(--line);padding-top:15px;margin-top:15px}
.graph.model{grid-template-columns:minmax(0,1fr) 48px minmax(0,1.4fr);border:0;margin:0;padding:0}
.lane{display:grid;gap:7px;min-width:0}
.lane h4{font-size:12px;color:var(--muted)}
.node,.none{display:flex;flex-direction:column;justify-content:center;border:1px solid var(--line);border-radius:8px;padding:9px 12px;min-height:62px;text-align:left;min-width:0}
button.node:hover,.node.focus{border-color:#acaef3;background:#f4f5ff;color:#373ab4}
button.node:hover strong,.sources button:hover{text-decoration:underline}
.node strong{font-weight:600}
.node small,.usage small{display:block;color:var(--muted);font-size:11px;margin-top:2px}
.edge{height:1px;background:#a0abc1;position:relative;margin:26px 6px 0}
.edge:after{content:'';position:absolute;top:-3px;right:0;width:7px;height:7px;border:solid #a0abc1;border-width:1px 1px 0 0;transform:rotate(45deg)}
.none{border-style:dashed;align-items:center}
summary{cursor:pointer;width:fit-content;color:var(--accent);font-size:12px;padding:3px 0}
.code-block{margin-top:6px;max-height:12rem;overflow:auto}
.uses{margin-top:16px}
.uses summary{font-size:13px;color:#36445b;font-weight:600}
.usage{display:grid;grid-template-columns:6.4em minmax(0,1fr) auto;gap:12px;align-items:center;border-top:1px solid var(--line);padding:8px 0}
.stamp{color:var(--muted);font-size:12px}
.old{color:#995307}
.semi-modal-f{border-top:1px solid var(--line);padding-block:12px}
.lineage :is(button,summary):focus-visible{outline:2px solid var(--accent);outline-offset:2px}
@media(max-width:640px){
 .graph,.graph.model{grid-template-columns:minmax(0,1fr)}
 .edge{width:15px;justify-self:center;margin:14px 0 11px;transform:rotate(90deg)}
 .node,.none{min-height:44px;padding:7px 10px}
 .lane{gap:5px}
 .usage{grid-template-columns:5.8em minmax(0,1fr);gap:3px}
 .stamp{grid-column:2}
}
</style>
