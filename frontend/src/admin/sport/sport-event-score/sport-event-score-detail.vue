<script>
import {post, showSuccess} from "../../../core/prelude.js";

export default {
    name: "sportEventScore-detail",
    props: {
        parent: Object,
    },
    data() {
        return {
            visible: false,
            title: "详细",

            sportEventScore: {},
            gradeList: [],
            classList: [],
        };
    },
    methods: {
        show(eventId, id) {
            if (id <= 0) {
                this.title = "比赛得分新增";
            }

            if (id > 0) {
                this.title = "比赛得分编辑";
            }

            this.sportEventScore = {};

            const that = this;
            post("/api/admin/sport_event_score_detail", {
                eventId: eventId,
                id: id,
            }, function (res) {
                that.sportEventScore = res.sportEventScore;
                that.gradeList = res.gradeList;
                that.classList = res.classList;

                if (that.sportEventScore.score === "0") {
                    that.sportEventScore.score = 0;
                }

                that.visible = true;
            });
        },
        hide() {
            this.visible = false;
            this.sportEventScore = {};
            this.$refs.detailForm.resetFields();
        },
        saveGroup() {
            const that = this;
            this.$refs.detailForm.validate((valid, fields) => {
                if (valid === true) {
                    post("/api/admin/sport_event_score_save", that.sportEventScore, function (res) {
                        showSuccess(res.message);
                        that.hide();
                        that.parent.loadSportEventScoreList();
                    });
                }
            });
        },
    },
}
</script>

<template>
    <el-dialog v-model="visible" :title="title" width="620" :draggable="true" :close-on-click-modal="false">
        <el-form ref="detailForm" :model="sportEventScore" size="large" label-width="80px" label-position="right">
            <el-row :gutter="15">
                <el-col :span="24">
                    <el-form-item
                            label="号码" prop="code"
                            :rules="[{required: true, message: '号码不能为空'},{max: 255, message: '号码不能超过255个字符'},]"
                    >
                        <el-input v-model="sportEventScore.code" placeholder="号码" maxlength="255"/>
                    </el-form-item>
                </el-col>
            </el-row>
            <el-row :gutter="15">
                <el-col :span="24">
                    <el-form-item
                            label="年级" prop="grade"
                            :rules="[{required: true, message: '年级不能为空'},]"
                    >
                        <el-select v-model.number="sportEventScore.grade" placeholder="年级" disabled>
                            <el-option v-for="item in gradeList" :key="item.id" :label="item.name" :value="item.id"/>
                        </el-select>
                    </el-form-item>
                </el-col>
            </el-row>
            <el-row :gutter="15">
                <el-col :span="24">
                    <el-form-item
                            label="班级" prop="classNum"
                            :rules="[{required: true, message: '班级不能为空'},]"
                    >
                        <el-select v-model.number="sportEventScore.classNum" placeholder="班级">
                            <el-option :key="0" label="班级" :value="0"/>
                            <el-option v-for="item in classList" :key="item" :label="item" :value="item"/>
                        </el-select>
                    </el-form-item>
                </el-col>
            </el-row>
            <el-row :gutter="15">
                <el-col :span="24">
                    <el-form-item
                            label="姓名" prop="name"
                            :rules="[{required: true, message: '姓名不能为空'},{max: 255, message: '姓名不能超过255个字符'},]"
                    >
                        <el-input v-model="sportEventScore.name" placeholder="姓名" maxlength="255"/>
                    </el-form-item>
                </el-col>
            </el-row>
            <el-row :gutter="15">
                <el-col :span="24">
                    <el-form-item
                            label="得分" prop="score"
                            :rules="[{required: true, message: '得分不能为空'},]"
                    >
                        <el-input v-model="sportEventScore.score" placeholder="得分"/>
                    </el-form-item>
                </el-col>
            </el-row>
        </el-form>
        <template #footer>
            <el-space>
                <el-button @click="hide"><i class="iconfont icon-cancel"/>取消</el-button>
                <el-button type="primary" @click="saveGroup"><i class="iconfont icon-save"/>保存</el-button>
            </el-space>
        </template>
    </el-dialog>
</template>

<style scoped>

</style>