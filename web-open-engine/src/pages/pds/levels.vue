<!--
[INPUT]: PDS 可授权模型、字段和标签目录。
[OUTPUT]: 使用配置中的数据源。未声明等级的标签显示未分级。按等级、类型、名称或编码筛选，进入对应授权页面。
[POS]: 安全中心展示元数据等级。等级不授予查询权。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import { computed, ref, watch } from 'vue'
import { tables, fieldCatalog, labels } from '../../modules/pds/access.js'

const grades = { F1:'公共', F2:'受限', F3:'敏感', F4:'高敏' }
const links = { 模型:'modelAccess', 字段:'fieldAccess', 标签:'tagAccess' }
const catalog = [
  ...tables.map(([name,code,source,,,level]) => ({type:'模型',name,code,source,level})),
  ...fieldCatalog.map(({model,code,field,name,level,masked}) =>
    ({type:'字段',name,code:code+'.'+field,source:model,level,masked})),
  ...labels.map(([name,code]) => ({type:'标签',name,code,level:'未分级'}))
]
const term = ref(''), grade = ref(''), type = ref('')
const page = ref(1), size = ref(10)
const matches = computed(() => catalog.filter(r => (!type.value || type.value === r.type) &&
  [r.code,r.name,r.source].join(' ').toLowerCase().includes(term.value.trim().toLowerCase())))
const rows = computed(() => matches.value.filter(r => !grade.value || r.level === grade.value))
const visible = computed(() => rows.value.slice((page.value-1)*size.value,page.value*size.value))
watch([term,type,grade], () => { page.value=1 })
function reset() { term.value=grade.value=type.value='' }
</script>
<template>
  <main id="main" class="px-4 sm:px-6 pb-8 space-y-4">
    <PageHeader title="数据分级" desc="按模型、字段和标签查看分级。所有等级都需要单独授权，字段等级不低于模型等级。"/>
    <nav class="grid grid-cols-2 lg:grid-cols-4 gap-3" aria-label="按数据等级筛选">
      <button v-for="(label,key) of grades" :key="key" class="panel flex items-center gap-2 grade"
        :class="key" :aria-pressed="grade===key" @click="grade=grade===key?'':key">
        <b>{{ key }}</b>{{ label }}<span class="ml-auto">{{ matches.filter(r=>r.level===key).length }} 项</span>
      </button>
    </nav>
    <section class="panel ledger flex flex-col">
      <div class="flex items-center flex-wrap gap-2 mb-3">
        <h2 class="font-semibold mr-auto">{{ grade || '全部等级' }} · {{ rows.length }} 项</h2>
        <label class="search-box"><i class="fa-solid fa-magnifying-glass"></i>
          <input type="search" aria-label="搜索分级资源" placeholder="搜索名称、编码或归属" v-model="term"/>
        </label>
        <select class="control" aria-label="资源类型" v-choice v-model="type">
          <option value="">全部类型</option>
          <option v-for="(_,key) in links" :key="key">{{ key }}</option>
        </select>
        <button class="minor" @click="reset">重置</button>
      </div>
      <div class="overflow-x-auto">
        <table class="semi-table">
          <thead><tr><th>名称</th><th>编码</th><th>类型</th><th>归属</th><th>等级</th><th>操作</th></tr></thead>
          <tbody>
            <tr v-for="r in visible" :key="r.type+r.code">
              <td>{{ r.name }}</td><td><code>{{ r.code }}</code></td><td>{{ r.type }}</td><td>{{ r.source || '未划分' }}</td>
              <td><span class="pill">{{ r.level }}</span></td>
              <td>
                <a v-if="r.masked" class="op mr-2" href="#/masking">脱敏说明</a>
                <a class="op" :href="'#/'+links[r.type]">{{ r.type }}权限</a>
              </td>
            </tr>
          </tbody>
        </table>
        <EmptyState v-if="!rows.length" :text="catalog.length ? '没有匹配的资源' : '当前环境暂无可授权资源'"><button v-if="catalog.length" class="minor" @click="reset">清空筛选</button></EmptyState>
      </div>
      <Pager v-model:page="page" v-model:size="size" :total="rows.length" />
    </section>
  </main>
</template>
<style scoped>
.grade { border: 1px solid transparent; padding: 1rem; }
.grade:hover, .grade[aria-pressed="true"] { background: #f4f5ff; border-color: #6366f1; }
.grade b { font-size: 1.15rem; }
.F1 b { color: #047857; }
.F2 b { color: #0369a1; }
.F3 b { color: #b45309; }
.F4 b { color: #be123c; }
</style>
