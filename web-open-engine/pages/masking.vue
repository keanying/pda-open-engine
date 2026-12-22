<!--
[INPUT]: UX Pilot 的字段脱敏设计和工作区交互。
[OUTPUT]: 字段脱敏页面。
[POS]: PDS 路由内容，导航和顶部搜索由 App 提供。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<template>
<main id="main" class="flex-1 w-full max-w-[1440px] mx-auto px-4 sm:px-6 pb-8 pt-2 space-y-5">
      <div class="px-1">
        <div class="text-xs text-slate-400">PDS 安全中心 <i aria-hidden="true" class="fa-solid fa-chevron-right text-[9px] mx-1"></i> 安全防护</div>
        <h1 class="text-2xl font-semibold text-slate-900 mt-1">字段脱敏</h1>
        <p class="text-sm text-slate-500 mt-1">配置固定遮盖、部分遮盖、替换和按权限动态脱敏。预览、查询、导出、调用均执行策略；批准导出不自动解除脱敏。</p>
      </div>
      <section id="strategies" class="grid grid-cols-2 xl:grid-cols-4 gap-4">
        <div class="rounded-[24px] bg-white p-5 shadow-sm"><span class="w-10 h-10 rounded-2xl bg-slate-800 text-white flex items-center justify-center"><i aria-hidden="true" class="fa-solid fa-square"></i></span><div class="mt-3 font-semibold text-slate-900">固定遮盖</div><div class="mt-2 text-xs font-mono"><span class="text-slate-400 line-through">320105199001011234</span><br><span class="text-violet-600">******************</span></div></div>
        <div class="rounded-[24px] bg-brand-500 text-white p-5 shadow-lg shadow-brand-500/25"><span class="w-10 h-10 rounded-2xl bg-white text-brand-500 flex items-center justify-center"><i aria-hidden="true" class="fa-solid fa-eye-low-vision"></i></span><div class="mt-3 font-semibold">部分遮盖</div><div class="mt-2 text-xs font-mono"><span class="text-white/50 line-through">13812346672</span><br><span>138****6672</span></div></div>
        <div class="rounded-[24px] bg-white p-5 shadow-sm"><span class="w-10 h-10 rounded-2xl bg-aqua-400 text-white flex items-center justify-center"><i aria-hidden="true" class="fa-solid fa-right-left"></i></span><div class="mt-3 font-semibold text-slate-900">替换</div><div class="mt-2 text-xs font-mono"><span class="text-slate-400 line-through">1990-03-18</span><br><span class="text-violet-600">1990-**-**</span></div></div>
        <div class="rounded-[24px] bg-white p-5 shadow-sm"><span class="w-10 h-10 rounded-2xl bg-coral-500 text-white flex items-center justify-center"><i aria-hidden="true" class="fa-solid fa-user-shield"></i></span><div class="mt-3 font-semibold text-slate-900">按权限动态脱敏</div><div class="mt-2 text-xs text-slate-500">有明文权限显示原值，否则套用默认策略</div></div>
      </section>
      <div class="grid grid-cols-1 xl:grid-cols-[minmax(0,1fr)_340px] gap-5">
        <section id="fields" class="min-w-0 bg-white rounded-[28px] shadow-sm shadow-slate-900/[0.04] overflow-hidden self-start">
          <div class="px-6 pt-5 pb-4 flex items-center justify-between"><h2 class="font-semibold text-slate-900">已配置字段</h2><button class="h-9 px-3 rounded-xl bg-brand-500 text-white text-xs font-medium"><i aria-hidden="true" class="fa-solid fa-plus mr-1"></i>配置字段</button></div>
          <div class="overflow-x-auto">
            <table class="w-full text-sm min-w-[760px]">
              <thead><tr class="text-left text-xs text-slate-500 bg-slate-50 border-y border-slate-100 whitespace-nowrap"><th class="font-medium px-6 py-2.5">字段</th><th class="font-medium px-3 py-2.5">等级</th><th class="font-medium px-3 py-2.5">策略</th><th class="font-medium px-3 py-2.5">效果</th><th class="font-medium px-3 py-2.5">明文例外</th><th class="font-medium px-6 py-2.5">适用</th></tr></thead>
              <tbody class="divide-y divide-slate-100 whitespace-nowrap">
                <tr class="bg-brand-50/60"><td class="px-6 py-3 border-l-4 border-brand-500"><div class="font-mono text-[13px]">mobile</div><div class="text-[11px] text-slate-400">会员档案 · 手机号</div></td><td class="px-3 py-3"><span class="text-[10px] font-semibold px-1.5 py-0.5 rounded bg-amber-100 text-amber-700">F3</span></td><td class="px-3 py-3"><span class="text-[11px] px-2 py-0.5 rounded-full bg-violet-100 text-violet-700">动态 · 部分遮盖</span></td><td class="px-3 py-3 font-mono text-xs text-violet-600">138****6672</td><td class="px-3 py-3 text-xs">1</td><td class="px-6 py-3 text-xs">查询 · 导出 · API</td></tr>
                <tr><td class="px-6 py-3"><div class="font-mono text-[13px]">buyer_mobile</div><div class="text-[11px] text-slate-400">订单明细 · 下单手机号</div></td><td class="px-3 py-3"><span class="text-[10px] font-semibold px-1.5 py-0.5 rounded bg-amber-100 text-amber-700">F3</span></td><td class="px-3 py-3"><span class="text-[11px] px-2 py-0.5 rounded-full bg-violet-100 text-violet-700">部分遮盖</span></td><td class="px-3 py-3 font-mono text-xs text-violet-600">139****2218</td><td class="px-3 py-3 text-xs">0</td><td class="px-6 py-3 text-xs">全部</td></tr>
                <tr><td class="px-6 py-3"><div class="font-mono text-[13px]">id_card</div><div class="text-[11px] text-slate-400">会员档案 · 身份证号</div></td><td class="px-3 py-3"><span class="text-[10px] font-semibold px-1.5 py-0.5 rounded bg-rose-100 text-rose-700">F4</span></td><td class="px-3 py-3"><span class="text-[11px] px-2 py-0.5 rounded-full bg-slate-800 text-white">固定遮盖</span></td><td class="px-3 py-3 font-mono text-xs text-violet-600">******</td><td class="px-3 py-3 text-xs text-slate-400">不允许</td><td class="px-6 py-3 text-xs">全部</td></tr>
                <tr><td class="px-6 py-3"><div class="font-mono text-[13px]">birthday</div><div class="text-[11px] text-slate-400">会员档案 · 生日</div></td><td class="px-3 py-3"><span class="text-[10px] font-semibold px-1.5 py-0.5 rounded bg-amber-100 text-amber-700">F3</span></td><td class="px-3 py-3"><span class="text-[11px] px-2 py-0.5 rounded-full bg-aqua-50 text-aqua-500">替换</span></td><td class="px-3 py-3 font-mono text-xs text-violet-600">1990-**-**</td><td class="px-3 py-3 text-xs">1</td><td class="px-6 py-3 text-xs">查询 · 导出</td></tr>
                <tr><td class="px-6 py-3"><div class="font-mono text-[13px]">receiver_addr</div><div class="text-[11px] text-slate-400">收货人明细 · 地址</div></td><td class="px-3 py-3"><span class="text-[10px] font-semibold px-1.5 py-0.5 rounded bg-amber-100 text-amber-700">F3</span></td><td class="px-3 py-3"><span class="text-[11px] px-2 py-0.5 rounded-full bg-violet-100 text-violet-700">部分遮盖</span></td><td class="px-3 py-3 text-xs text-violet-600">上海市静安区****</td><td class="px-3 py-3 text-xs">0</td><td class="px-6 py-3 text-xs">全部</td></tr>
              </tbody>
            </table>
          </div>
        </section>
        <aside class="bg-white rounded-[28px] shadow-sm shadow-slate-900/[0.04] p-5 self-start space-y-4">
          <h2 class="font-semibold text-slate-900">策略配置 · mobile</h2>
          <div class="grid grid-cols-2 gap-2 text-sm">
            <label class="block"><span class="text-xs text-slate-500">保留前</span><div class="mt-1 h-10 px-3 rounded-xl bg-canvas/60 flex items-center font-mono">3 位</div></label>
            <label class="block"><span class="text-xs text-slate-500">保留后</span><div class="mt-1 h-10 px-3 rounded-xl bg-canvas/60 flex items-center font-mono">4 位</div></label>
          </div>
          <label class="block text-sm"><span class="text-xs text-slate-500">遮盖字符</span><div class="mt-1 h-10 px-3 rounded-xl bg-canvas/60 flex items-center font-mono">*</div></label>
          <div class="p-4 rounded-2xl bg-slate-900 text-white font-mono text-sm flex items-center justify-between"><span class="text-slate-400 line-through">13812346672</span><i aria-hidden="true" class="fa-solid fa-arrow-right text-xs text-slate-500"></i><span class="text-brand-200">138****6672</span></div>
          <div>
            <div class="text-xs font-medium text-slate-500 mb-2">明文例外</div>
            <div class="p-3 rounded-2xl bg-amber-50 text-xs"><div class="font-medium text-slate-800">周雨桐 · 7 日</div><div class="text-slate-500 mt-0.5">会员回访核对 · AP-0093</div></div>
          </div>
          <button class="w-full h-10 rounded-2xl bg-brand-500 text-white text-sm font-medium">保存策略</button>
        </aside>
      </div>
    </main>
</template>
