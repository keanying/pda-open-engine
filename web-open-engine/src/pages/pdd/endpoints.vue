<!--
[INPUT]: resources 提供 API 列与样例，workspace 提供 API 目录分组，mock/apis 提供请求与返回规格。
[OUTPUT]: API 目录：左侧分组树（全部 / 目录 / 未分组，可新建和删除目录），右侧按目录筛选的 API 列表；
         新建 API 进入创建流程并带上当前目录，点击接口名称查看请求参数与返回字段。
[POS]: PDD 路由内容，导航和顶部搜索由 App 提供。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import {ref,computed,nextTick} from 'vue'
import DataList from "../../components/business/DataList.vue"
import ApiDetail from "../../components/business/ApiDetail.vue"
import {resources} from "../../mock/resources"
import {list} from "../../store/ledger"
import {apiDirs,startFlow} from "../../store/workspace"
const detail=ref(null)
const rows=list('endpoints',resources.endpoints.seed)
const UNGROUPED='__none'
const current=ref('')
const dirOf=name=>apiDirs.list.includes(apiDirs.map[name])?apiDirs.map[name]:UNGROUPED
const count=dir=>rows.filter(r=>!dir||dirOf(r.values[0])===dir).length
const scope=computed(()=>{const dir=current.value;return dir?values=>dirOf(values[0])===dir:null})
const title=computed(()=>current.value===UNGROUPED?'未分组':current.value||'全部 API')
// 新建目录：行内输入，回车确认，Esc 取消
const adding=ref(false),draft=ref(''),error=ref(''),input=ref()
async function add(){adding.value=true;draft.value='';error.value='';await nextTick();input.value?.focus()}
function confirm(){
 const name=draft.value.trim()
 if(!name)return error.value='请输入目录名称'
 if(apiDirs.list.includes(name))return error.value='目录已存在'
 apiDirs.list.push(name);current.value=name;adding.value=false
}
function remove(dir){
 if(!confirmDelete(dir))return
 apiDirs.list=apiDirs.list.filter(d=>d!==dir)
 for(const k of Object.keys(apiDirs.map))if(apiDirs.map[k]===dir)delete apiDirs.map[k]
 if(current.value===dir)current.value=''
}
const confirmDelete=dir=>count(dir)===0||window.confirm(`删除目录「${dir}」？其中 ${count(dir)} 个 API 将移到未分组。`)
const create=()=>startFlow('new',{dir:current.value===UNGROUPED?'':current.value})
</script>
<template>
<main id="main" class="px-4 sm:px-6 pb-8 space-y-4">
 <PageHeader title="API 目录" desc="按目录管理 API，把标签、模型、SQL 或查询方案发布为可订阅、可监控的 API。首版仅内网提供服务。点击接口名称查看请求参数与返回字段。"/>
 <SideLayout title="API 分组" width="240px" :count="apiDirs.list.length">
  <template #side>
   <nav class="space-y-0.5" aria-label="API 分组">
    <button class="dir-item" :class="{on:current===''}" @click.stop="current=''"><i aria-hidden="true" class="fa-solid fa-layer-group w-4"></i><span class="flex-1 truncate text-left">全部 API</span><small>{{count('')}}</small></button>
    <div v-for="dir in apiDirs.list" :key="dir" class="group relative">
     <button class="dir-item pr-8" :class="{on:current===dir}" @click.stop="current=dir"><i aria-hidden="true" class="w-4" :class="current===dir?'fa-solid fa-folder-open':'fa-regular fa-folder'"></i><span class="flex-1 truncate text-left">{{dir}}</span><small class="group-hover:invisible">{{count(dir)}}</small></button>
     <button class="op-icon absolute right-1 top-1/2 -translate-y-1/2 opacity-0 group-hover:opacity-100 focus-visible:opacity-100" :aria-label="'删除目录 '+dir" :title="'删除目录 '+dir" @click.stop="remove(dir)"><i aria-hidden="true" class="fa-regular fa-trash-can text-xs"></i></button>
    </div>
    <button v-if="count(UNGROUPED)" class="dir-item" :class="{on:current===UNGROUPED}" @click.stop="current=UNGROUPED"><i aria-hidden="true" class="fa-regular fa-folder w-4 text-slate-300"></i><span class="flex-1 truncate text-left text-slate-500">未分组</span><small>{{count(UNGROUPED)}}</small></button>
   </nav>
   <form v-if="adding" class="mt-2" @submit.prevent="confirm" @click.stop>
    <input ref="input" v-model="draft" class="field !mt-0" placeholder="目录名称" maxlength="20" aria-label="新目录名称" @keydown.esc="adding=false">
    <p v-if="error" role="alert" class="mt-1 text-xs text-coral-500">{{error}}</p>
    <div class="mt-2 flex gap-2"><button class="primary">确定</button><button type="button" class="minor" @click="adding=false">取消</button></div>
   </form>
   <button v-else class="mt-2 w-full h-8 rounded-md border border-dashed border-slate-300 text-xs text-slate-500 hover:border-brand-300 hover:text-brand-600" @click.stop="add"><i aria-hidden="true" class="fa-solid fa-folder-plus mr-1.5"></i>新建目录</button>
  </template>
  <DataList class="lg:h-full" v-bind="resources.endpoints" :title="title" create-text="新建 API" :scope="scope" :on-open="row=>detail=row" :on-create="create"/>
 </SideLayout>
 <ApiDetail v-if="detail" :row="detail" @close="detail=null"/>
</main>
</template>
