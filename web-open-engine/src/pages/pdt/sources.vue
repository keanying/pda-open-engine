<!--
[INPUT]: StarCatalog 按会话环境读取 StarRocks 目录。以下为个人目录。resources 定义数据源字段。mock/catalog 计算引用数。SourceExplorer 浏览模型。
[OUTPUT]: 联机环境优先显示共享资产。个人视图提供以下操作。新增或点击数据源后，按数据阅览、DDL、下游依赖、标签的顺序展示模型内容。
[POS]: PDT 数据源管理页。模型和标签详情关闭后恢复浏览位置。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import StarCatalog from '../../modules/pdt/StarCatalog.vue'
import {source as catalogSource} from '../../store/catalog.js'
import {ref as toggleRef} from 'vue'
const personalView=toggleRef(false)
import {ref,watch} from 'vue'
import DataList from "../../components/data/DataList.vue"
import ModelDetail from "../../modules/pdt/ModelDetail.vue"
import TagDetail from "../../modules/pdt/TagDetail.vue"
import SourceExplorer from "../../modules/pdt/SourceExplorer.vue"
import {resources} from "../../mock/resources"
import {list} from "../../store/ledger"
import {sourceRefs} from "../../mock/catalog"
import {go} from "../../store/workspace"
const res=resources.sources
const refIndex=res.columns.indexOf('引用数')
const display=(v,i)=>i===refIndex?String(sourceRefs(v[0]).length):undefined
const open=ref(''),model=ref(''),tag=ref(''),fresh=ref(false)
// 详情抽屉显示时收起原生弹窗，保留浏览组件中的数据源、模型和页签。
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
<StarCatalog v-if="catalogSource.starrocks&&!personalView" page="sources" @personal="personalView=true"/>
<main v-else id="main" class="px-4 sm:px-6 pb-8 space-y-4">
 <button v-if="catalogSource.starrocks" type="button" class="op" @click="personalView=false"><i class="fa-solid fa-arrow-left mr-2" aria-hidden="true"></i>返回 StarRocks 共享目录</button>
 <PageHeader title="数据源管理" desc="登记来源。在模型管理中同步当前环境已配置的表。点击数据源选择模型，默认打开数据阅览。可切换至 DDL、下游依赖和标签。"/>
 <DataList v-bind="res" :display="display" :on-open="v=>open=v[0]" :active="open"/>
 <SourceExplorer v-if="open||hold" :source="open||hold" :suspended="!!hold" :fresh="fresh" @close="open='';if(!hold)fresh=false" @open-model="detail('m',$event)" @open-tag="detail('t',$event)" @go="go"/>
 <ModelDetail v-if="model" :model="model" @close="model='';back()"/>
 <TagDetail v-if="tag" :name="tag" @close="tag='';back()" @open-model="model=$event;tag=''"/>
</main>
</template>
