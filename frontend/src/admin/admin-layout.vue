<script setup>
import {onMounted, onUnmounted, ref} from "vue";
import {useRouter} from "vue-router";
import {ElNotification} from "element-plus"
import mqtt from "mqtt";
import {getMqttUrl, post, postNoErrorHandleNoMask, showConfirm, showSuccess, store} from '../core/prelude.js';
import {ArrowDown} from "@element-plus/icons-vue";

defineOptions({
    name: 'admin-layout',
});

const router = useRouter();

const loginName = ref("");
const userName = ref("");
const messageTopic = ref("");
const menu = ref({});

let mqttClient = null;

onMounted(() => {
    // check login
    postNoErrorHandleNoMask("/api/admin/layout", {}, function (res) {
        if (res.needLogin === true) {
            router.push("/admin/login"); // 这个可以让界面迅速转换
            window.location.href = "/admin/login"; // 用这个方式可以把那些未登录的提示框清除掉
        }

        loginName.value = res.loginName;
        userName.value = res.userName;
        messageTopic.value = res.messageTopic;
        menu.value = res.menu;

        connectMqtt();
    });
});

onUnmounted(() => {
    if (mqttClient) {
        mqttClient.end();
    }
});

function loginUserMenuPasswordClick() {
    router.push('/admin/password');
}

function loginUserMenuLogoutClick() {
    showConfirm("确实要退出吗？", function () {
        post('/api/admin/logout', {}, function (res) {
            showSuccess(res.message);
            router.push('/admin/login');
        });
    });
}

function connectMqtt() {
    mqttClient = mqtt.connect(getMqttUrl());

    mqttClient.on("connect", () => {
        mqttClient.subscribe(messageTopic.value);
    });

    mqttClient.on("message", (topic, message) => {
        if (topic === messageTopic.value) {
            // 加载消息列表
            store.loadMessageList();

            // 显示消息提示框
            const msg = message.toString();
            ElNotification({
                title: '新消息提示',
                message: msg,
                type: "primary",
                // 这个提示暂时先这样
                // onClick: () => {
                //     messageDetail.value.show(msg.id);
                // },
                customClass: 'msg-notification',
            });
        }
    });
}
</script>

<template>
    <el-container class="admin-layout-container">
        <el-header class="admin-layout-header">
            <RouterLink to="/admin" style="text-decoration: none;">
                <div class="title">
                    <div class="logo"></div>
                    <div class="text">**高级中学-{{ store.currentSportMeetName }}</div>
                </div>
            </RouterLink>
            <div class="user">
                <el-dropdown size="large" style="color: white;">
                    <span style="line-height: 55px; outline-style: none;">
                        {{ loginName }} {{ userName }}<i class="iconfont icon-system-user"/>
                        <el-icon class="el-icon--right"><arrow-down/></el-icon>
                    </span>
                    <template #dropdown>
                        <el-dropdown-menu>
                            <el-dropdown-item @click="loginUserMenuPasswordClick">
                                <i class="iconfont icon-password"/>修改密码
                            </el-dropdown-item>
                            <el-dropdown-item @click="loginUserMenuLogoutClick">
                                <i class="iconfont icon-logout"/>退出登录
                            </el-dropdown-item>
                        </el-dropdown-menu>
                    </template>
                </el-dropdown>

            </div>
        </el-header>
        <el-container>
            <el-aside class="admin-layout-aside" :style="{width: store.navMenuCollapsed === true? '60px': '180px'}">
                <el-menu
                        :default-active="store.navMenu"
                        :unique-opened="true"
                        :collapse="store.navMenuCollapsed"
                        :router="true"
                >
                    <el-sub-menu v-if="menu.storage" index="storage">
                        <template #title>
                            <i class="iconfont icon-inventory"/>
                            <span>仓储管理</span>
                        </template>
                        <el-menu-item v-if="menu.storageWarehouse" index="storage_warehouse" route="/admin/warehouse">仓库</el-menu-item>
                    </el-sub-menu>

                    <el-sub-menu v-if="menu.auth" index="auth">
                        <template #title>
                            <i class="iconfont icon-system-user"/>
                            <span>权限管理</span>
                        </template>
                        <el-menu-item v-if="menu.authUser" index="auth_user" route="/admin/user" @contextmenu="(e) => { e.view.open('/admin/user', '_blank');}">用户</el-menu-item>
                        <el-menu-item v-if="menu.authGroup" index="auth_group" route="/admin/group" @contextmenu="(e) => { e.view.open('/admin/group', '_blank');}">群组</el-menu-item>
                        <el-menu-item v-if="menu.authPassRes" index="auth_pass_res" route="/admin/pass-res" @contextmenu="(e) => { e.view.open('/admin/pass-res', '_blank');}">权限资源</el-menu-item>
                        <el-menu-item v-if="menu.authAdminUser" index="auth_admin_user" route="/admin/admin-user" @contextmenu="(e) => { e.view.open('/admin/admin-user', '_blank');}">管理员</el-menu-item>
                        <el-menu-item v-if="menu.authUserLoginLog" index="auth_user_login_log" route="/admin/user-login-log" @contextmenu="(e) => { e.view.open('/admin/user-login-log', '_blank');}">用户登录日志</el-menu-item>
                    </el-sub-menu>

                    <el-sub-menu v-if="menu.system" index="system">
                        <template #title>
                            <i class="iconfont icon-gears"/>
                            <span>系统管理</span>
                        </template>
                        <el-menu-item v-if="menu.systemJob" index="system_job" route="/admin/job/list" @contextmenu="(e) => { e.view.open('/admin/job/list', '_blank');}">定时任务</el-menu-item>
                    </el-sub-menu>
                </el-menu>
            </el-aside>
            <el-container class="admin-layout-main-container">
                <el-main>
                    <div class="admin-main-content">
                        <RouterView/>
                    </div>
                </el-main>
                <el-footer></el-footer>
            </el-container>
        </el-container>
    </el-container>
