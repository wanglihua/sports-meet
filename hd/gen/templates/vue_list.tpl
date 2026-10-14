<script>
import {post, showConfirm, showError, showSuccess, store} from "../../../core/prelude.js";
import PageHeader from '../../page-header.vue';
import {{ entity.NamePascalCase }}Detail from "./{{ entity.NameKebabCase }}-detail.vue";

export default {
    name: "{{ entity.NameKebabCase }}-list",
    components: {
        PageHeader,
        {{ entity.NamePascalCase }}Detail,
    },
    data() {
        return {
            store,
            nameQuery: "",
            currentPage: 1,
            pageSize: store.paginationDefaultPageSize,
            sortProp: "",
            sortOrder: "",
            {{ entity.NameCamelCase }}List: [],
            {{ entity.NameCamelCase }}Count: 0,
        };
    },
    created() {
        this.load{{ entity.NamePascalCase }}List();
    },
    methods: {
        load{{ entity.NamePascalCase }}List() {
            const that = this;
            post("/api/admin/{{ entity.NameSnakeCase }}_list", {
                name: that.nameQuery,
                currentPage: that.currentPage,
                pageSize: that.pageSize,
                sortProp: that.sortProp,
                sortOrder: that.sortOrder,
            }, function (res) {
                that.{{ entity.NameCamelCase }}List = res.{{ entity.NameCamelCase }}List;
                that.{{ entity.NameCamelCase }}Count = res.{{ entity.NameCamelCase }}Count;
            });
        },
        {{ entity.NameCamelCase }}ListSortChange(data) {
            this.sortProp = data.prop;
            this.sortOrder = data.order;

            this.load{{ entity.NamePascalCase }}List();
        },
        show{{ entity.NamePascalCase }}Add() {
            this.$refs.{{ entity.NameCamelCase }}Detail.show(0);
        },
        show{{ entity.NamePascalCase }}Edit(id) {
            if (!id) {
                const selRows = this.$refs.tbl{{ entity.NamePascalCase }}List.getSelectionRows();
                if (selRows.length !== 1) {
                    showError("请选择一个要修改的{{ entity.Comment }}")
                    return;
                }

                id = selRows[0].id;
            }

            this.$refs.{{ entity.NameCamelCase }}Detail.show(id);
        },
        delete{{ entity.NamePascalCase }}() {
            const selRows = this.$refs.tbl{{ entity.NamePascalCase }}List.getSelectionRows();
            if (selRows.length === 0) {
                showError("请选择要删除的{{ entity.Comment }}")
                return;
            }

            const idList = selRows.map(e => e.id);

            const that = this;
            showConfirm("确实要删除吗？", function () {
                post("/api/admin/{{ entity.NameSnakeCase }}_delete", {
                    idList: idList,
                }, function (res) {
                    showSuccess(res.message);
                    that.load{{ entity.NamePascalCase }}List();
                });
            });
        },
    },
}
</script>

<template>
    <page-header menu="auth_{{ entity.NameSnakeCase }}">
        <el-breadcrumb-item>{{ entity.Comment }}</el-breadcrumb-item>
    </page-header>
    <div class="page-main">
        <div class="page-action">
            <el-space>
                <el-button type="primary" plain @click="load{{ entity.NamePascalCase }}List">
                    <i class="iconfont icon-refresh"/>刷新
                </el-button>
                <el-button type="success" plain @click="show{{ entity.NamePascalCase }}Add()">
                    <i class="iconfont icon-add"/>新增
                </el-button>
                <el-button type="primary" plain @click="show{{ entity.NamePascalCase }}Edit()">
                    <i class="iconfont icon-edit"/>编辑
                </el-button>
                <el-button type="danger" plain @click="delete{{ entity.NamePascalCase }}()">
                    <i class="iconfont icon-delete"/>删除
                </el-button>
            </el-space>
        </div>
        <div class="page-query">
            <el-space>
                <el-input v-model="nameQuery" style="width: 280px" placeholder="{{ entity.Comment }}名称查询">
                    <template #prepend>{{ entity.Comment }}名称</template>
                </el-input>
                <el-button type="default" plain @click="load{{ entity.NamePascalCase }}List"><i class="iconfont icon-search"/>查询</el-button>
            </el-space>
        </div>
        <div class="page-data">
            <div>
                <el-table ref="tbl{{ entity.NamePascalCase }}List" :data="{{ entity.NameCamelCase }}List" size="large" stripe style="width: 100%" @sort-change="{{ entity.NameCamelCase }}ListSortChange" @row-dblclick="(row) => show{{ entity.NamePascalCase }}Edit(row.id)">
                    <el-table-column prop="id" type="selection" width="50" align="center"/>
                    <el-table-column prop="id" type="index" label="序号" width="60" align="center" :index="(index) => (currentPage - 1) * pageSize + index + 1"/>{% for field in fieldListWithoutIdCreateUpdateTime %}
                    <el-table-column prop="{{ field.NameCamelCase }}" label="{{ field.Comment }}" width="150"/>{% endfor %}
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
                        :total="{{ entity.NameCamelCase }}Count"
                        @size-change="load{{ entity.NamePascalCase }}List"
                        @current-change="load{{ entity.NamePascalCase }}List"
                />
            </div>
        </div>
        <{{ entity.NameKebabCase }}-detail ref="{{ entity.NameCamelCase }}Detail" :parent="this"/>
    </div>
</template>

<style scoped>

</style>