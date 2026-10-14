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
        };
    },
    methods: {
        show(id) {
            if (id <= 0) {
                this.title = "比赛得分新增";
            }

            if (id > 0) {
                this.title = "比赛得分编辑";
            }

            this.sportEventScore = {};

            const that = this;
            post("/api/admin/sport_event_score_detail", {
                id: id,
            }, function (res) {
                that.sportEventScore = res.sportEventScore;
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
                            label="运动会" prop="sportMeetId"
                            :rules="[{required: true, message: '运动会不能为空'},]"
                    >
                        <el-input v-model="sportEventScore.sportMeetId" placeholder="运动会" maxlength="0"/>
                    </el-form-item>
                </el-col>
            </el-row>
            <el-row :gutter="15">
                <el-col :span="24">
                    <el-form-item
                            label="比赛" prop="sportEventId"
                            :rules="[{required: true, message: '比赛不能为空'},]"
                    >
                        <el-input v-model="sportEventScore.sportEventId" placeholder="比赛" maxlength="0"/>
                    </el-form-item>
                </el-col>
            </el-row>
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
                        <el-input v-model="sportEventScore.grade" placeholder="年级" maxlength="0"/>
                    </el-form-item>
                </el-col>
            </el-row>
            <el-row :gutter="15">
                <el-col :span="24">
                    <el-form-item
                            label="班级" prop="classNum"
                            :rules="[{required: true, message: '班级不能为空'},]"
                    >
                        <el-input v-model="sportEventScore.classNum" placeholder="班级" maxlength="0"/>
                    </el-form-item>
                </el-col>
            </el-row>
            <el-row :gutter="15">
                <el-col :span="24">
                    <el-form-item
                            label="性别" prop="gender"
                            :rules="[{required: true, message: '性别不能为空'},]"
                    >
                        <el-input v-model="sportEventScore.gender" placeholder="性别" maxlength="0"/>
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
                        <el-input v-model="sportEventScore.score" placeholder="得分" maxlength="0"/>
                    </el-form-item>
                </el-col>
            </el-row>
            <el-row :gutter="15">
                <el-col :span="24">
                    <el-form-item
                            label="名次" prop="rank"
                            :rules="[{required: true, message: '名次不能为空'},]"
                    >
                        <el-input v-model="sportEventScore.rank" placeholder="名次" maxlength="0"/>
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