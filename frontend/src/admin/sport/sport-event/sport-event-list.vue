<script>
import {post, showConfirm, showError, showSuccess, store} from "../../../core/prelude.js";
import PageHeader from '../../page-header.vue';
import SportEventDetail from "./sport-event-detail.vue";

export default {
    name: "sport-event-list",
    components: {
        PageHeader,
        SportEventDetail,
    },
    data() {
        return {
            store,
            nameQuery: "",
            gradeQuery: 0,
            genderQuery: 0,
            typeQuery: 0,
            stageQuery: 0,
            currentPage: 1,
            pageSize: store.paginationDefaultPageSize,
            sortProp: "",
            sortOrder: "",
            sportEventList: [],
            sportEventCount: 0,
            gradeList: [],
            genderList: [],
            typeList: [],
            stageList: [],
        };
    },
    created() {
        this.loadSportEventList();
    },
    methods: {
        loadSportEventList() {
            const that = this;
            post("/api/admin/sport_event_list", {
                name: that.nameQuery,
                grade: that.gradeQuery,
                gender: that.genderQuery,
                type: that.typeQuery,
                stage: that.stageQuery,
                currentPage: that.currentPage,
                pageSize: that.pageSize,
                sortProp: that.sortProp,
                sortOrder: that.sortOrder,
            }, function (res) {
                that.sportEventList = res.sportEventList;
                that.sportEventCount = res.sportEventCount;
                that.gradeList = res.gradeList;
                that.genderList = res.genderList;
                that.typeList = res.typeList;
                that.stageList = res.stageList;
            });
        },
        sportEventListSortChange(data) {
            this.sortProp = data.prop;
            this.sortOrder = data.order;

            this.loadSportEventList();
        },
        showSportEventAdd() {
            this.$refs.sportEventDetail.show(0);
        },
        showSportEventEdit(id) {
            if (!id) {
                const selRows = this.$refs.tblSportEventList.getSelectionRows();
                if (selRows.length !== 1) {
                    showError("请选择一个要修改的比赛")
                    return;
                }

                id = selRows[0].id;
            }

            this.$refs.sportEventDetail.show(id);
        },
        deleteSportEvent() {
            const selRows = this.$refs.tblSportEventList.getSelectionRows();
            if (selRows.length === 0) {
                showError("请选择要删除的比赛")
                return;
            }

            const idList = selRows.map(e => e.id);

            const that = this;
            showConfirm("确实要删除吗？", function () {
                post("/api/admin/sport_event_delete", {
                    idList: idList,
                }, function (res) {
                    showSuccess(res.message);
                    that.loadSportEventList();
                });
            });
        },
        gotoSportEventScore(id) {
            this.$router.push(`/admin/sport/event/score/${id}`);
        },
    },
}
</script>

<template>
    <page-header menu="sport_event">
        <el-breadcrumb-item>比赛</el-breadcrumb-item>
    </page-header>
    <div class="page-main">
        <div class="page-action">
            <el-space>
                <el-button type="primary" plain @click="loadSportEventList">
                    <i class="iconfont icon-refresh"/>刷新
                </el-button>
                <el-button type="success" plain @click="showSportEventAdd()">
                    <i class="iconfont icon-add"/>新增
                </el-button>
                <el-button type="primary" plain @click="showSportEventEdit()">
                    <i class="iconfont icon-edit"/>编辑
                </el-button>
                <el-button type="danger" plain @click="deleteSportEvent()">
                    <i class="iconfont icon-delete"/>删除
                </el-button>
            </el-space>
        </div>
        <div class="page-query">
            <el-space>
                <el-input v-model="nameQuery" style="width: 250px" placeholder="比赛名称查询">
                    <template #prepend>比赛名称</template>
                </el-input>
                <el-select v-model.number="gradeQuery" placeholder="年级" style="width: 120px" @change="loadSportEventList">
                    <el-option :key="0" label="年级查询" :value="0"/>
                    <el-option v-for="item in gradeList" :key="item.id" :label="item.name" :value="item.id"/>
                </el-select>
                <el-select v-model.number="genderQuery" placeholder="性别" style="width: 120px" @change="loadSportEventList">
                    <el-option :key="0" label="性别查询" :value="0"/>
                    <el-option v-for="item in genderList" :key="item.id" :label="item.name" :value="item.id"/>
                </el-select>
                <el-select v-model.number="typeQuery" placeholder="类别" style="width: 120px" @change="loadSportEventList">
                    <el-option :key="0" label="类别查询" :value="0"/>
                    <el-option v-for="item in typeList" :key="item.id" :label="item.name" :value="item.id"/>
                </el-select>
                <el-select v-model.number="stageQuery" placeholder="预决赛" style="width: 120px" @change="loadSportEventList">
                    <el-option :key="0" label="预决赛查询" :value="0"/>
                    <el-option v-for="item in stageList" :key="item.id" :label="item.name" :value="item.id"/>
                </el-select>
                <el-button type="default" plain @click="loadSportEventList"><i class="iconfont icon-search"/>查询</el-button>
            </el-space>
        </div>
        <div class="page-data">
            <div>
                <el-table ref="tblSportEventList" :data="sportEventList" size="large" stripe style="width: 100%" @sort-change="sportEventListSortChange" @row-dblclick="(row) => showSportEventEdit(row.id)">
                    <el-table-column prop="id" type="selection" width="50" align="center"/>
                    <el-table-column prop="id" type="index" label="序号" width="60" align="center" :index="(index) => (currentPage - 1) * pageSize + index + 1"/>
                    <el-table-column prop="grade" label="年级" width="100" align="center"/>
                    <el-table-column prop="gender" label="性别" width="80" align="center">
                        <template #default="cell">
                            <el-tag :type="cell.row.genderTag" effect="light">{{ cell.row.gender }}</el-tag>
                        </template>
                    </el-table-column>
                    <el-table-column prop="name" label="名称" width="200"/>
                    <el-table-column prop="type" label="类型" width="100" align="center">
                        <template #default="cell">
                            <el-tag :type="cell.row.typeTag" effect="light">{{ cell.row.type }}</el-tag>
                        </template>
                    </el-table-column>
                    <el-table-column prop="stage" label="预决赛" width="100" align="center">
                        <template #default="cell">
                            <el-tag :type="cell.row.stageTag" effect="light">{{ cell.row.stage }}</el-tag>
                        </template>
                    </el-table-column>
                    <el-table-column prop="orderNum" label="排序号" width="80" align="center"/>
                    <el-table-column prop="id" label="操作" min-width="200">
                        <template #default="cell">
                            <el-space>
                                <el-button type="primary" @click="gotoSportEventScore(cell.row.id)">录入比赛成绩</el-button>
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
                        :total="sportEventCount"
                        @size-change="loadSportEventList"
                        @current-change="loadSportEventList"
                />
            </div>
        </div>
        <sport-event-detail ref="sportEventDetail" :parent="this"/>
    </div>
</template>

<style scoped>

</style>