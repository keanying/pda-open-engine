<!--
[INPUT]: UX Pilot 的发布与版本设计和工作区交互。
[OUTPUT]: 发布与版本页面。
[POS]: PDD 路由内容，导航和顶部搜索由 App 提供。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import {ref} from 'vue'
import {ui} from '../workspace'
const notify=ref(true)
const version=ref(localStorage.getItem('pda.version')||'v3')
const dialog=ref(),target=ref('')
function select(v){target.value=v;dialog.value.showModal()}
function publish(){
 version.value=target.value
 localStorage.setItem('pda.version',version.value)
 ui.save({name:'会员标签画像',kind:'版本变更',page:'release',detail:version.value+(notify.value?' · 已模拟通知订阅应用':''),status:version.value==='已下线'?'已下线':'已发布'})
 dialog.value.close()
}
</script>
<template>
<main id="main" class="flex-1 w-full max-w-[1440px] mx-auto px-4 sm:px-6 pb-8 pt-2 space-y-5">
      <section id="page-head" class="bg-white rounded-[28px] shadow-sm shadow-slate-900/[0.04] px-6 py-5">
        <div class="flex flex-col lg:flex-row lg:items-center gap-4 lg:justify-between">
          <div>
            <div class="text-xs text-slate-400">PDD 数据服务 <i aria-hidden="true" class="fa-solid fa-chevron-right text-[9px] mx-1"></i> 发布与版本</div>
            <div class="flex flex-wrap items-center gap-2 mt-0.5"><h1 class="text-xl font-semibold text-slate-900">会员标签画像</h1><span class="text-[10px] font-bold font-mono px-1.5 py-0.5 rounded bg-coral-500 text-white">POST</span><span class="font-mono text-xs text-slate-500">/member/profile-tags</span></div>
          </div>
          <div class="flex items-center gap-2 text-xs">
            <span class="px-3 py-2 rounded-xl bg-canvas/70 text-slate-500">草稿</span><i aria-hidden="true" class="fa-solid fa-chevron-right text-[9px] text-slate-300"></i>
            <span class="px-3 py-2 rounded-xl bg-sky-50 text-sky-700 ring-2 ring-sky-300">测试中 · v4</span><i aria-hidden="true" class="fa-solid fa-chevron-right text-[9px] text-slate-300"></i>
            <span class="px-3 py-2 rounded-xl bg-emerald-50 text-emerald-700">已发布 · v3</span><i aria-hidden="true" class="fa-solid fa-chevron-right text-[9px] text-slate-300"></i>
            <span class="px-3 py-2 rounded-xl bg-canvas/70 text-slate-500">已下线</span>
          </div>
        </div>
      </section>
      <div class="grid grid-cols-1 xl:grid-cols-[320px_minmax(0,1fr)_300px] gap-5">
        <section id="versions" class="bg-white rounded-[28px] shadow-sm shadow-slate-900/[0.04] p-5 self-start">
          <h2 class="font-semibold text-slate-900">版本记录</h2>
          <ol class="mt-4 space-y-3">
            <li class="p-4 rounded-2xl bg-sky-50 ring-1 ring-sky-200"><div class="flex items-center justify-between"><span class="font-mono font-semibold">v4</span><span class="text-[11px] px-2 py-0.5 rounded-full bg-white text-sky-700">测试中</span></div><div class="text-xs text-slate-600 mt-1">新增 tagCodes 参数；引用会员活跃天数 v2</div><div class="text-[11px] text-slate-400 mt-1">周雨桐 · 06-17</div></li>
            <li class="p-4 rounded-2xl bg-emerald-50"><div class="flex items-center justify-between"><span class="font-mono font-semibold">v3</span><span class="text-[11px] px-2 py-0.5 rounded-full bg-white text-emerald-700">历史发布</span></div><div class="text-xs text-slate-600 mt-1">返回字段增加 level</div><div class="text-[11px] text-slate-400 mt-1">周雨桐 · 05-20</div></li>
            <li class="p-4 rounded-2xl border border-slate-100"><div class="flex items-center justify-between"><span class="font-mono font-semibold text-slate-600">v2</span><span class="text-[11px] text-slate-400">已归档</span></div><div class="text-xs text-slate-500 mt-1">分页上限 200 → 500</div><div class="mt-2 flex gap-3 text-xs"><button class="text-brand-600">对比</button><button @click.stop="select('v2')" class="text-coral-500">回滚到此版本</button></div></li>
            <li class="p-4 rounded-2xl border border-slate-100 text-slate-400"><div class="flex items-center justify-between"><span class="font-mono font-semibold">v1</span><span class="text-[11px]">已下线</span></div><div class="text-xs mt-1">首个版本</div></li>
          </ol>
        </section>
        <section id="diff" class="min-w-0 bg-white rounded-[28px] shadow-sm shadow-slate-900/[0.04] p-6 self-start">
          <div class="flex items-center justify-between"><h2 class="font-semibold text-slate-900">变更对比 · v3 → v4</h2><span class="text-xs text-slate-400">3 处变更</span></div>
          <div class="mt-4 rounded-2xl bg-slate-900 text-[12px] font-mono overflow-x-auto">
            <div class="px-4 py-2 text-slate-400 border-b border-white/10">request.body</div>
            <div class="px-4 py-1.5 text-emerald-300 bg-emerald-500/10">+ "tagCodes": array&lt;string&gt;   // 选填，≤ 20 个</div>
            <div class="px-4 py-1.5 text-slate-300">  "memberIds": array&lt;string&gt;</div>
            <div class="px-4 py-2 text-slate-400 border-y border-white/10">response.data[]</div>
            <div class="px-4 py-1.5 text-rose-300 bg-rose-500/10">- "activeDays": int</div>
            <div class="px-4 py-1.5 text-emerald-300 bg-emerald-500/10">+ "activeDays30": int   // 字段改名，口径不变</div>
            <div class="px-4 py-2 text-slate-400 border-y border-white/10">dependencies</div>
            <div class="px-4 py-1.5 text-amber-300 bg-amber-500/10">~ 会员活跃天数  v1 → v2</div>
          </div>
          <div class="mt-5 p-4 rounded-2xl bg-amber-50 border border-amber-200">
            <div class="text-sm font-semibold text-amber-900"><i aria-hidden="true" class="fa-solid fa-triangle-exclamation mr-1.5"></i>破坏性变更：字段改名</div>
            <p class="text-xs text-amber-800 mt-1">5 个订阅应用中有 3 个读取 activeDays，发布前将通知负责人；v3 将保留 30 日并行期。</p>
          </div>
          <table class="mt-5 w-full text-sm">
            <thead><tr class="text-left text-xs text-slate-500 border-b border-slate-100"><th class="font-medium py-2">订阅应用</th><th class="font-medium py-2">负责人</th><th class="font-medium py-2">受影响</th></tr></thead>
            <tbody class="divide-y divide-slate-100 text-xs">
              <tr><td class="py-2.5">会员小程序后台</td><td class="py-2.5">周雨桐</td><td class="py-2.5 text-coral-500">是</td></tr>
              <tr><td class="py-2.5">运营看板应用</td><td class="py-2.5">何嘉豪</td><td class="py-2.5 text-coral-500">是</td></tr>
              <tr><td class="py-2.5">营销触达平台</td><td class="py-2.5">赵敏华</td><td class="py-2.5 text-coral-500">是</td></tr>
              <tr><td class="py-2.5">BI 报表</td><td class="py-2.5">林晓</td><td class="py-2.5 text-emerald-600">否</td></tr>
            </tbody>
          </table>
        </section>
        <aside id="publish" class="bg-white rounded-[28px] shadow-sm shadow-slate-900/[0.04] p-5 self-start space-y-4">
          <h2 class="font-semibold text-slate-900">发布操作 · 当前 {{version}}</h2>
          <ul class="space-y-2 text-xs">
            <li class="flex gap-2"><i aria-hidden="true" class="fa-solid fa-circle-check text-emerald-500 mt-0.5"></i>调试用例 12/12 通过</li>
            <li class="flex gap-2"><i aria-hidden="true" class="fa-solid fa-circle-check text-emerald-500 mt-0.5"></i>PDS 发布权限校验通过</li>
            <li class="flex gap-2"><i aria-hidden="true" class="fa-solid fa-circle-check text-emerald-500 mt-0.5"></i>接口文档已生成 v4</li>
          </ul>
          <label class="flex items-center justify-between p-3 rounded-2xl bg-canvas/50 text-sm">通知订阅应用<input class="w-5 h-5" v-model="notify" type="checkbox"></label>
          <button @click.stop="select('v4')" class="w-full h-11 rounded-2xl bg-brand-500 text-white text-sm font-semibold shadow-sm shadow-brand-500/30"><i aria-hidden="true" class="fa-solid fa-rocket mr-2"></i>发布 v4</button>
          <button @click.stop="select('v2')" class="w-full h-10 rounded-2xl bg-canvas/70 text-sm text-slate-700"><i aria-hidden="true" class="fa-solid fa-rotate-left mr-2"></i>回滚到 v2</button>
          <button @click.stop="select('已下线')" class="w-full h-10 rounded-2xl bg-coral-50 text-sm text-coral-500 font-medium"><i aria-hidden="true" class="fa-solid fa-power-off mr-2"></i>下线接口</button>
        </aside>
      </div>
    <dialog ref="dialog" class="panel" @click.stop><p class="mb-5">确认将会员标签画像切换为 {{target}}？</p><button class="minor" @click="dialog.close()">取消</button> <button class="primary" @click="publish">确认变更</button></dialog></main>
</template>
