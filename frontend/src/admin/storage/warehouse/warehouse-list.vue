<script>
import {post, showConfirm, showError, showSuccess, store} from "../../../core/prelude.js";
import PageHeader from '../../page-header.vue';
import WarehouseDetail from "./warehouse-detail.vue";

export default {
    name: "warehouse-list",
    components: {
        PageHeader,
        WarehouseDetail,
    },
    data() {
        return {
            store,
            nameQuery: "",
            currentPage: 1,
            pageSize: store.paginationDefaultPageSize,
            sortProp: "",
            sortOrder: "",
            warehouseList: [],
            warehouseCount: 0,
        };
    },
    created() {
        this.loadWarehouseList();
    },
    methods: {
        loadWarehouseList() {
            const that = this;
            post("/api/admin/warehouse_list", {
                name: that.nameQuery,
                currentPage: that.currentPage,
                pageSize: that.pageSize,
                sortProp: that.sortProp,
                sortOrder: that.sortOrder,
            }, function (res) {
                that.warehouseList = res.warehouseList;
                that.warehouseCount = res.warehouseCount;
            });
        },
        warehouseListSortChange(data) {
            this.sortProp = data.prop;
            this.sortOrder = data.order;

            this.loadWarehouseList();
        },
        showWarehouseAdd() {
            this.$refs.warehouseDetail.show(0);
        },
        showWarehouseEdit(id) {
            if (!id) {
                const selRows = this.$refs.tblWarehouseList.getSelectionRows();
                if (selRows.length !== 1) {
                    showError("请选择一个要修改的仓库")
                    return;
                }

                id = selRows[0].id;
            }

            this.$refs.warehouseDetail.show(id);
        },
        deleteWarehouse() {
            const selRows = this.$refs.tblWarehouseList.getSelectionRows();
            if (selRows.length === 0) {
                showError("请选择要删除的仓库")
                return;
            }

            const idList = selRows.map(e => e.id);

            const that = this;
            showConfirm("确实要删除吗？", function () {
                post("/api/admin/warehouse_delete", {
                    idList: idList,
                }, function (res) {
                    showSuccess(res.message);
                    that.loadWarehouseList();
                });
            });
        },
    },
}
</script>

<template>
    <page-header menu="storage_warehouse">
        <el-breadcrumb-item>仓库</el-breadcrumb-item>
    </page-header>
    <div class="page-main">
        <div class="page-action">
            <el-space>
                <el-button type="primary" plain @click="loadWarehouseList">
                    <i class="iconfont icon-refresh"/>刷新
                </el-button>
                <el-button type="success" plain @click="showWarehouseAdd()">
                    <i class="iconfont icon-add"/>新增
                </el-button>
                <el-button type="primary" plain @click="showWarehouseEdit()">
                    <i class="iconfont icon-edit"/>编辑
                </el-button>
                <el-button type="danger" plain @click="deleteWarehouse()">
                    <i class="iconfont icon-delete"/>删除
                </el-button>
            </el-space>
        </div>
        <div class="page-query">
            <el-space>
                <el-input v-model="nameQuery" style="width: 280px" placeholder="仓库名称查询">
                    <template #prepend>仓库名称</template>
                </el-input>
                <el-button type="default" plain @click="loadWarehouseList"><i class="iconfont icon-search"/>查询</el-button>
            </el-space>
        </div>
        <div class="page-data">
            <div>
                <el-table ref="tblWarehouseList" :data="warehouseList" size="large" stripe style="width: 100%" @sort-change="warehouseListSortChange" @row-dblclick="(row) => showWarehouseEdit(row.id)">
                    <el-table-column prop="id" type="selection" width="50" align="center"/>
                    <el-table-column prop="id" type="index" label="序号" width="60" align="center" :index="(index) => (currentPage - 1) * pageSize + index + 1"/>
                    <el-table-column prop="code" label="编码" width="150">
                        <template #default="cell">
                            <div>
                                <el-button type="primary" link @click="showWarehouseEdit(cell.row.id)">{{ cell.row.code }}</el-button>
                            </div>
                        </template>
                    </el-table-column>
                    <el-table-column prop="name" label="名称" width="150">
                        <template #default="cell">
                            <div>
                                <el-button type="primary" link @click="showWarehouseEdit(cell.row.id)">{{ cell.row.name }}</el-button>
                            </div>
                        </template>
                    </el-table-column>
                    <el-table-column prop="description" label="描述" width="150"/>
                    <el-table-column prop="status" label="状态" width="150">
                        <template #default="cell">
                            <el-tag :type="cell.row.statusTag">{{ cell.row.statusName }}</el-tag>
                        </template>
                    </el-table-column>
                    <el-table-column prop="id" label="操作" min-width="200">
                        <template #default="cell">
                            <el-space>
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
                        :total="warehouseCount"
                        @size-change="loadWarehouseList"
                        @current-change="loadWarehouseList"
                />
            </div>
        </div>
        <warehouse-detail ref="warehouseDetail" :parent="this"/>
    </div>
</template>

<style scoped>

</style>