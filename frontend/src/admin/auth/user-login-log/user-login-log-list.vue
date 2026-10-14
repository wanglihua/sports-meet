<script>
import {post, store} from "../../../core/prelude.js";
import PageHeader from '../../page-header.vue';
import Copy from "../../../core/copy.vue";

export default {
    name: "user-login-log-list",
    components: {
        PageHeader,
        Copy,
    },
    data() {
        return {
            store,
            loginNameQuery: "",
            userNameQuery: "",
            currentPage: 1,
            pageSize: store.paginationDefaultPageSize,
            sortProp: "",
            sortOrder: "",
            userLoginLogList: [],
            userLoginLogCount: 0,
        };
    },
    created() {
        this.loadUserLoginLogList();
    },
    methods: {
        loadUserLoginLogList() {
            const that = this;
            post("/api/admin/user_login_log_list", {
                loginName: that.loginNameQuery,
                userName: that.userNameQuery,
                currentPage: that.currentPage,
                pageSize: that.pageSize,
                sortProp: that.sortProp,
                sortOrder: that.sortOrder,
            }, function (res) {
                that.userLoginLogList = res.userLoginLogList;
                that.userLoginLogCount = res.userLoginLogCount;
            });
        },
    },
}
</script>

<template>
    <page-header menu="auth_user_login_log">
        <el-breadcrumb-item>权限管理</el-breadcrumb-item>
        <el-breadcrumb-item>用户登录日志</el-breadcrumb-item>
    </page-header>
    <div class="page-main">
        <div class="page-action">
            <el-space>
                <el-button type="primary" plain @click="loadUserLoginLogList">
                    <i class="iconfont icon-refresh"/>刷新
                </el-button>
            </el-space>
        </div>
        <div class="page-query">
            <el-space>
                <el-input v-model="loginNameQuery" style="width: 280px" placeholder="登录名查询">
                    <template #prepend>登录名</template>
                </el-input>
                <el-input v-model="userNameQuery" style="width: 280px" placeholder="用户名查询">
                    <template #prepend>用户名</template>
                </el-input>
                <el-button type="default" plain @click="loadUserLoginLogList"><i class="iconfont icon-search"/>查询</el-button>
            </el-space>
        </div>
        <div class="page-data">
            <div>
                <el-table ref="tblUserLoginLogList" :data="userLoginLogList" size="large" stripe style="width: 100%">
                    <el-table-column prop="id" type="index" label="序号" width="60" align="center" :index="(index) => (currentPage - 1) * pageSize + index + 1"/>
                    <el-table-column prop="loginName" label="登录名" width="150">
                        <template #default="cell">
                            <div>
                                <span>{{ cell.row.loginName }}</span>
                                <Copy :text="cell.row.loginName"/>
                            </div>
                        </template>
                    </el-table-column>
                    <el-table-column prop="userName" label="用户名" width="150">
                        <template #default="cell">
                            <div>
                                <span>{{ cell.row.userName }}</span>
                                <Copy :text="cell.row.userName"/>
                            </div>
                        </template>
                    </el-table-column>
                    <el-table-column prop="ipAddress" label="IP地址" width="250"/>
                    <el-table-column prop="userAgent" label="用户代理"/>

                    <template #empty>
                        <div class="data-empty">
                            <span>当前没有符合要求的数据</span>
                        </div>
                    </template>
                </el-table>
                <el-pagination
                        v-model:current-page="currentPage"
                        v-model:page-size="pageSize"
                        :page-sizes="store.paginationPageSizes"
                        :layout="store.paginationLayout"
                        :total="userLoginLogCount"
                        @size-change="loadUserLoginLogList"
                        @current-change="loadUserLoginLogList"
                />
            </div>
        </div>
    </div>
</template>

<style scoped>

</style>