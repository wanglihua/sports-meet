<script>
import {post, showSuccess, store} from "../../../core/prelude.js";

export default {
    name: "group-pass-res-pass-res-list",
    props: {
        parent: Object,
    },
    data() {
        return {
            store,
            visible: false,
            title: "授权资源列表",

            groupId: 0,

            cateNameQuery: "",
            nameQuery: "",
            listModeQuery: 100,
            currentPage: 1,
            pageSize: store.paginationDefaultPageSize,
            sortProp: "",
            sortOrder: "",
            passResList: [],
            passResCount: 0,
            listModeList: [],
        };
    },
    methods: {
        show(groupId) {
            this.groupId = groupId;
            this.currentPage = 1;
            this.sortProp = "";
            this.sortOrder = "";

            this.loadPassResList();

            this.visible = true;
        },
        hide() {
            this.passResList = [];
            this.passResCount = 0;
            this.visible = false;
        },
        loadPassResList() {
            const that = this;
            post("/api/admin/group_pass_res_pass_res_list", {
                groupId: that.groupId,
                cateName: that.cateNameQuery,
                name: that.nameQuery,
                listMode: that.listModeQuery,
                currentPage: that.currentPage,
                pageSize: that.pageSize,
                sortProp: that.sortProp,
                sortOrder: that.sortOrder,
            }, function (res) {
                that.passResList = res.passResList;
                that.passResCount = res.passResCount;
                that.listModeList = res.listModeList;
            });
        },
        passResListSortChange(data) {
            this.sortProp = data.prop;
            this.sortOrder = data.order;

            this.loadPassResList();
        },
        addGroupPassRes(passResId) {
            const that = this;
            post("/api/admin/group_pass_res_add", {
                groupId: that.groupId,
                passResId: passResId,
            }, function (res) {
                showSuccess(res.message);
                that.loadPassResList();
            });
        },
        removeGroupPassRes(passResId) {
            const that = this;
            post("/api/admin/group_pass_res_remove", {
                groupId: that.groupId,
                passResId: passResId,
            }, function (res) {
                showSuccess(res.message);
                that.loadPassResList();
            });
        },
    },
}
</script>

<template>
    <el-dialog v-model="visible" :title="title" width="860" :draggable="true" :close-on-click-modal="false">
        <div class="group-pass-res-query">
            <el-space>
                <el-input v-model="cateNameQuery" style="width: 240px" placeholder="类别查询">
                    <template #prepend>类别</template>
                </el-input>
                <el-input v-model="nameQuery" style="width: 240px" placeholder="名称查询">
                    <template #prepend>名称</template>
                </el-input>
                <el-select v-model="listModeQuery" placeholder="列表模式" style="width: 120px" @change="loadPassResList">
                    <el-option v-for="item in listModeList" :key="item.id" :label="item.name" :value="item.id"/>
                </el-select>
                <el-button type="default" plain @click="loadPassResList"><i class="iconfont icon-search"/>查询</el-button>
            </el-space>
        </div>
        <div class="group-pass-res-data">
            <el-table :data="passResList" size="large" stripe style="width: 100%" @sort-change="passResListSortChange">
                <el-table-column prop="id" type="index" label="序号" width="60" align="center" :index="(index) => (currentPage - 1) * pageSize + index + 1"/>
                <el-table-column prop="cateName" label="类别" width="150"/>
                <el-table-column prop="name" label="名称" width="150"/>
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
                    <div class="group-pass-res-empty">
                        <span>当前没有符合要求的数据</span>
                    </div>
                </template>
            </el-table>
            <el-pagination
                    v-model:current-page="currentPage"
                    v-model:page-size="pageSize"
                    :page-sizes="store.paginationPageSizes"
                    :layout="store.paginationLayout"
                    :total="passResCount"
                    @size-change="loadPassResList"
                    @current-change="loadPassResList"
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
.group-pass-res-query {
    padding-bottom: 10px;
}

.group-pass-res-data .el-pagination {
    margin: 18px 0 0 0;
}

.group-pass-res-empty {
    padding: 40px 0;
}
</style>
