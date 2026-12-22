<!--
[INPUT]: resources 提供标签列与样例。
[OUTPUT]: 标签（指标）列表：五类标签的新建入口、检索筛选；点击标签打开详情抽屉（口径、规则、血缘、版本）；提交审核、发布、停用等状态流转在这里完成（原「生命周期」）。从模型字段新建的标签也在这里出现；来源模型异常的标签在名称后标「暂停计算 / 需修改口径 / 停止计算」。
[POS]: PDT 路由内容，导航和顶部搜索由 App 提供。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import {ref} from 'vue'
import DataList from "../../components/business/DataList.vue"
import TagDetail from "../../components/business/TagDetail.vue"
import ModelDetail from "../../components/business/ModelDetail.vue"
import {resources} from "../../mock/resources"
import {tagIssue} from "../../mock/catalog"
// 来源模型异常的标签在名称后标「暂停计算」等
const flagFor=v=>{const t=tagIssue(v[0]);return t?(t.includes('需修改口径')?'需修改口径':t.includes('停止')?'停止计算':'暂停计算'):''}
const tag=ref(''),model=ref('')
</script>
<template>
<main id="main" class="px-4 sm:px-6 pb-8 space-y-4">
 <PageHeader title="标签定义" desc="标签就是指标。新建或复制标签、记录口径；提交审核、发布、停用都在这里完成。点击标签查看口径、血缘和版本。"/>
 <DataList v-bind="resources.definition" :on-open="v=>tag=v[0]" :active="tag" :flag-for="flagFor"/>
 <TagDetail v-if="tag" :name="tag" @close="tag=''" @open-model="model=$event;tag=''"/>
 <ModelDetail v-if="model" :model="model" @close="model=''"/>
</main>
</template>
