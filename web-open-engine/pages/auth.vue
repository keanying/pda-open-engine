<!--
[INPUT]: UX Pilot 的统一认证设计和工作区交互。
[OUTPUT]: 统一认证页面。
[POS]: PDS 路由内容，导航和顶部搜索由 App 提供。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<template>
<main id="main" class="flex-1 w-full max-w-[1440px] mx-auto px-4 sm:px-6 pb-8 pt-2 space-y-5">
      <div class="px-1">
        <div class="text-xs text-slate-400">PDS 安全中心 <i aria-hidden="true" class="fa-solid fa-chevron-right text-[9px] mx-1"></i> 身份与组织</div>
        <h1 class="text-2xl font-semibold text-slate-900 mt-1">统一认证</h1>
        <p class="text-sm text-slate-500 mt-1">账号登录、单点登录、查看和结束会话。</p>
      </div>
      <section id="methods" class="grid grid-cols-1 md:grid-cols-3 gap-4">
        <div class="relative overflow-hidden rounded-[28px] bg-brand-500 text-white p-5 shadow-lg shadow-brand-500/25">
          <div class="pointer-events-none absolute -right-8 -bottom-10 w-32 h-32 rounded-full border-[18px] border-white/10"></div>
          <div class="flex items-center justify-between"><span class="w-11 h-11 rounded-2xl bg-white text-brand-500 flex items-center justify-center"><i aria-hidden="true" class="fa-solid fa-building-shield"></i></span><span class="w-10 h-6 rounded-full bg-white/30 relative"><span class="absolute right-1 top-1 w-4 h-4 rounded-full bg-white"></span></span></div>
          <div class="mt-4 font-semibold text-lg">企业 SSO 单点登录</div>
          <div class="text-xs text-white/75 mt-1">OIDC · 统一身份平台 · 主登录方式</div>
        </div>
        <div class="rounded-[28px] bg-white p-5 shadow-sm">
          <div class="flex items-center justify-between"><span class="w-11 h-11 rounded-2xl bg-aqua-400 text-white flex items-center justify-center"><i aria-hidden="true" class="fa-solid fa-key"></i></span><span class="w-10 h-6 rounded-full bg-brand-500 relative"><span class="absolute right-1 top-1 w-4 h-4 rounded-full bg-white"></span></span></div>
          <div class="mt-4 font-semibold text-lg text-slate-900">账号密码</div>
          <div class="text-xs text-slate-500 mt-1">仅限运维与外包账号 · 90 日强制改密</div>
        </div>
        <div class="rounded-[28px] bg-white p-5 shadow-sm">
          <div class="flex items-center justify-between"><span class="w-11 h-11 rounded-2xl bg-coral-500 text-white flex items-center justify-center"><i aria-hidden="true" class="fa-solid fa-mobile-screen-button"></i></span><span class="w-10 h-6 rounded-full bg-brand-500 relative"><span class="absolute right-1 top-1 w-4 h-4 rounded-full bg-white"></span></span></div>
          <div class="mt-4 font-semibold text-lg text-slate-900">双因素认证</div>
          <div class="text-xs text-slate-500 mt-1">访问 F3/F4 数据或导出时强制验证</div>
        </div>
      </section>
      <div class="grid grid-cols-1 xl:grid-cols-[minmax(0,1fr)_320px] gap-5">
        <section id="sessions" class="min-w-0 bg-white rounded-[28px] shadow-sm shadow-slate-900/[0.04] overflow-hidden self-start">
          <div class="flex flex-wrap items-center gap-3 px-6 pt-5 pb-4"><h2 class="font-semibold text-slate-900">在线会话</h2><span class="text-xs text-slate-400">共 412 个</span><div class="ml-auto h-9 px-3 rounded-xl bg-canvas/70 flex items-center gap-2 w-52"><i aria-hidden="true" class="fa-solid fa-magnifying-glass text-[11px] text-slate-400"></i><span class="text-xs text-slate-400">用户或 IP</span></div></div>
          <div class="overflow-x-auto">
            <table class="w-full text-sm min-w-[760px]">
              <thead><tr class="text-left text-xs text-slate-500 bg-slate-50 border-y border-slate-100 whitespace-nowrap"><th class="font-medium px-6 py-2.5">用户</th><th class="font-medium px-3 py-2.5">登录方式</th><th class="font-medium px-3 py-2.5">设备</th><th class="font-medium px-3 py-2.5">IP</th><th class="font-medium px-3 py-2.5">登录时间</th><th class="font-medium px-6 py-2.5 text-right">操作</th></tr></thead>
              <tbody class="divide-y divide-slate-100 whitespace-nowrap">
                <tr><td class="px-6 py-3"><div class="flex items-center gap-2"><span class="w-7 h-7 rounded-full object-cover bg-brand-100 text-brand-600 inline-grid place-items-center"><i aria-hidden="true" class="fa-solid fa-user text-xs"></i></span>林晓</div></td><td class="px-3 py-3"><span class="text-[11px] px-2 py-0.5 rounded-full bg-brand-50 text-brand-600">SSO</span></td><td class="px-3 py-3 text-xs">macOS · Chrome</td><td class="px-3 py-3 font-mono text-xs">10.12.8.31</td><td class="px-3 py-3 text-xs text-slate-500">今天 08:21</td><td class="px-6 py-3 text-right"><button class="text-xs text-coral-500">结束会话</button></td></tr>
                <tr><td class="px-6 py-3"><div class="flex items-center gap-2"><span class="w-7 h-7 rounded-full object-cover bg-brand-100 text-brand-600 inline-grid place-items-center"><i aria-hidden="true" class="fa-solid fa-user text-xs"></i></span>周雨桐</div></td><td class="px-3 py-3"><span class="text-[11px] px-2 py-0.5 rounded-full bg-brand-50 text-brand-600">SSO + 2FA</span></td><td class="px-3 py-3 text-xs">Windows · Edge</td><td class="px-3 py-3 font-mono text-xs">10.12.9.104</td><td class="px-3 py-3 text-xs text-slate-500">今天 08:05</td><td class="px-6 py-3 text-right"><button class="text-xs text-coral-500">结束会话</button></td></tr>
                <tr class="bg-amber-50/40"><td class="px-6 py-3"><div class="flex items-center gap-2"><span class="w-7 h-7 rounded-full bg-slate-200 text-slate-500 text-[10px] flex items-center justify-center"><i aria-hidden="true" class="fa-solid fa-user"></i></span>ext_ops02</div></td><td class="px-3 py-3"><span class="text-[11px] px-2 py-0.5 rounded-full bg-amber-50 text-amber-700">账号密码</span></td><td class="px-3 py-3 text-xs">Linux · curl</td><td class="px-3 py-3 font-mono text-xs">10.40.2.17</td><td class="px-3 py-3 text-xs text-slate-500">昨天 23:48</td><td class="px-6 py-3 text-right"><button class="text-xs text-coral-500 font-medium">结束会话</button></td></tr>
                <tr><td class="px-6 py-3"><div class="flex items-center gap-2"><span class="w-7 h-7 rounded-full object-cover bg-brand-100 text-brand-600 inline-grid place-items-center"><i aria-hidden="true" class="fa-solid fa-user text-xs"></i></span>陈思远</div></td><td class="px-3 py-3"><span class="text-[11px] px-2 py-0.5 rounded-full bg-brand-50 text-brand-600">SSO</span></td><td class="px-3 py-3 text-xs">macOS · Safari</td><td class="px-3 py-3 font-mono text-xs">10.12.7.66</td><td class="px-3 py-3 text-xs text-slate-500">今天 09:02</td><td class="px-6 py-3 text-right"><button class="text-xs text-coral-500">结束会话</button></td></tr>
              </tbody>
            </table>
          </div>
        </section>
        <aside class="space-y-5 self-start">
          <section class="bg-white rounded-[28px] shadow-sm shadow-slate-900/[0.04] p-5">
            <h2 class="font-semibold text-slate-900">会话策略</h2>
            <div class="mt-3 space-y-2 text-sm">
              <div class="flex justify-between p-3 rounded-2xl bg-canvas/50"><span class="text-slate-500">空闲超时</span><span class="font-semibold">30 分钟</span></div>
              <div class="flex justify-between p-3 rounded-2xl bg-canvas/50"><span class="text-slate-500">最长会话</span><span class="font-semibold">12 小时</span></div>
              <div class="flex justify-between p-3 rounded-2xl bg-canvas/50"><span class="text-slate-500">并发会话</span><span class="font-semibold">每人 2 个</span></div>
            </div>
          </section>
          <section class="grid grid-cols-3 gap-2">
            <div class="rounded-[20px] bg-white p-4 shadow-sm"><div class="text-[11px] text-slate-500">在线</div><div class="text-lg font-semibold">412</div></div>
            <div class="rounded-[20px] bg-white p-4 shadow-sm"><div class="text-[11px] text-slate-500">今日登录</div><div class="text-lg font-semibold">1,962</div></div>
            <div class="rounded-[20px] bg-coral-500 text-white p-4 shadow-sm"><div class="text-[11px] text-white/80">失败</div><div class="text-lg font-semibold">23</div></div>
          </section>
        </aside>
      </div>
    </main>
</template>
