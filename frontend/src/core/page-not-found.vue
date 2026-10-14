<script setup>
defineOptions({
    name: "page-not-found",
});
</script>

<template>
    <div class="main">
        <el-result
            icon="error"
            title="页面不存在"
            sub-title="您访问的页面不存在，请输入正确的网页地址"
        >
            <template #extra>
                <el-button type="primary" @click="() => {
                if (this.$route.fullPath.startsWith('/admin')) {
                    this.$router.push('/admin');
                }
                else
                {
                    this.$router.push('/');
                }
            }">首页
                </el-button>
            </template>
        </el-result>
    </div>
</template>

<style scoped>
.main {
    padding-top: 120px;
}
</style>