<!--
[INPUT]: 层级目录、兼容的最细层级、选择草稿和查询或发布模式。
[OUTPUT]: 选择关系、默认层级和最细下钻范围。按名称指出限制钻取的指标与层级版本变更。
[POS]: 指标预览与查询共用。预计算和 API 只开放选定范围。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import {labels} from '../../store/catalog.js'
const name=code=>labels.find(([,key])=>key===code)?.[0]||code
const props=defineProps({options:Array,choice:Object,selection:Object,analysis:Boolean})
const emit=defineEmits(['change'])
function choose(code) {
  const opt=props.options.find(h=>h.code===code)
  emit('change',opt?{code,revision:opt.revision,level:opt.levels.at(-1).code,finest:''}:{})
}
function setLimit(code){
  const h=props.selection
  const min=code?h.levels.findIndex(l=>l.code===code):h.floor
  const level=h.levels.slice(min).some(l=>l.code===props.choice.level)?props.choice.level:h.levels[min].code
  emit('change',{...props.choice,level,finest:code})
}
</script>
<template>
 <section v-if="options.length||choice.code" class="space-y-3 border-b border-slate-100 pb-4">
  <div class="flex flex-wrap items-center gap-2">
   <strong>关系层级</strong>
   <InfoTip text="选择层级后，从根层到当前层的编码都会显示。系统按目标层级重算，支持上卷和按行下钻。"/>
   <div class="min-w-0 max-w-full">
    <select v-choice class="field" aria-label="关系层级" :value="choice.code||''" @change="choose($event.target.value)">
     <option value="">不使用层级</option>
     <option v-if="choice.code&&!options.some(h=>h.code===choice.code)" :value="choice.code">{{choice.code}}（已失效）</option>
     <option v-for="h in options" :key="h.code" :value="h.code">{{h.name}} · v{{h.revision}}{{h.error?'（不兼容）':''}}</option>
    </select>
   </div>
   <div v-if="!analysis&&selection?.allowed" class="flex flex-wrap gap-2 items-center sm:ml-auto min-w-0">
    <span class="text-slate-500 text-xs">最细开放到</span>
    <div class="min-w-0 max-w-full">
     <select v-choice class="field" :value="choice.finest||''" aria-label="最细开放层级" @change="setLimit($event.target.value)">
      <option value="">最细可用 · {{selection.levels[selection.floor].name}}</option>
      <option v-if="choice.finest&&!selection.levels.slice(selection.floor).some(l=>l.code===choice.finest)" :value="choice.finest">{{choice.finest}}（不兼容）</option>
      <option v-for="l in selection.levels.slice(selection.floor).reverse()" :key="l.code" :value="l.code">{{l.name}}</option>
     </select>
    </div>
   </div>
  </div>
  <template v-if="selection?.allowed">
   <div class="flex flex-wrap gap-1.5 items-center" role="group" :aria-label="analysis?'起始层级':'默认层级'">
    <span class="text-xs text-slate-500 mr-1">{{analysis?'起始层级':'默认层级'}}</span>
    <template v-for="(l,i) in selection.levels.slice().reverse()" :key="l.code">
     <i v-if="i" class="fa-solid fa-angle-right text-xs text-slate-400" aria-hidden="true"></i>
     <button type="button" :aria-pressed="l.code===choice.level" class="level-button max-w-full truncate"
        :disabled="i>=selection.allowed.length" :title="l.code" @click="emit('change',{...choice,level:l.code})">{{l.name}}</button>
    </template>
   </div>
   <p v-if="selection.floor" class="text-xs text-amber-800">指标 {{selection.limiting.map(name).join('、')}} 最细到{{selection.levels[selection.floor].name}}，不能拆分给下级。</p>
   <p v-if="choice.revision&&choice.revision!==selection.revision" class="text-xs text-amber-800">层级由 v{{choice.revision}} 变更为 v{{selection.revision}}，请核对后再提交。</p>
  </template>
  <p v-if="selection?.error" role="alert" class="text-rose-600 text-xs">{{selection.error}}</p>
 </section>
</template>

<style scoped>
.level-button{background:#f2f4f9;color:#40506b;font-size:13px;padding:5px 13px;border-radius:6px}
.level-button[aria-pressed=true]{background:#ebeaff;color:var(--metric-accent);font-weight:600}
.level-button:hover:not(:disabled){box-shadow:inset 0 0 0 1px #adaff7}
.level-button:disabled{opacity:.48;text-decoration:line-through}
</style>
