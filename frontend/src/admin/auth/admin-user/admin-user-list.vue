<script>
import {post, showConfirm, showSuccess, store} from "../../../core/prelude.js";
import PageHeader from '../../page-header.vue';
import AdminUserAdd from "./admin-user-add.vue";
import Copy from "../../../core/copy.vue";

export default {
    name: "admin-user-list",
    components: {
        PageHeader,
        AdminUserAdd,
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
            adminUserList: [],
            adminUserTotal: 0,
        };
    },
    created() {
        this.loadAdminUserList();
    },
    methods: {
        loadAdminUserList() {
            const that = this;
            post("/api/admin/admin_user_list", {
                loginName: that.loginNameQuery,
                userName: that.userNameQuery,
                currentPage: that.currentPage,
                pageSize: that.pageSize,
                sortProp: that.sortProp,
                sortOrder: that.sortOrder,
            }, function (res) {
                that.adminUserList = res.adminUserList;
                that.adminUserTotal = res.adminUserTotal;
            });
        },
        adminUserListSortChange(data) {
            this.sortProp = data.prop;
            this.sortOrder = data.order;

            this.loadAdminUserList();
        },
        showAdminUserAdd() {
            this.$refs.adminUserAdd.show();
        },
        removeAdminUser(userId) {
            const that = this;
            showConfirm("确实要移除吗？", function () {
                post("/api/admin/admin_user_remove", {
                    userId: userId,
                }, function (res) {
                    showSuccess(res.message);
                    that.loadAdminUserList();
                });
            });
        },
    },
}
</script>

<template>
    <page-header menu="auth_admin_user">
        <el-breadcrumb-item>权限管理</el-breadcrumb-item>
        <el-breadcrumb-item>管理员</el-breadcrumb-item>
    </page-header>
    <div class="page-main">
        <div class="page-action">
            <el-space>
                <el-button type="primary" plain @click="loadAdminUserList">
                    <i class="iconfont icon-refresh"/>刷新
                </el-button>
                <el-button type="success" plain @click="showAdminUserAdd()">
                    <i class="iconfont icon-add"/>新增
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
                <el-button type="default" plain @click="loadAdminUserList"><i class="iconfont icon-search"/>查询</el-button>
            </el-space>
        </div>
        <div class="page-data">
            <div>
                <el-table ref="tblAdminUserList" :data="adminUserList" size="large" stripe style="width: 100%" @sort-change="adminUserListSortChange">
                    <el-table-column prop="id" type="selection" width="50" align="center"/>
                    <el-table-column prop="id" type="index" label="序号" width="60" align="center" :index="(index) => (currentPage - 1) * pageSize + index + 1"/>
                    <el-table-column prop="loginName" sortable label="登录名" width="150">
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
                    <el-table-column prop="createTime" sortable label="添加时间" width="150"/>
                    <el-table-column prop="id" label="操作" min-width="200">
                        <template #default="cell">
                            <el-space>
                                <el-button size="small" type="danger" plain @click="removeAdminUser(cell.row.userId)"><i class="iconfont icon-delete"/>移除</el-button>
                            </el-space>
                        </template>
                    </el-table-column>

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
                        :total="adminUserTotal"
                        @size-change="loadAdminUserList"
                        @current-change="loadAdminUserList"
                />
            </div>
        </div>
        <admin-user-add ref="adminUserAdd" :parent="this"/>
    </div>
</template>

<style scoped>

</style>
