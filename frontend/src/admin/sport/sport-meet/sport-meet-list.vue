<script>
import {post, showConfirm, showError, showSuccess, store} from "../../../core/prelude.js";
import PageHeader from '../../page-header.vue';
import SportMeetDetail from "./sport-meet-detail.vue";

export default {
    name: "sport-meet-list",
    components: {
        PageHeader,
        SportMeetDetail,
    },
    data() {
        return {
            store,
            nameQuery: "",
            currentPage: 1,
            pageSize: store.paginationDefaultPageSize,
            sortProp: "",
            sortOrder: "",
            sportMeetList: [],
            sportMeetCount: 0,
        };
    },
    created() {
        this.loadSportMeetList();
    },
    methods: {
        loadSportMeetList() {
            const that = this;
            post("/api/admin/sport_meet_list", {
                name: that.nameQuery,
                currentPage: that.currentPage,
                pageSize: that.pageSize,
                sortProp: that.sortProp,
                sortOrder: that.sortOrder,
            }, function (res) {
                that.sportMeetList = res.sportMeetList;
                that.sportMeetCount = res.sportMeetCount;
            });
        },
        sportMeetListSortChange(data) {
            this.sortProp = data.prop;
            this.sortOrder = data.order;

            this.loadSportMeetList();
        },
        showSportMeetAdd() {
            this.$refs.sportMeetDetail.show(0);
        },
        showSportMeetEdit(id) {
            if (!id) {
                const selRows = this.$refs.tblSportMeetList.getSelectionRows();
                if (selRows.length !== 1) {
                    showError("请选择一个要修改的运动会")
                    return;
                }

                id = selRows[0].id;
            }

            this.$refs.sportMeetDetail.show(id);
        },
        deleteSportMeet() {
            const selRows = this.$refs.tblSportMeetList.getSelectionRows();
            if (selRows.length === 0) {
                showError("请选择要删除的运动会")
                return;
            }

            const idList = selRows.map(e => e.id);

            const that = this;
            showConfirm("确实要删除吗？", function () {
                post("/api/admin/sport_meet_delete", {
                    idList: idList,
                }, function (res) {
                    showSuccess(res.message);
                    that.loadSportMeetList();
                });
            });
        },
        setSportMeetCurrent(id) {
            const that = this;
            showConfirm("确实要设置为当前举行中吗？", function () {
                post("/api/admin/sport_meet_set_current", {
                    id: id,
                }, function (res) {
                    store.loadLogoTitle();
                    showSuccess(res.message);
                    that.loadSportMeetList();
                });
            });
        }
    },
}
</script>

<template>
    <page-header menu="sport_meet">
        <el-breadcrumb-item>运动会</el-breadcrumb-item>
    </page-header>
    <div class="page-main">
        <div class="page-action">
            <el-space>
                <el-button type="primary" plain @click="loadSportMeetList">
                    <i class="iconfont icon-refresh"/>刷新
                </el-button>
                <el-button type="success" plain @click="showSportMeetAdd()">
                    <i class="iconfont icon-add"/>新增
                </el-button>
                <el-button type="primary" plain @click="showSportMeetEdit()">
                    <i class="iconfont icon-edit"/>编辑
                </el-button>
                <el-button type="danger" plain @click="deleteSportMeet()">
                    <i class="iconfont icon-delete"/>删除
                </el-button>
            </el-space>
        </div>
        <div class="page-query">
            <el-space>
                <el-input v-model="nameQuery" style="width: 280px" placeholder="名称查询">
                    <template #prepend>名称</template>
                </el-input>
                <el-button type="default" plain @click="loadSportMeetList"><i class="iconfont icon-search"/>查询</el-button>
            </el-space>
        </div>
        <div class="page-data">
            <div>
                <el-table ref="tblSportMeetList" :data="sportMeetList" size="large" stripe style="width: 100%" @sort-change="sportMeetListSortChange" @row-dblclick="(row) => showSportMeetEdit(row.id)">
                    <el-table-column prop="id" type="selection" width="50" align="center"/>
                    <el-table-column prop="id" type="index" label="序号" width="60" align="center" :index="(index) => (currentPage - 1) * pageSize + index + 1"/>
                    <el-table-column prop="name" label="名称" width="250"/>
                    <el-table-column prop="current" label="当前举行" width="150">
                        <template #default="cell">
                            <template v-if="cell.row.current === true">
                                <el-tag type="primary" effect="dark">当前举行中</el-tag>
                            </template>
                            <template v-else>
                                <el-tag type="info" effect="plain">当前未举行</el-tag>
                            </template>
                        </template>
                    </el-table-column>
                    <el-table-column prop="id" label="操作" min-width="200">
                        <template #default="cell">
                            <el-space>
                                <template v-if="cell.row.current !== true">
                                    <el-button size="small" type="primary" plain @click="setSportMeetCurrent(cell.row.id)">设置为当前举行中</el-button>
                                </template>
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
                        :total="sportMeetCount"
                        @size-change="loadSportMeetList"
                        @current-change="loadSportMeetList"
                />
            </div>
        </div>
        <sport-meet-detail ref="sportMeetDetail" :parent="this"/>
    </div>
</template>

<style scoped>

</style>