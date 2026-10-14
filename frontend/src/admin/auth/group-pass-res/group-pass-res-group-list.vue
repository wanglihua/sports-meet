<script>
import {post, showSuccess, store} from "../../../core/prelude.js";

export default {
    name: "group-pass-res-group-list",
    props: {
        parent: Object,
    },
    data() {
        return {
            store,
            visible: false,
            title: "授权群组列表",

            passResId: 0,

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
        show(passResId) {
            this.passResId = passResId;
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
            post("/api/admin/group_pass_res_group_list", {
                passResId: that.passResId,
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
        addGroupPassRes(groupId) {
            const that = this;
            post("/api/admin/group_pass_res_add", {
                groupId: groupId,
                passResId: that.passResId,
            }, function (res) {
                showSuccess(res.message);
                that.loadGroupList();
            });
        },
        removeGroupPassRes(groupId) {
            const that = this;
            post("/api/admin/group_pass_res_remove", {
                groupId: groupId,
                passResId: that.passResId,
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
        <div class="pass-res-group-query">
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
        <div class="pass-res-group-data">
            <el-table :data="groupList" size="large" stripe style="width: 100%" @sort-change="groupListSortChange">
                <el-table-column prop="id" type="index" label="序号" width="60" align="center" :index="(index) => (currentPage - 1) * pageSize + index + 1"/>
                <el-table-column prop="name" sortable label="群组名称" width="150"/>
                <el-table-column prop="description" label="描述" width="220"/>
                <el-table-column prop="auth" label="是否授权" width="120">
                    <template #default="cell">
                        <template v-if="cell.row.auth === true">
                            <el-tag type="primary"><i class="iconfont icon-system-permission"/>已授权</el-tag>
                        </template>
                        <template v-else>
                            <el-tag type="warning">未授权</el-tag>
                        </template>
                    </template>
                </el-table-column>
                <el-table-column prop="id" label="操作" min-width="120">
                    <template #default="cell">
                        <el-space>
                            <template v-if="cell.row.auth === true">
                                <el-button size="small" type="danger" plain @click="removeGroupPassRes(cell.row.id)"><i class="iconfont icon-delete"/>取消授权</el-button>
                            </template>
                            <template v-else>
                                <el-button size="small" type="success" plain @click="addGroupPassRes(cell.row.id)"><i class="iconfont icon-add"/>添加授权</el-button>
                            </template>
                        </el-space>
                    </template>
                </el-table-column>
                <template #empty>
                    <div class="pass-res-group-empty">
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
.pass-res-group-query {
    padding-bottom: 10px;
}

.pass-res-group-data .el-pagination {
    margin: 18px 0 0 0;
}

.pass-res-group-empty {
    padding: 40px 0;
}
</style>
