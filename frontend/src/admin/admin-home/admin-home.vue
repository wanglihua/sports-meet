<script setup>
import {onMounted, ref} from "vue";
import PageHeader from "../page-header.vue";
import {post} from "../../core/prelude.js";

defineOptions({
    name: "admin-home",
});

const appVersion = ref("");

onMounted(() => {
    post("/api/admin/home_data", {}, function (res) {
        appVersion.value = res.appVersion;
    });
});
</script>

<template>
    <page-header menu="admin-home"/>
    <div class="page-main">
        <el-descriptions size="large" border label-width="120px">
            <template #title>
                应用信息
            </template>
            <template #default>
                <el-descriptions-item>
                    <template #label>
                        应用版本
                    </template>
                    <template #default>
                        {{ appVersion }}
                    </template>
                </el-descriptions-item>
            </template>
        </el-descriptions>
    </div>
</template>

<style scoped>

</style>
