<script>
import {post, showSuccess, store} from "../../../core/prelude.js";

export default {
    name: "group-member-group-list",
    props: {
        parent: Object,
    },
    data() {
        return {
            store,
            visible: false,
            title: "用户群组列表",

            userId: 0,

            nameQuery: "",
            listModeQuery: 100,
            currentPage: 1,
            pageSize: store.paginationDefaultPageSize,
            sortProp: "",
            sortOrder: "",
            groupList: [],
            groupCount: 0,
            listModeList: [],
        };
    },
    methods: {
        show(userId) {
            this.userId = userId;
            this.currentPage = 1;
            this.sortProp = "";
            this.sortOrder = "";

            this.loadGroupList();

            this.visible = true;
        },
        hide() {
            this.groupList = [];
            this.groupCount = 0;
            this.visible = false;
        },
        loadGroupList() {
            const that = this;
            post("/api/admin/group_member_group_list", {
                userId: that.userId,
                name: that.nameQuery,
                listMode: that.listModeQuery,
                currentPage: that.currentPage,
                pageSize: that.pageSize,
                sortProp: that.sortProp,
                sortOrder: that.sortOrder,
            }, function (res) {
                that.groupList = res.groupList;
                that.groupCount = res.groupCount;
                that.listModeList = res.listModeList;
            });
        },
        groupListSortChange(data) {
            this.sortProp = data.prop;
            this.sortOrder = data.order;

            this.loadGroupList();
        },
        addGroupMember(groupId) {
            const that = this;
            post("/api/admin/group_member_add", {
                groupId: groupId,
                userId: that.userId,
            }, function (res) {
                showSuccess(res.message);
                that.loadGroupList();
            });
        },
        removeGroupMember(groupId) {
            const that = this;
            post("/api/admin/group_member_remove", {
                groupId: groupId,
                userId: that.userId,
            }, function (res) {
                showSuccess(res.message);
                that.loadGroupList();
            });
        },
    },
}
</script>

<template>
    <el-dialog v-model="visible" :title="title" width="760" :draggable="true" :close-on-click-modal="false">
        <div class="member-group-query">
            <el-space>
                <el-input v-model="nameQuery" style="width: 240px" placeholder="群组名称查询">
                    <template #prepend>群组名称</template>
                </el-input>
                <el-select v-model="listModeQuery" placeholder="列表模式" style="width: 120px" @change="loadGroupList">
                    <el-option v-for="item in listModeList" :key="item.id" :label="item.name" :value="item.id"/>
                </el-select>
                <el-button type="default" plain @click="loadGroupList"><i class="iconfont icon-search"/>查询</el-button>
            </el-space>
        </div>
        <div class="member-group-data">
            <el-table :data="groupList" size="large" stripe style="width: 100%" @sort-change="groupListSortChange">
                <el-table-column prop="id" type="index" label="序号" width="60" align="center" :index="(index) => (currentPage - 1) * pageSize + index + 1"/>
                <el-table-column prop="name" sortable label="群组名称" width="150"/>
                <el-table-column prop="description" label="描述" width="250"/>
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
                    <div class="member-group-empty">
                        <span>当前没有符合要求的数据</span>
                    </div>
                </template>
            </el-table>
            <el-pagination
                    v-model:current-page="currentPage"
                    v-model:page-size="pageSize"
                    :page-sizes="store.paginationPageSizes"
                    :layout="store.paginationLayout"
                    :total="groupCount"
                    @size-change="loadGroupList"
                    @current-change="loadGroupList"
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
.member-group-query {
    padding-bottom: 10px;
}

.member-group-data .el-pagination {
    margin: 18px 0 0 0;
}

.member-group-empty {
    padding: 40px 0;
}
</style>
