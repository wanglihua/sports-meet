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
    </div>
</template>

<style scoped>

</style>
