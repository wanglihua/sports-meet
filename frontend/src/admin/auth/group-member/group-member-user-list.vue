<script>
import {post, showSuccess, store} from "../../../core/prelude.js";

export default {
    name: "group-member-user-list",
    props: {
        parent: Object,
    },
    data() {
        return {
            store,
            visible: false,
            title: "群组成员列表",

            groupId: 0,

            loginNameQuery: "",
            userNameQuery: "",
            listModeQuery: 100,
            currentPage: 1,
            pageSize: store.paginationDefaultPageSize,
            sortProp: "",
            sortOrder: "",
            userList: [],
            userCount: 0,
            listModeList: [],
        };
    },
    methods: {
        show(groupId) {
            this.groupId = groupId;
            this.currentPage = 1;
            this.sortProp = "";
            this.sortOrder = "";

            this.loadUserList();

            this.visible = true;
        },
        hide() {
            this.userList = [];
            this.userCount = 0;
            this.visible = false;
        },
        loadUserList() {
            const that = this;
            post("/api/admin/group_member_user_list", {
                groupId: that.groupId,
                loginName: that.loginNameQuery,
                userName: that.userNameQuery,
                listMode: that.listModeQuery,
                currentPage: that.currentPage,
                pageSize: that.pageSize,
                sortProp: that.sortProp,
                sortOrder: that.sortOrder,
            }, function (res) {
                that.userList = res.userList;
                that.userCount = res.userCount;
                that.listModeList = res.listModeList;
            });
        },
        userListSortChange(data) {
            this.sortProp = data.prop;
            this.sortOrder = data.order;

            this.loadUserList();
        },
        addGroupMember(userId) {
            const that = this;
            post("/api/admin/group_member_add", {
                groupId: that.groupId,
                userId: userId,
            }, function (res) {
                showSuccess(res.message);
                that.loadUserList();
            });
        },
        removeGroupMember(userId) {
            const that = this;
            post("/api/admin/group_member_remove", {
                groupId: that.groupId,
                userId: userId,
            }, function (res) {
                showSuccess(res.message);
                that.loadUserList();
            });
        },
    },
}
</script>

<template>
    <el-dialog v-model="visible" :title="title" width="860" :draggable="true" :close-on-click-modal="false">
        <div class="member-user-query">
            <el-space>
                <el-input v-model="loginNameQuery" style="width: 240px" placeholder="登录名查询">
                    <template #prepend>登录名</template>
                </el-input>
                <el-input v-model="userNameQuery" style="width: 240px" placeholder="用户名查询">
                    <template #prepend>用户名</template>
                </el-input>
                <el-select v-model="listModeQuery" placeholder="列表模式" style="width: 120px" @change="loadUserList">
                    <el-option v-for="item in listModeList" :key="item.id" :label="item.name" :value="item.id"/>
                </el-select>
                <el-button type="default" plain @click="loadUserList"><i class="iconfont icon-search"/>查询</el-button>
            </el-space>
        </div>
        <div class="member-user-data">
            <el-table :data="userList" size="large" stripe style="width: 100%" @sort-change="userListSortChange">
                <el-table-column prop="id" type="index" label="序号" width="60" align="center" :index="(index) => (currentPage - 1) * pageSize + index + 1"/>
                <el-table-column prop="loginName" sortable label="登录名" width="150"/>
                <el-table-column prop="userName" label="用户名" width="150"/>
                <el-table-column prop="status" label="用户状态" width="150">
                    <template #default="cell">
                        <el-tag :type="cell.row.statusTag">{{ cell.row.statusName }}</el-tag>
                    </template>
                </el-table-column>
                <el-table-column prop="member" label="是否成员" width="120">
                    <template #default="cell">
                        <template v-if="cell.row.member === true">
                            <el-tag type="primary"><i class="iconfont icon-group"/>成员</el-tag>
                        </template>
                        <template v-else>
                            <el-tag type="warning">非成员</el-tag>
                        </template>
                    </template>
                </el-table-column>
                <el-table-column prop="id" label="操作" min-width="120">
                    <template #default="cell">
                        <el-space>
                            <template v-if="cell.row.member === true">
                                <el-button size="small" type="danger" plain @click="removeGroupMember(cell.row.id)"><i class="iconfont icon-delete"/>退出群组</el-button>
                            </template>
                            <template v-else>
                                <el-button size="small" type="success" plain @click="addGroupMember(cell.row.id)"><i class="iconfont icon-add"/>加入群组</el-button>
                            </template>
                        </el-space>
                    </template>
                </el-table-column>
                <template #empty>
                    <div class="member-user-empty">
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
        <template #footer>
            <el-space>
                <el-button @click="hide"><i class="iconfont icon-cancel"/>关闭</el-button>
            </el-space>
        </template>
    </el-dialog>
</template>

<style scoped>
.member-user-query {
    padding-bottom: 10px;
}

.member-user-data .el-pagination {
    margin: 18px 0 0 0;
}

.member-user-empty {
    padding: 40px 0;
}
</style>
