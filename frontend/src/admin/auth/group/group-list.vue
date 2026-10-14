<script>
import {post, showConfirm, showError, showSuccess, store} from "../../../core/prelude.js";
import PageHeader from '../../page-header.vue';
import GroupDetail from "./group-detail.vue";
import GroupMemberUserList from "../group-member/group-member-user-list.vue";
import GroupPassResPassResList from "../group-pass-res/group-pass-res-pass-res-list.vue";
import SortCaret from "../../../core/sort-caret.vue";
import Copy from "../../../core/copy.vue";

export default {
    name: "group-list",
    components: {
        PageHeader,
        GroupDetail,
        GroupMemberUserList,
        GroupPassResPassResList,
        SortCaret,
        Copy,
    },
    data() {
        return {
            store,
            nameQuery: "",
            currentPage: 1,
            pageSize: store.paginationDefaultPageSize,
            sortProp: "",
            sortOrder: "",
            groupList: [],
            groupCount: 0,

            statusList: [],
        };
    },
    created() {
        this.loadGroupList();
    },
    methods: {
        loadGroupList() {
            const that = this;
            post("/api/admin/group_list", {
                name: that.nameQuery,
                currentPage: that.currentPage,
                pageSize: that.pageSize,
                sortProp: that.sortProp,
                sortOrder: that.sortOrder,
            }, function (res) {
                that.groupList = res.groupList;
                that.groupCount = res.groupCount;

                that.statusList = res.statusList;
            });
        },
        groupListSortChange(data) {
            this.sortProp = data.prop;
            this.sortOrder = data.order;

            this.loadGroupList();
        },
        showGroupAdd() {
            this.$refs.groupDetail.show(0);
        },
        showGroupEdit(id) {
            if (!id) {
                const selRows = this.$refs.tblGroupList.getSelectionRows();
                if (selRows.length !== 1) {
                    showError("请选择一个要修改的群组")
                    return;
                }

                id = selRows[0].id;
            }

            this.$refs.groupDetail.show(id);
        },
        deleteGroup() {
            const selRows = this.$refs.tblGroupList.getSelectionRows();
            if (selRows.length === 0) {
                showError("请选择要删除的群组")
                return;
            }

            const idList = selRows.map(e => e.id);

            const that = this;
            showConfirm("确实要删除吗？", function () {
                post("/api/admin/group_delete", {
                    idList: idList,
                }, function (res) {
                    showSuccess(res.message);
                    that.loadGroupList();
                });
            });
        },
        showGroupMemberList(groupId) {
            this.$refs.groupMemberUserList.show(groupId);
        },
        showGroupPassResList(groupId) {
            this.$refs.groupPassResPassResList.show(groupId);
        },
    },
}
</script>

<template>
    <page-header menu="auth_group">
        <el-breadcrumb-item>权限管理</el-breadcrumb-item>
        <el-breadcrumb-item>群组</el-breadcrumb-item>
    </page-header>
    <div class="page-main">
        <div class="page-action">
            <el-space>
                <el-button type="primary" plain @click="loadGroupList">
                    <i class="iconfont icon-refresh"/>刷新
                </el-button>
                <el-button type="success" plain @click="showGroupAdd()">
                    <i class="iconfont icon-add"/>新增
                </el-button>
                <el-button type="primary" plain @click="showGroupEdit()">
                    <i class="iconfont icon-edit"/>编辑
                </el-button>
                <el-button type="danger" plain @click="deleteGroup()">
                    <i class="iconfont icon-delete"/>删除
                </el-button>
            </el-space>
        </div>
        <div class="page-query">
            <el-space>
                <el-input v-model="nameQuery" style="width: 280px" placeholder="群组名称查询">
                    <template #prepend>群组名称</template>
                </el-input>
                <el-button type="default" plain @click="loadGroupList"><i class="iconfont icon-search"/>查询</el-button>
            </el-space>
        </div>
        <div class="page-data">
            <div>
                <el-table ref="tblGroupList" :data="groupList" size="large" stripe style="width: 100%" @sort-change="groupListSortChange" @row-dblclick="(row) => showGroupEdit(row.id)">
                    <el-table-column prop="id" type="selection" width="50" align="center"/>
                    <el-table-column prop="id" type="index" label="序号" width="60" align="center" :index="(index) => (currentPage - 1) * pageSize + index + 1"/>
                    <el-table-column width="150">
                        <template #header="cell">
                            <div>
                                <sort-caret prop="name" label="名称" :sort-prop="sortProp" :sort-order="sortOrder" :sort-method="groupListSortChange" :cell="cell"/>
                            </div>
                        </template>
                        <template #default="cell">
                            <div>
                                <el-button type="primary" link @click="showGroupEdit(cell.row.id)">{{ cell.row.name }}</el-button>
                                <Copy :text="cell.row.name"/>
                            </div>
                        </template>
                    </el-table-column>
                    <el-table-column prop="description" label="描述" width="250"/>
                    <el-table-column prop="id" label="操作" min-width="200">
                        <template #default="cell">
                            <el-space>
                                <el-button size="small" type="primary" color="#626aef" plain @click="showGroupMemberList(cell.row.id)"><i class="iconfont icon-group"/>成员列表</el-button>
                                <el-button size="small" type="primary" color="#626aef" plain @click="showGroupPassResList(cell.row.id)"><i class="iconfont icon-system-permission"/>权限列表</el-button>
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
                        :total="groupCount"
                        @size-change="loadGroupList"
                        @current-change="loadGroupList"
                />
            </div>
        </div>
        <group-detail ref="groupDetail" :parent="this"/>
        <group-member-user-list ref="groupMemberUserList" :parent="this"/>
        <group-pass-res-pass-res-list ref="groupPassResPassResList" :parent="this"/>
    </div>
</template>

<style scoped>

</style>