<!--
[INPUT]: 模块代码和 ICON.zip 中的本地图标字体。
[OUTPUT]: 渲染继承导航颜色的模块图标。可访问名称由外层链接或按钮提供。
[POS]: 顶栏与抽屉共用图标映射。入口由路由菜单决定。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
defineProps({badge:{type:String,required:true}})
const glyphs={PDQ:'\ue71a',PDT:'\ue79d',PDD:'\ue78c',PDS:'\ue629',PDG:'\ue68f'}
const fallback={PDA:'fa-cubes-stacked',PDK:'fa-book'}
</script>

<template>
 <span aria-hidden="true" class="grid place-items-center">
  <span v-if="glyphs[badge]" class="module-glyph" :data-glyph="glyphs[badge]"></span>
  <i v-else class="fa-solid" :class="fallback[badge]||'fa-circle'"></i>
 </span>
</template>

<style scoped>
@font-face {
 font-family:'PDA Module Icons';
 src:url('../../fonts/module-icons.ttf') format('truetype');
 font-display:block;
}
.module-glyph::before {
 content:attr(data-glyph);
 display:block;
 font:normal 1.2rem/1 'PDA Module Icons';
 -webkit-font-smoothing:antialiased;
}
</style>
