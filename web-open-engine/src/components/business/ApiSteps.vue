<!--
[INPUT]: 当前步骤、流程状态（新建/编辑、已到达步骤）和步骤就绪条件。
[OUTPUT]: API 创建流程头部：接口名称与模式、六步步骤条、上一步 / 保存草稿 / 下一步。
         新建时只能进入已到达的步骤，已完成步骤可回溯修改；编辑已有 API 时可自由跳转任意步骤。
[POS]: PDD 选择来源、请求配置、参数编排、复杂参数、返回配置、接口调试、发布页共用。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import {computed,ref} from 'vue'
import {ui,go,flow,steps} from '../../store/workspace'
const props=defineProps({current:String,ready:{type:Boolean,default:true},desc:String})
const index=computed(()=>steps.findIndex(([k])=>k===(props.current==='nested'?'api':props.current)))
const name=computed(()=>flow.name||'未命名接口')
const state=i=>i===index.value?'current':flow.mode==='edit'||i<flow.reach?'done':i===flow.reach?'open':'locked'
const saved=ref('')
function open(i){if(state(i)!=='locked')go(steps[i][0])}
function next(){
 if(!props.ready)return
 flow.reach=Math.max(flow.reach,index.value+1)
 go(steps[index.value+1][0])
}
function save(){
 ui.save({name:name.value,kind:'API 草稿',page:steps[index.value][0],detail:steps[index.value][1],status:'草稿'})
 saved.value='已保存 '+new Date().toTimeString().slice(0,5)
}
</script>
<template>
<section class="api-steps space-y-3">
 <div class="flex flex-wrap items-center gap-2">
  <h1 class="text-xl font-semibold text-slate-900 truncate">{{name}}</h1>
  <span class="pill" :class="flow.mode==='new'?'':'!bg-emerald-50 !text-emerald-700'">{{flow.mode==='new'?'新建 · 草稿':'编辑已有 API'}}</span>
  <InfoTip v-if="desc" :text="desc"/>
  <div class="ml-auto flex flex-wrap items-center gap-2">
   <span v-if="saved" role="status" class="text-xs text-slate-400">{{saved}}</span>
   <a v-if="flow.mode==='edit'" href="#/endpoints" class="minor">返回 API 目录</a>
   <button class="minor" @click.stop="save">保存草稿</button>
   <button v-if="index>0" class="minor" @click.stop="go(steps[index-1][0])"><i aria-hidden="true" class="fa-solid fa-arrow-left mr-1.5"></i>上一步</button>
   <button v-if="index<steps.length-1" class="primary" :disabled="!ready" :title="ready?'':'请先完成本步骤的必填项'" @click.stop="next">下一步：{{steps[index+1][1]}}<i aria-hidden="true" class="fa-solid fa-arrow-right ml-1.5"></i></button>
  </div>
 </div>
 <ol class="panel !p-2 grid grid-cols-3 md:grid-cols-6 gap-1.5" aria-label="API 创建步骤">
  <li v-for="([key,label],i) in steps" :key="key">
   <button class="step w-full" :class="'step-'+state(i)" :disabled="state(i)==='locked'" :aria-current="state(i)==='current'?'step':undefined"
    :title="state(i)==='locked'?'完成前面的步骤后可进入':label" @click.stop="open(i)">
    <span class="step-dot"><i v-if="state(i)==='done'" aria-hidden="true" class="fa-solid fa-check"></i><i v-else-if="state(i)==='locked'" aria-hidden="true" class="fa-solid fa-lock"></i><template v-else>{{i+1}}</template></span>
    <span class="truncate">{{label}}</span>
   </button>
  </li>
 </ol>
</section>
</template>
