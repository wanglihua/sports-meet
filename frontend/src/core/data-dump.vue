<script setup>
defineOptions({
    name: "data-dump",
});

const props = defineProps({
    data: Object,
});

// 上下文环境不能打印输出时，用这个组件输出数据
console.log(props.data);

</script>

<template></template>

<style scoped></style>
