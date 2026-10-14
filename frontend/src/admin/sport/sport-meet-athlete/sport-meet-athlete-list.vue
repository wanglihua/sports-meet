<script>
import {post, showConfirm, showError, showSuccess, store} from "../../../core/prelude.js";
import PageHeader from '../../page-header.vue';
import SportMeetAthleteDetail from "./sport-meet-athlete-detail.vue";

export default {
    name: "sport-meet-athlete-list",
    components: {
        PageHeader,
        SportMeetAthleteDetail,
    },
    data() {
        return {
            store,
            codeQuery: "",
            nameQuery: "",
            currentPage: 1,
            pageSize: store.paginationDefaultPageSize,
            sortProp: "",
            sortOrder: "",
            sportMeetAthleteList: [],
            sportMeetAthleteCount: 0,
        };
    },
    created() {
        this.loadSportMeetAthleteList();
    },
    methods: {
        loadSportMeetAthleteList() {
            const that = this;
            post("/api/admin/sport_meet_athlete_list", {
                code: that.codeQuery,
                name: that.nameQuery,
                currentPage: that.currentPage,
                pageSize: that.pageSize,
                sortProp: that.sortProp,
                sortOrder: that.sortOrder,
            }, function (res) {
                that.sportMeetAthleteList = res.sportMeetAthleteList;
                that.sportMeetAthleteCount = res.sportMeetAthleteCount;
            });
        },
        sportMeetAthleteListSortChange(data) {
            this.sortProp = data.prop;
            this.sortOrder = data.order;

            this.loadSportMeetAthleteList();
        },
        showSportMeetAthleteAdd() {
            this.$refs.sportMeetAthleteDetail.show(0);
        },
        showSportMeetAthleteEdit(id) {
            if (!id) {
                const selRows = this.$refs.tblSportMeetAthleteList.getSelectionRows();
                if (selRows.length !== 1) {
                    showError("请选择一个要修改的运动员")
                    return;
                }

                id = selRows[0].id;
            }

            this.$refs.sportMeetAthleteDetail.show(id);
        },
        deleteSportMeetAthlete() {
            const selRows = this.$refs.tblSportMeetAthleteList.getSelectionRows();
            if (selRows.length === 0) {
                showError("请选择要删除的运动员")
                return;
            }

            const idList = selRows.map(e => e.id);

            const that = this;
            showConfirm("确实要删除吗？", function () {
                post("/api/admin/sport_meet_athlete_delete", {
                    idList: idList,
                }, function (res) {
                    showSuccess(res.message);
                    that.loadSportMeetAthleteList();
                });
            });
        },
    },
}
</script>

<template>
    <page-header menu="sport_meet_athlete">
        <el-breadcrumb-item>运动员</el-breadcrumb-item>
    </page-header>
    <div class="page-main">
        <div class="page-action">
            <el-space>
                <el-button type="primary" plain @click="loadSportMeetAthleteList">
                    <i class="iconfont icon-refresh"/>刷新
                </el-button>
                <el-button type="success" plain @click="showSportMeetAthleteAdd()">
                    <i class="iconfont icon-add"/>新增
                </el-button>
                <el-button type="primary" plain @click="showSportMeetAthleteEdit()">
                    <i class="iconfont icon-edit"/>编辑
                </el-button>
                <el-button type="danger" plain @click="deleteSportMeetAthlete()">
                    <i class="iconfont icon-delete"/>删除
                </el-button>
            </el-space>
        </div>
        <div class="page-query">
            <el-space>
                <el-input v-model="codeQuery" style="width: 280px" placeholder="运动员号码查询">
                    <template #prepend>运动员号码</template>
                </el-input>
                <el-input v-model="nameQuery" style="width: 280px" placeholder="运动员名称查询">
                    <template #prepend>运动员名称</template>
                </el-input>
                <el-button type="default" plain @click="loadSportMeetAthleteList"><i class="iconfont icon-search"/>查询</el-button>
            </el-space>
        </div>
        <div class="page-data">
            <div>
                <el-table ref="tblSportMeetAthleteList" :data="sportMeetAthleteList" size="large" stripe style="width: 100%" @sort-change="sportMeetAthleteListSortChange" @row-dblclick="(row) => showSportMeetAthleteEdit(row.id)">
                    <el-table-column prop="id" type="selection" width="50" align="center"/>
                    <el-table-column prop="id" type="index" label="序号" width="60" align="center" :index="(index) => (currentPage - 1) * pageSize + index + 1"/>
                    <el-table-column prop="sportMeetId" label="运动会" width="150"/>
                    <el-table-column prop="code" label="号码" width="150"/>
                    <el-table-column prop="name" label="姓名" width="150"/>
                    <el-table-column prop="grade" label="年级" width="150"/>
                    <el-table-column prop="classNum" label="班级" width="150"/>
                    <el-table-column prop="gender" label="性别" width="150"/>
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
                        :total="sportMeetAthleteCount"
                        @size-change="loadSportMeetAthleteList"
                        @current-change="loadSportMeetAthleteList"
                />
            </div>
        </div>
        <sport-meet-athlete-detail ref="sportMeetAthleteDetail" :parent="this"/>
    </div>
</template>

<style scoped>

</style>