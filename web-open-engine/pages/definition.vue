<!--
[INPUT]: UX Pilot 的标签定义设计和工作区交互。
[OUTPUT]: 标签定义页面。
[POS]: PDT 路由内容，导航和顶部搜索由 App 提供。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<template>
<main id="main" class="flex-1 w-full max-w-[1440px] mx-auto px-4 sm:px-6 pb-8 pt-2 space-y-5">
      <div class="flex flex-wrap items-end justify-between gap-3 px-1">
        <div>
          <div class="text-xs text-slate-400">PDT 标签中心 <i aria-hidden="true" class="fa-solid fa-chevron-right text-[9px] mx-1"></i> 标签定义 <i aria-hidden="true" class="fa-solid fa-chevron-right text-[9px] mx-1"></i> 新建</div>
          <h1 class="text-2xl font-semibold text-slate-900 mt-1">新建标签（指标）</h1>
          <p class="text-sm text-slate-500 mt-1">标签就是指标。定义一次口径，PDQ 与 PDD 复用同一版本。</p>
        </div>
        <button class="h-10 px-4 rounded-2xl bg-white text-sm text-slate-700"><i aria-hidden="true" class="fa-regular fa-copy mr-2 text-brand-500"></i>从已有标签复制</button>
      </div>
      <section id="type-picker" class="grid grid-cols-2 md:grid-cols-5 gap-3">
        <button class="text-left rounded-[22px] bg-white p-4 shadow-sm shadow-slate-900/[0.04]"><i aria-hidden="true" class="fa-solid fa-link text-sky-500"></i><div class="mt-2 text-sm font-semibold text-slate-900">基础标签</div><div class="text-[11px] text-slate-500 mt-0.5">直接引用模型字段</div></button>
        <button class="text-left rounded-[22px] bg-white p-4 shadow-sm shadow-slate-900/[0.04]"><i aria-hidden="true" class="fa-solid fa-code-branch text-coral-500"></i><div class="mt-2 text-sm font-semibold text-slate-900">规则标签</div><div class="text-[11px] text-slate-500 mt-0.5">条件判断、转换或分段</div></button>
        <button class="text-left rounded-[22px] bg-brand-500 text-white p-4 shadow-lg shadow-brand-500/25 ring-4 ring-brand-100"><i aria-hidden="true" class="fa-solid fa-calculator"></i><div class="mt-2 text-sm font-semibold">统计标签</div><div class="text-[11px] text-white/75 mt-0.5">求和、计数、去重、平均</div></button>
        <button class="text-left rounded-[22px] bg-white p-4 shadow-sm shadow-slate-900/[0.04]"><i aria-hidden="true" class="fa-solid fa-divide text-aqua-500"></i><div class="mt-2 text-sm font-semibold text-slate-900">组合标签</div><div class="text-[11px] text-slate-500 mt-0.5">引用已有指标写公式</div></button>
        <button class="text-left rounded-[22px] bg-white p-4 shadow-sm shadow-slate-900/[0.04]"><i aria-hidden="true" class="fa-solid fa-terminal text-slate-700"></i><div class="mt-2 text-sm font-semibold text-slate-900">SQL 标签</div><div class="text-[11px] text-slate-500 mt-0.5">自定义 SQL 定义单个指标</div></button>
      </section>
      <div class="grid grid-cols-1 xl:grid-cols-[minmax(0,1fr)_360px] gap-5">
        <section id="form" class="min-w-0 bg-white rounded-[28px] shadow-sm shadow-slate-900/[0.04] p-6 space-y-6">
          <div>
            <h2 class="font-semibold text-slate-900">基本信息</h2>
            <div class="mt-4 grid grid-cols-1 md:grid-cols-2 gap-4 text-sm">
              <label class="block"><span class="text-xs text-slate-500">名称 <span class="text-coral-500">*</span></span><div class="mt-1.5 h-11 px-4 rounded-2xl bg-canvas/60 flex items-center">支付金额合计</div></label>
              <label class="block"><span class="text-xs text-slate-500">编码 <span class="text-coral-500">*</span></span><div class="mt-1.5 h-11 px-4 rounded-2xl bg-canvas/60 flex items-center font-mono">TAG_PAY_AMT_SUM</div></label>
              <label class="block"><span class="text-xs text-slate-500">所属数据域</span><div class="mt-1.5 h-11 px-4 rounded-2xl bg-canvas/60 flex items-center justify-between">销售业务域 › 订单数据域<i aria-hidden="true" class="fa-solid fa-chevron-down text-[10px] text-slate-400"></i></div></label>
              <label class="block"><span class="text-xs text-slate-500">来源模型</span><div class="mt-1.5 h-11 px-4 rounded-2xl bg-canvas/60 flex items-center justify-between">订单明细模型 v5<span class="text-[10px] font-semibold px-1.5 rounded bg-sky-100 text-sky-700">F2</span></div></label>
              <label class="block md:col-span-2"><span class="text-xs text-slate-500">业务口径 <span class="text-coral-500">*</span></span><div class="mt-1.5 min-h-[72px] p-4 rounded-2xl bg-canvas/60 leading-relaxed">统计周期内支付成功订单的实付金额合计，不含退款冲减。支付成功为固定口径，调用方不可通过参数修改。</div></label>
            </div>
          </div>
          <div>
            <h2 class="font-semibold text-slate-900">计算规则</h2>
            <div class="mt-4 rounded-2xl border border-slate-200 p-4 space-y-3 text-sm">
              <div class="flex flex-wrap items-center gap-2">
                <span class="text-xs text-slate-500 w-14">聚合</span>
                <span class="h-9 px-3 rounded-xl bg-brand-500 text-white text-xs font-mono flex items-center">SUM</span>
                <span class="h-9 px-3 rounded-xl bg-canvas/70 text-xs flex items-center"><span class="font-mono mr-1">pay_amt</span> 实付金额</span>
              </div>
              <div class="flex flex-wrap items-center gap-2">
                <span class="text-xs text-slate-500 w-14">条件</span>
                <span class="h-9 px-3 rounded-xl bg-canvas/70 text-xs font-mono flex items-center">pay_status</span>
                <span class="h-9 px-3 rounded-xl bg-canvas/70 text-xs font-mono flex items-center">=</span>
                <span class="h-9 px-3 rounded-xl bg-canvas/70 text-xs font-mono flex items-center">'SUCCESS'</span>
                <span class="text-[10px] px-2 py-0.5 rounded-full bg-slate-800 text-white"><i aria-hidden="true" class="fa-solid fa-lock mr-1"></i>固定口径</span>
              </div>
              <button class="text-xs text-brand-600"><i aria-hidden="true" class="fa-solid fa-plus mr-1"></i>添加条件</button>
            </div>
          </div>
          <div>
            <h2 class="font-semibold text-slate-900">属性与适用范围</h2>
            <div class="mt-4 grid grid-cols-2 md:grid-cols-4 gap-4 text-sm">
              <label class="block"><span class="text-xs text-slate-500">单位</span><div class="mt-1.5 h-11 px-4 rounded-2xl bg-canvas/60 flex items-center">元</div></label>
              <label class="block"><span class="text-xs text-slate-500">取值类型</span><div class="mt-1.5 h-11 px-4 rounded-2xl bg-canvas/60 flex items-center font-mono text-xs">DECIMAL(18,2)</div></label>
              <label class="block"><span class="text-xs text-slate-500">时间口径</span><div class="mt-1.5 h-11 px-4 rounded-2xl bg-canvas/60 flex items-center">支付时间</div></label>
              <label class="block"><span class="text-xs text-slate-500">统计周期</span><div class="mt-1.5 h-11 px-4 rounded-2xl bg-canvas/60 flex items-center">日 / 周 / 月</div></label>
            </div>
            <div class="mt-4">
              <div class="text-xs text-slate-500 mb-2">可用维度</div>
              <div class="flex flex-wrap gap-2">
                <span class="text-xs px-3 py-1.5 rounded-full bg-brand-500 text-white">门店 ×</span>
                <span class="text-xs px-3 py-1.5 rounded-full bg-brand-500 text-white">城市 ×</span>
                <span class="text-xs px-3 py-1.5 rounded-full bg-brand-500 text-white">渠道 ×</span>
                <span class="text-xs px-3 py-1.5 rounded-full bg-brand-500 text-white">支付日期 ×</span>
                <span class="text-xs px-3 py-1.5 rounded-full border border-dashed border-slate-300 text-slate-500">+ 添加维度</span>
              </div>
            </div>
          </div>
        </section>
        <aside id="summary" class="self-start xl:sticky xl:top-24 space-y-4">
          <div class="bg-white rounded-[28px] shadow-sm shadow-slate-900/[0.04] p-5">
            <div class="text-xs font-medium text-slate-500">口径预览</div>
            <p class="mt-2 text-sm text-slate-800 leading-relaxed">按<span class="font-semibold text-brand-600">支付时间</span>统计，<span class="font-semibold text-brand-600">支付成功</span>订单的<span class="font-semibold text-brand-600">实付金额</span>之和，单位元。</p>
            <pre class="mt-3 text-[11.5px] font-mono bg-slate-900 text-slate-100 rounded-2xl p-4 overflow-x-auto"><span class="text-brand-200">SELECT</span> SUM(pay_amt)
