<!--
[INPUT]: resources 提供在线会话列与样例。
[OUTPUT]: 在线会话检索与业务操作。
[POS]: PDS 路由内容，导航和顶部搜索由 App 提供。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import {ref,watch} from 'vue'
const enabled=ref(JSON.parse(localStorage.getItem('pda.auth')||'[true,true,true]'))
watch(enabled,v=>localStorage.setItem('pda.auth',JSON.stringify(v)),{deep:true})
import DataList from "../DataList.vue"
import {resources} from "../resources"
import {ui} from "../workspace"
</script>
<template>
<main id="main" class="px-4 sm:px-6 pb-8 space-y-5">
 <div class="panel flex flex-wrap gap-3 items-center"><i aria-hidden="true" class="fa-solid fa-shield-halved rounded-2xl p-4 bg-brand-50 text-brand-600"></i><div class="mr-auto"><p class="text-xs text-slate-500">在线会话 · 本地演示</p><h1 class="text-2xl font-semibold">统一认证</h1><p class="text-sm text-slate-500 mt-1">账号登录、单点登录、查看和结束会话。</p></div></div>
<section id="methods" class="grid grid-cols-1 md:grid-cols-3 gap-4">
        <div class="relative overflow-hidden rounded-[28px] bg-brand-500 text-white p-5 shadow-lg shadow-brand-500/25">
          <div class="pointer-events-none absolute -right-8 -bottom-10 w-32 h-32 rounded-full border-[18px] border-white/10"></div>
          <div class="flex items-center justify-between"><span class="w-11 h-11 rounded-2xl bg-white text-brand-500 flex items-center justify-center"><i aria-hidden="true" class="fa-solid fa-building-shield"></i></span><button role="switch" @click.stop="enabled[0]=!enabled[0]" :aria-checked="enabled[0]" aria-label="企业单点登录" class="w-11 h-6 rounded-full relative" :class="enabled[0]?'bg-emerald-400':'bg-slate-400'"><span class="absolute top-1 w-4 h-4 rounded-full bg-white" :class="enabled[0]?'right-1':'left-1'"></span></button></div>
          <div class="mt-4 font-semibold text-lg">企业 SSO 单点登录</div>
          <div class="text-xs text-white/75 mt-1">OIDC · 统一身份平台 · 主登录方式</div>
        </div>
        <div class="rounded-[28px] bg-white p-5 shadow-sm">
          <div class="flex items-center justify-between"><span class="w-11 h-11 rounded-2xl bg-aqua-400 text-white flex items-center justify-center"><i aria-hidden="true" class="fa-solid fa-key"></i></span><button role="switch" @click.stop="enabled[1]=!enabled[1]" :aria-checked="enabled[1]" aria-label="账号登录" class="w-11 h-6 rounded-full relative" :class="enabled[1]?'bg-emerald-400':'bg-slate-400'"><span class="absolute top-1 w-4 h-4 rounded-full bg-white" :class="enabled[1]?'right-1':'left-1'"></span></button></div>
          <div class="mt-4 font-semibold text-lg text-slate-900">账号密码</div>
          <div class="text-xs text-slate-500 mt-1">仅限运维与外包账号 · 90 日强制改密</div>
        </div>
        <div class="rounded-[28px] bg-white p-5 shadow-sm">
          <div class="flex items-center justify-between"><span class="w-11 h-11 rounded-2xl bg-coral-500 text-white flex items-center justify-center"><i aria-hidden="true" class="fa-solid fa-mobile-screen-button"></i></span><button role="switch" @click.stop="enabled[2]=!enabled[2]" :aria-checked="enabled[2]" aria-label="双因素认证" class="w-11 h-6 rounded-full relative" :class="enabled[2]?'bg-emerald-400':'bg-slate-400'"><span class="absolute top-1 w-4 h-4 rounded-full bg-white" :class="enabled[2]?'right-1':'left-1'"></span></button></div>
          <div class="mt-4 font-semibold text-lg text-slate-900">双因素认证</div>
          <div class="text-xs text-slate-500 mt-1">访问 F3/F4 数据或导出时强制验证</div>
        </div>
      </section>

 <DataList v-bind="resources.auth"/>
</main>
</template>
