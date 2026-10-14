<script>
import zhCn from "element-plus/es/locale/lang/zh-cn";

export default {
    methods: {
        zhCn() {
            return zhCn
        }
    }
}
</script>

<template>
    <el-config-provider :locale="zhCn()">
        <RouterView/>
    </el-config-provider>
</template>

<style scoped>

</style>