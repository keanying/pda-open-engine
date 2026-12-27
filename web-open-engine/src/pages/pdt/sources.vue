<!--
[INPUT]: resources 提供数据源列与样例；mock/catalog 提供数据源的表与被引用关系。
[OUTPUT]: 数据源列表（引用数按实际引用计算，含创建人、创建时间）；新增数据源后自动打开数据源浏览小窗（SourceExplorer），点击数据源也打开：数据源 → 数据模型 → DDL / 数据阅览 / 下游依赖 / 指标；可继续打开模型详情或标签详情。
[POS]: PDT 路由内容，导航和顶部搜索由 App 提供；新表采集后出现在模型管理（未划分）。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import {ref,watch} from 'vue'
import DataList from "../../components/business/DataList.vue"
import ModelDetail from "../../components/business/ModelDetail.vue"
import TagDetail from "../../components/business/TagDetail.vue"
import SourceExplorer from "../../components/business/SourceExplorer.vue"
import {resources} from "../../mock/resources"
import {list} from "../../store/ledger"
import {sourceRefs} from "../../mock/catalog"
import {go} from "../../store/workspace"
const res=resources.sources
const refIndex=res.columns.indexOf('引用数')
const display=(v,i)=>i===refIndex?String(sourceRefs(v[0]).length):undefined
const open=ref(''),model=ref(''),tag=ref(''),fresh=ref(false)
// 抽屉在模态窗之下：打开模型 / 标签详情时先收起浏览小窗，关闭详情后恢复
const hold=ref('')
const detail=(k,v)=>{hold.value=open.value;open.value='';(k==='m'?model:tag).value=v}
// 延后一拍恢复：用 Esc 关闭抽屉时，同一次按键不能把刚恢复的模态窗也关掉
const back=()=>setTimeout(()=>{if(!model.value&&!tag.value&&hold.value){open.value=hold.value;hold.value=''}},0)
// 新增数据源后自动打开数据源浏览小窗，选中新数据源
const rows=list('sources',res.seed)
let known=new Set(rows.map(r=>r.id))
watch(()=>rows.length,()=>{const added=rows.find(r=>!known.has(r.id));known=new Set(rows.map(r=>r.id));if(added){fresh.value=true;open.value=added.values[0]}})
</script>
<template>
<main id="main" class="px-4 sm:px-6 pb-8 space-y-4">
 <PageHeader title="数据源管理" desc="登记来源、测试连接、采集元数据。新增或点击数据源打开浏览小窗：数据源 → 数据模型 → DDL、数据阅览、下游依赖和指标。"/>
 <DataList v-bind="res" :display="display" :on-open="v=>open=v[0]" :active="open"/>
 <SourceExplorer v-if="open" :source="open" :fresh="fresh" @close="open='';if(!hold)fresh=false" @open-model="detail('m',$event)" @open-tag="detail('t',$event)" @go="go"/>
 <ModelDetail v-if="model" :model="model" @close="model='';back()"/>
 <TagDetail v-if="tag" :name="tag" @close="tag='';back()" @open-model="model=$event;tag=''"/>
</main>
</template>