<span class="text-aqua-400">FROM</span> dwd_order_detail
<span class="text-aqua-400">WHERE</span> pay_status = <span class="text-amber-300">'SUCCESS'</span></pre>
            <div class="mt-3 p-3 rounded-2xl bg-sky-50 text-xs text-sky-800"><i aria-hidden="true" class="fa-solid fa-shield-halved mr-1"></i>安全等级继承 <b>F2</b>：以来源模型等级为下限，可由 PDS 提升。</div>
          </div>
          <div class="bg-white rounded-[28px] shadow-sm shadow-slate-900/[0.04] p-5">
            <div class="text-xs font-medium text-slate-500 mb-3">提交前检查</div>
            <ul class="space-y-2 text-xs">
              <li class="flex gap-2"><i aria-hidden="true" class="fa-solid fa-circle-check text-emerald-500 mt-0.5"></i>名称与编码唯一</li>
              <li class="flex gap-2"><i aria-hidden="true" class="fa-solid fa-circle-check text-emerald-500 mt-0.5"></i>来源字段均已发布</li>
              <li class="flex gap-2"><i aria-hidden="true" class="fa-solid fa-circle-check text-emerald-500 mt-0.5"></i>与「支付金额合计 v2」口径差异已说明</li>
              <li class="flex gap-2"><i aria-hidden="true" class="fa-solid fa-circle-exclamation text-amber-500 mt-0.5"></i>尚未试算预览</li>
            </ul>
            <a href="#/preview" class="mt-4 block text-center h-10 leading-10 rounded-2xl bg-brand-50 text-brand-600 text-sm font-medium">试算预览</a>
            <div class="mt-2 grid grid-cols-2 gap-2">
              <button class="h-10 rounded-2xl bg-canvas/70 text-sm text-slate-700">保存草稿</button>
              <a href="#/lifecycle" class="h-10 rounded-2xl bg-brand-500 text-white text-sm font-medium flex items-center justify-center">提交审核</a>
            </div>
          </div>
        </aside>
      </div>
    </main>
</template>
