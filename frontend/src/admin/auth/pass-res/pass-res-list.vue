<script>
import {post, showSuccess, store} from "../../../core/prelude.js";
import PageHeader from '../../page-header.vue';
import GroupPassResGroupList from "../group-pass-res/group-pass-res-group-list.vue";

export default {
    name: "pass-res-list",
    components: {
        PageHeader,
        GroupPassResGroupList,
    },
    data() {
        return {
            store,
            cateNameQuery: "",
            nameQuery: "",
            currentPage: 1,
            pageSize: store.paginationDefaultPageSize,
            sortProp: "",
            sortOrder: "",
            passResList: [],
            passResCount: 0,
        };
    },
    created() {
        this.loadPassResList();
    },
    methods: {
        loadPassResList() {
            const that = this;
            post("/api/admin/pass_res_list", {
                cateName: that.cateNameQuery,
                name: that.nameQuery,
                currentPage: that.currentPage,
                pageSize: that.pageSize,
                sortProp: that.sortProp,
                sortOrder: that.sortOrder,
            }, function (res) {
                that.passResList = res.passResList;
                that.passResCount = res.passResCount;
            });
        },
        initData() {
            const that = this;
            post("/api/admin/pass_res_init_data", {}, function (res) {
                showSuccess(res.message);
                that.loadPassResList();
            });
        },
        showPassResGroupList(passResId) {
            this.$refs.groupPassResGroupList.show(passResId);
        },
    },
}
</script>

<template>
    <page-header menu="auth_pass_res">
        <el-breadcrumb-item>权限管理</el-breadcrumb-item>
        <el-breadcrumb-item>权限资源</el-breadcrumb-item>
    </page-header>
    <div class="page-main">
        <div class="page-action">
            <el-space>
                <el-button type="primary" plain @click="loadPassResList">
                    <i class="iconfont icon-refresh"/>刷新
                </el-button>
                <el-button type="success" plain @click="initData()">
                    <i class="iconfont icon-gears"/>初始化最新数据
                </el-button>
            </el-space>
        </div>
        <div class="page-query">
            <el-space>
                <el-input v-model="cateNameQuery" style="width: 220px" placeholder="类别查询">
                    <template #prepend>类别</template>
                </el-input>
                <el-input v-model="nameQuery" style="width: 220px" placeholder="名称查询">
                    <template #prepend>名称</template>
                </el-input>
                <el-button type="default" plain @click="loadPassResList"><i class="iconfont icon-search"/>查询</el-button>
            </el-space>
        </div>
        <div class="page-data">
            <div>
                <el-table ref="tblPassResList" :data="passResList" size="large" stripe style="width: 100%">
                    <el-table-column prop="id" type="index" label="序号" width="60" align="center" :index="(index) => (currentPage - 1) * pageSize + index + 1"/>
                    <el-table-column prop="cateName" label="类别" width="150"/>
                    <el-table-column prop="name" label="名称" width="150"/>
                    <el-table-column prop="description" label="描述" width="250"/>
                    <el-table-column prop="id" label="操作" min-width="200">
                        <template #default="cell">
                            <el-space>
                                <el-button size="small" type="primary" color="#626aef" plain @click="showPassResGroupList(cell.row.id)"><i class="iconfont icon-group"/>授权群组</el-button>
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
                        :total="passResCount"
                        @size-change="loadPassResList"
                        @current-change="loadPassResList"
                />
            </div>
        </div>
        <group-pass-res-group-list ref="groupPassResGroupList" :parent="this"/>
    </div>
</template>

<style scoped>

</style>