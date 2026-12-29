<!--
[INPUT]: session 的短提示和错误状态。
[OUTPUT]: 顶层状态提示，点击关闭。
[POS]: PDG 页面在主面板之外展示操作反馈。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import { state } from '../workspace/session'
</script>
<template>
  <Teleport to="body">
    <div v-if="state.notice" class="dg-toast" :class="{ failure: state.failure }" role="status">
      <i class="fa-solid" :class="state.failure ? 'fa-circle-exclamation' : 'fa-circle-check'"></i>
      {{ state.notice
      }}<button class="op-icon" aria-label="关闭提示" @click="state.notice = ''">
        <i class="fa-solid fa-xmark"></i>
      </button>
    </div>
  </Teleport>
</template>
