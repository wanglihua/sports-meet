<script>
import {post, showConfirm, showError, showSuccess, store} from "../../../core/prelude.js";
import PageHeader from '../../page-header.vue';
import SportEventScoreDetail from "./sport-event-score-detail.vue";

export default {
    name: "sport-event-score-list",
    components: {
        PageHeader,
        SportEventScoreDetail,
    },
    data() {
        return {
            store,
            eventId: 0,
            codeQuery: "",
            nameQuery: "",
            currentPage: 1,
            pageSize: store.paginationDefaultPageSize,
            sortProp: "",
            sortOrder: "",
            sportEventScoreList: [],
            sportEventScoreCount: 0,
        };
    },
    created() {
        this.eventId = this.$route.params.eventId;
        this.loadSportEventScoreList();
    },
    methods: {
        loadSportEventScoreList() {
            const that = this;
            post("/api/admin/sport_event_score_list", {
                eventId: this.eventId,
                code: that.codeQuery,
                name: that.nameQuery,
                currentPage: that.currentPage,
                pageSize: that.pageSize,
                sortProp: that.sortProp,
                sortOrder: that.sortOrder,
            }, function (res) {
                that.sportEventScoreList = res.sportEventScoreList;
                that.sportEventScoreCount = res.sportEventScoreCount;
            });
        },
        sportEventScoreListSortChange(data) {
            this.sortProp = data.prop;
            this.sortOrder = data.order;

            this.loadSportEventScoreList();
        },
        showSportEventScoreAdd() {
            this.$refs.sportEventScoreDetail.show(0);
        },
        showSportEventScoreEdit(id) {
            if (!id) {
                const selRows = this.$refs.tblSportEventScoreList.getSelectionRows();
                if (selRows.length !== 1) {
                    showError("请选择一个要修改的比赛得分")
                    return;
                }

                id = selRows[0].id;
            }

            this.$refs.sportEventScoreDetail.show(id);
        },
        deleteSportEventScore() {
            const selRows = this.$refs.tblSportEventScoreList.getSelectionRows();
            if (selRows.length === 0) {
                showError("请选择要删除的比赛得分")
                return;
            }

            const idList = selRows.map(e => e.id);

            const that = this;
            showConfirm("确实要删除吗？", function () {
                post("/api/admin/sport_event_score_delete", {
                    idList: idList,
                }, function (res) {
                    showSuccess(res.message);
                    that.loadSportEventScoreList();
                });
            });
        },
    },
}
</script>

<template>
    <page-header menu="auth_sport_event_score">
        <el-breadcrumb-item>比赛得分</el-breadcrumb-item>
    </page-header>
    <div class="page-main">
        <div class="page-action">
            <el-space>
                <el-button type="primary" plain @click="loadSportEventScoreList">
                    <i class="iconfont icon-refresh"/>刷新
                </el-button>
                <el-button type="success" plain @click="showSportEventScoreAdd()">
                    <i class="iconfont icon-add"/>新增
                </el-button>
                <el-button type="primary" plain @click="showSportEventScoreEdit()">
                    <i class="iconfont icon-edit"/>编辑
                </el-button>
                <el-button type="danger" plain @click="deleteSportEventScore()">
                    <i class="iconfont icon-delete"/>删除
                </el-button>
            </el-space>
        </div>
        <div class="page-query">
            <el-space>
                <el-input v-model="codeQuery" style="width: 280px" placeholder="比赛得分号码查询">
                    <template #prepend>比赛得分号码</template>
                </el-input>
                <el-input v-model="nameQuery" style="width: 280px" placeholder="比赛得分名称查询">
                    <template #prepend>比赛得分名称</template>
                </el-input>
                <el-button type="default" plain @click="loadSportEventScoreList"><i class="iconfont icon-search"/>查询</el-button>
            </el-space>
        </div>
        <div class="page-data">
            <div>
                <el-table ref="tblSportEventScoreList" :data="sportEventScoreList" size="large" stripe style="width: 100%" @sort-change="sportEventScoreListSortChange" @row-dblclick="(row) => showSportEventScoreEdit(row.id)">
                    <el-table-column prop="id" type="selection" width="50" align="center"/>
                    <el-table-column prop="id" type="index" label="序号" width="60" align="center" :index="(index) => (currentPage - 1) * pageSize + index + 1"/>
                    <el-table-column prop="sportMeetId" label="运动会" width="150"/>
                    <el-table-column prop="sportEventId" label="比赛" width="150"/>
                    <el-table-column prop="code" label="号码" width="150"/>
                    <el-table-column prop="grade" label="年级" width="150"/>
                    <el-table-column prop="classNum" label="班级" width="150"/>
                    <el-table-column prop="gender" label="性别" width="150"/>
                    <el-table-column prop="name" label="姓名" width="150"/>
                    <el-table-column prop="score" label="得分" width="150"/>
                    <el-table-column prop="rank" label="名次" width="150"/>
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
                        :total="sportEventScoreCount"
                        @size-change="loadSportEventScoreList"
                        @current-change="loadSportEventScoreList"
                />
            </div>
        </div>
        <sport-event-score-detail ref="sportEventScoreDetail" :parent="this"/>
    </div>
</template>

<style scoped>

</style>