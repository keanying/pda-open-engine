<!--
[INPUT]: 平台登录角色、当前账号和 PDG 操作权限说明。
[OUTPUT]: 逐项列出作用范围和当前账号的角色，提供账号、模块授权与开发配置入口。
[POS]: 展示服务端角色边界。样例授权独立于平台权限。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import { can, roleLabels } from '../../store/identity.js'
import { permissions } from '../../modules/pds/governance.js'
import GovernancePage from '../../modules/pds/GovernancePage.vue'
</script>
<template>
  <GovernancePage title="功能授权" source="roles" desc="平台管理员可为新增账号分配业务角色。多个角色的权限可以组合，上线单的提交人、审批人和发布人必须分开。">
    <template #actions>
      <a class="minor" href="#/users">组织管理</a>
      <a class="minor" href="#/moduleAccess">模块权限</a>
      <a class="minor" href="#/taskPolicy">新建任务配置</a>
    </template>
    <section class="panel ledger">
      <h2 class="text-base font-semibold mb-3">平台角色</h2>
      <div class="overflow-x-auto">
        <table class="semi-table">
          <thead><tr><th>角色</th><th>适用范围</th><th>功能权限</th><th>本人角色</th></tr></thead>
          <tbody>
            <tr v-for="(rule, key) of permissions" :key="key">
              <td data-label="角色"><b class="font-medium">{{ roleLabels[key] }}</b><code class="block text-xs text-slate-500">{{ key }}</code></td>
              <td data-label="适用范围">{{ rule.scope }}</td>
              <td data-label="功能权限">{{ rule.rights }}</td>
              <td data-label="本人角色">
                <span v-if="can(key)" class="text-emerald-700"><i class="fa-solid fa-circle-check mr-1"></i>已分配</span>
                <span v-else class="text-slate-400">未分配</span>
              </td>
            </tr>
          </tbody>
        </table>
      </div>
      <p class="text-sm text-slate-500 mt-4">首个启用的环境承担开发职责。模块权限控制入口，角色控制模块内的操作。授予开发角色时请同时开放 PDG，审批与发布需开放 PDS。</p>
    </section>
  </GovernancePage>
</template>
