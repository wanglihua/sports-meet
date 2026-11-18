<script>
import {post, showConfirm, showError, showSuccess, store} from "../../../core/prelude.js";
import PageHeader from '../../page-header.vue';
import UserDetail from "./user-detail.vue";
import GroupMemberGroupList from "../group-member/group-member-group-list.vue";
import Copy from "../../../core/copy.vue";

export default {
    name: "user-list",
    components: {
        PageHeader,
        UserDetail,
        GroupMemberGroupList,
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
            userList: [],
            userCount: 0,

            statusList: [],
        };
    },
    created() {
        this.loadUserList();
    },
    methods: {
        loadUserList() {
            const that = this;
            post("/api/admin/user_list", {
                loginName: that.loginNameQuery,
                userName: that.userNameQuery,
                currentPage: that.currentPage,
                pageSize: that.pageSize,
                sortProp: that.sortProp,
                sortOrder: that.sortOrder,
            }, function (res) {
                that.userList = res.userList;
                that.userCount = res.userCount;

                that.statusList = res.statusList;
            });
        },
        userListSortChange(data) {
            this.sortProp = data.prop;
            this.sortOrder = data.order;

            this.loadUserList();
        },
        showUserAdd() {
            this.$refs.userDetail.show(0);
        },
        showUserEdit(id) {
            if (!id) {
                const selRows = this.$refs.tblUserList.getSelectionRows();
                if (selRows.length !== 1) {
                    showError("请选择一个要修改的用户")
                    return;
                }

                id = selRows[0].id;
            }

            this.$refs.userDetail.show(id);
        },
        deleteUser() {
            const selRows = this.$refs.tblUserList.getSelectionRows();
            if (selRows.length === 0) {
                showError("请选择要删除的用户")
                return;
            }

            const idList = selRows.map(e => e.id);

            const that = this;
            showConfirm("确实要删除吗？", function () {
                post("/api/admin/user_delete", {
                    idList: idList,
                }, function (res) {
                    showSuccess(res.message);
                    that.loadUserList();
                });
            });
        },
        showUserGroupList(userId) {
            this.$refs.groupMemberGroupList.show(userId);
        }
    },
}
</script>

<template>
    <page-header menu="auth_user">
        <el-breadcrumb-item>权限管理</el-breadcrumb-item>
        <el-breadcrumb-item>用户</el-breadcrumb-item>
    </page-header>
    <div class="page-main">
        <div class="page-action">
            <el-space>
                <el-button type="primary" plain @click="loadUserList">
                    <i class="iconfont icon-refresh"/>刷新
                </el-button>
                <el-button type="success" plain @click="showUserAdd()">
                    <i class="iconfont icon-add"/>新增
                </el-button>
                <el-button type="primary" plain @click="showUserEdit()">
                    <i class="iconfont icon-edit"/>编辑
                </el-button>
                <el-button type="danger" plain @click="deleteUser()">
                    <i class="iconfont icon-delete"/>删除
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
                <el-button type="default" plain @click="loadUserList"><i class="iconfont icon-search"/>查询</el-button>
            </el-space>
        </div>
        <div class="page-data">
            <div>
                <el-table ref="tblUserList" :data="userList" size="large" stripe style="width: 100%" @sort-change="userListSortChange" @row-dblclick="(row) => showUserEdit(row.id)">
                    <el-table-column prop="id" type="selection" width="50" align="center"/>
                    <el-table-column prop="id" type="index" label="序号" width="60" align="center" :index="(index) => (currentPage - 1) * pageSize + index + 1"/>
                    <el-table-column prop="loginName" sortable label="登录名" width="150">
                        <template #default="cell">
                            <div>
                                <el-button type="primary" link @click="showUserEdit(cell.row.id)">{{ cell.row.loginName }}</el-button>
                                <Copy :text="cell.row.loginName" />
                            </div>
                        </template>
                    </el-table-column>
                    <el-table-column prop="userName" label="用户名" width="150">
                        <template #default="cell">
                            <div>
                                <el-button type="primary" link @click="showUserEdit(cell.row.id)">{{ cell.row.userName }}</el-button>
                                <Copy :text="cell.row.userName" />
                            </div>
                        </template>
                    </el-table-column>
                    <el-table-column prop="lastLoginTime" label="最近登录" width="150"/>
                    <el-table-column prop="status" label="状态" width="150">
                        <template #default="cell">
                            <el-tag :type="cell.row.status.tag">{{ cell.row.status.name }}</el-tag>
                        </template>
                    </el-table-column>
                    <el-table-column prop="id" label="操作" min-width="300">
                        <template #default="cell">
                            <el-space>
                                <el-button size="small" type="primary" color="#626aef" plain @click="showUserGroupList(cell.row.id)"><i class="iconfont icon-group"/>所在群组</el-button>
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
                        :total="userCount"
                        @size-change="loadUserList"
                        @current-change="loadUserList"
                />
            </div>
        </div>
        <user-detail ref="userDetail" :parent="this"/>
        <group-member-group-list ref="groupMemberGroupList" :parent="this"/>
    </div>
</template>

<style scoped>

</style>