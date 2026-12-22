<!--
[INPUT]: API 创建流程状态（来源、接口名称）。
[OUTPUT]: 创建流程第 1 步：选择数据来源，填写接口名称、所属目录与说明，显示从资产发起时引用的资产；编辑已有 API 时来源只读。
[POS]: PDD 路由内容，由 API 目录的「新建 API」或各模块的「创建 API」进入。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import {watch,computed} from 'vue'
import ApiSteps from "../../components/business/ApiSteps.vue"
import {flow,ui,apiDirs,dirTree} from "../../store/workspace"
// 所属目录随名称记录到 API 目录分组，保存或发布后的 API 出现在对应目录
watch(()=>[flow.name,flow.dir],([name,dir])=>{if(!name)return;if(dir)apiDirs.map[name]=dir;else delete apiDirs.map[name]})
const sources=[
 ['标签','fa-tags','bg-brand-500','选择口径兼容的指标、维度与筛选，保留标签版本'],
 ['数据模型','fa-table-cells','bg-aqua-400','选择输出字段、过滤条件和排序，明细或汇总'],
 ['自定义 SQL','fa-code','bg-slate-800','编写只读查询，标记参数槽位，确认返回列'],
 ['PDQ 查询方案','fa-regular fa-bookmark','bg-coral-500','复制定义生成草稿，不复制结果与个人权限']
]
const ready=computed(()=>!!flow.source&&!!flow.name.trim())
</script>
<template>
<main id="main" class="px-4 sm:px-6 pb-8 space-y-4">
 <ApiSteps current="source" :ready="ready" desc="选择 API 的数据来源并命名。新建时按步骤推进，已完成的步骤可随时回到上一步修改。"/>
 <section class="panel space-y-5">
  <div>
   <h2 class="font-semibold text-slate-900">数据来源<span class="ml-1 text-coral-500">*</span></h2>
   <p v-if="flow.mode==='edit'" class="mt-1 text-xs text-slate-400">已有 API 的来源不可更改；如需更换来源，请新建 API。</p>
   <p v-else-if="ui.asset" class="mt-2 inline-flex items-center gap-2 text-xs text-slate-500">引用资产<span class="pill">{{ui.asset}}</span><button class="text-brand-600 hover:text-brand-700" @click.stop="ui.asset=''">不引用</button></p>
   <div class="mt-3 grid grid-cols-1 sm:grid-cols-2 xl:grid-cols-4 gap-3" role="radiogroup" aria-label="数据来源">
    <button v-for="[label,icon,bg,desc] in sources" :key="label" role="radio" :aria-checked="flow.source===label" :disabled="flow.mode==='edit'&&flow.source!==label"
     class="relative text-left rounded-xl p-4 ring-1 transition disabled:opacity-40 disabled:cursor-not-allowed" :class="flow.source===label?'ring-2 ring-brand-500 bg-brand-50/60':'ring-slate-200 hover:ring-brand-200'" @click.stop="flow.mode==='new'&&(flow.source=label)">
     <i v-if="flow.source===label" aria-hidden="true" class="fa-solid fa-circle-check absolute right-3 top-3 text-brand-500"></i>
     <span class="w-10 h-10 rounded-xl text-white flex items-center justify-center" :class="bg"><i aria-hidden="true" class="fa-solid" :class="icon"></i></span>
     <div class="mt-3 font-semibold text-slate-900">基于{{label}}</div><div class="text-xs text-slate-500 mt-1">{{desc}}</div>
    </button>
   </div>
  </div>
  <div class="grid grid-cols-1 lg:grid-cols-3 gap-4">
   <label class="block text-sm"><span class="font-medium text-slate-700">接口名称<span class="ml-1 text-coral-500">*</span></span><input v-model="flow.name" class="field mt-1.5" placeholder="例如：门店销售汇总接口" maxlength="40"></label>
   <label class="block text-sm"><span class="font-medium text-slate-700">所属目录</span><select v-model="flow.dir" class="field mt-1.5"><option value="">未分组</option><option v-for="d in dirTree()" :key="d.path" :value="d.path">{{'\u3000'.repeat(d.depth)+d.name}}</option></select></label>
   <label class="block text-sm"><span class="font-medium text-slate-700">接口说明</span><input class="field mt-1.5" placeholder="调用方能看到的用途说明，选填"></label>
  </div>
 </section>
</main>
</template>