</template>

<style scoped>
.admin-layout-container {
    min-width: 860px;
    height: 100vh;
}

.admin-layout-header {
    height: 55px;
    line-height: 55px;
    padding: 0;
    display: -webkit-flex;
    display: flex;
    flex-flow: row nowrap;
    justify-content: space-between;
    background-color: #4285f4;
    color: white;
    /*border-bottom: 1px solid var(--el-border-color);*/
    box-shadow: var(--el-box-shadow-light);
}

.admin-layout-header div.title {
    display: -webkit-flex;
    display: flex;
    flex-flow: row nowrap;
}

.admin-layout-header div.logo {
    margin-left: 5px;
    height: 55px;
    width: 55px;
    background-image: url("../assets/images/logo.webp");
    background-repeat: no-repeat;
    background-position: center center;
    cursor: pointer;
}

.admin-layout-header div.text {
    padding-left: 10px;
    font-size: 24px;
    text-decoration: none;
    color: white;
}

.admin-layout-header div.user {
    padding-right: 10px;
    font-size: 14px;
    cursor: pointer;
}

.admin-layout-header div.user .iconfont {
    font-size: 18px;
    padding-left: 8px;
}

.admin-layout-aside {
    --el-menu-bg-color: var(--admin-main-bg-color);
    --el-menu-active-color: var(--el-color-primary);
    --el-menu-text-color: var(--el-text-color-primary);
    --el-menu-hover-text-color: var(--el-color-primary);
    --el-menu-hover-bg-color: var(--el-color-primary-light-9);
    --el-menu-item-height: 48px;
    --el-menu-sub-item-height: calc(var(--el-menu-item-height) - 4px);
    --el-menu-item-font-size: var(--el-font-size-base);
    --el-menu-item-hover-fill: var(--el-color-primary-light-9);
    --el-menu-border-color: var(--el-menu-bg-color);
    --el-menu-base-level-padding: 16px;
    --el-menu-level-padding: 20px;
    --el-menu-icon-width: 24px;

    background-color: var(--el-menu-bg-color);
}

.admin-layout-aside .el-sub-menu.is-active.is-opened {
    --el-menu-bg-color: #fbfbfb;
}

.admin-layout-aside .el-menu-item.is-active {
    background-color: var(--el-menu-hover-bg-color)
}

.admin-layout-aside .iconfont {
    font-size: 18px;
    padding-right: 6px;
    margin-top: -4px;
}

.admin-layout-main-container .el-main {
    --el-main-padding: 0;
}

.admin-nav-menu-link {
    display: block;
    width: 165px;
    margin-left: -5px;
    padding-left: 5px;
    text-decoration: none;
    color: var(--el-menu-text-color);
}

</style>