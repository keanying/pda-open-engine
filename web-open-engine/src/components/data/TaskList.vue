<!--
[INPUT]: 资源标识、任务类型与该条记录的执行日志。
[OUTPUT]: 任务列表 + 右侧执行日志：点击任务名称在列表右侧打开日志，高亮当前行。状态使用原记录。
[POS]: 任务中心、标签计算、PDQ 历史与任务共用。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import {ref,computed} from 'vue'
import DataList from './DataList.vue'
import TaskLog from './TaskLog.vue'
import {resources} from '../../mock/resources'
import {list} from '../../store/ledger'
const props=defineProps({source:String,kind:String})
const res=resources[props.source]
const open=ref('')
const entry=computed(()=>list(props.source,res.seed).find(r=>r.values[0]===open.value))
const row=computed(()=>entry.value?.values)
const col=re=>res.columns.findIndex(c=>re.test(c))
const kind=computed(()=>props.kind||row.value?.[col(/类型/)]||'计算')
const status=computed(()=>row.value?.[col(/状态/)])
</script>
<template>
<div class="grid gap-4 items-start" :class="row?'xl:grid-cols-[minmax(0,1fr)_minmax(0,1.1fr)]':''">
 <DataList v-bind="res" :on-open="v=>open=open===v[0]?'':v[0]" :active="open"/>
 <TaskLog v-if="row" :lines="entry.log" class="xl:sticky xl:top-4 h-[min(640px,calc(100vh-8rem))]" :name="row[0]" :kind="kind" :status="status" @close="open=''"/>
</div>
</template>
