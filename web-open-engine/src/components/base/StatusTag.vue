<!--
[INPUT]: 状态文字。
[OUTPUT]: Semi 风格的圆角状态标签，按语义着色并带前置图标。
[POS]: 列表、记录表和标签目录共用的状态展示。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import {computed} from 'vue'
const props=defineProps({text:String})
const tones=[
 ['danger',/失败|异常|停用|驳回|吊销|下线|离线|告警|过期|拒绝|锁定|不可用/],
 ['success',/已发布|启用|正常|成功|已通过|通过|生效|已读|在线|有效|已确认|已订阅|已续期|已轮换|已共享|可用|已完成|完成/],
 ['warning',/待确认/],
 ['info',/运行中|进行|审批中|审核中|测试中|处理中|待|未读|排队|采集/],
 ['warning',/草稿|即将|部分|误报/],
]
const meta={success:['fa-circle-check','bg-emerald-50 text-emerald-700'],info:['fa-clock','bg-sky-50 text-sky-700'],warning:['fa-circle-exclamation','bg-amber-50 text-amber-700'],danger:['fa-circle-xmark','bg-rose-50 text-rose-600'],neutral:['fa-circle-minus','bg-slate-100 text-slate-500']}
const tone=computed(()=>tones.find(([,re])=>re.test(props.text||''))?.[0]||'neutral')
</script>
<template>
<span class="inline-flex items-center gap-1 h-6 px-2 rounded-full text-xs whitespace-nowrap" :class="meta[tone][1]" :data-tone="tone"><i aria-hidden="true" class="fa-solid text-10" :class="meta[tone][0]"></i>{{text||'—'}}</span>
</template>
