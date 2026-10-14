<script>
import {post, showSuccess} from "../../../core/prelude.js";

export default {
    name: "sportMeetAthlete-detail",
    props: {
        parent: Object,
    },
    data() {
        return {
            visible: false,
            title: "详细",

            sportMeetAthlete: {},
        };
    },
    methods: {
        show(id) {
            if (id <= 0) {
                this.title = "运动员新增";
            }

            if (id > 0) {
                this.title = "运动员编辑";
            }

            this.sportMeetAthlete = {};

            const that = this;
            post("/api/admin/sport_meet_athlete_detail", {
                id: id,
            }, function (res) {
                that.sportMeetAthlete = res.sportMeetAthlete;
                that.visible = true;
            });
        },
        hide() {
            this.visible = false;
            this.sportMeetAthlete = {};
            this.$refs.detailForm.resetFields();
        },
        saveGroup() {
            const that = this;
            this.$refs.detailForm.validate((valid, fields) => {
                if (valid === true) {
                    post("/api/admin/sport_meet_athlete_save", that.sportMeetAthlete, function (res) {
                        showSuccess(res.message);
                        that.hide();
                        that.parent.loadSportMeetAthleteList();
                    });
                }
            });
        },
    },
}
</script>

<template>
    <el-dialog v-model="visible" :title="title" width="620" :draggable="true" :close-on-click-modal="false">
        <el-form ref="detailForm" :model="sportMeetAthlete" size="large" label-width="80px" label-position="right">
            <el-row :gutter="15">
                <el-col :span="24">
                    <el-form-item
                            label="运动会" prop="sportMeetId"
                            :rules="[{required: true, message: '运动会不能为空'},]"
                    >
                        <el-input v-model="sportMeetAthlete.sportMeetId" placeholder="运动会" maxlength="0"/>
                    </el-form-item>
                </el-col>
            </el-row>
            <el-row :gutter="15">
                <el-col :span="24">
                    <el-form-item
                            label="年级" prop="grade"
                            :rules="[{required: true, message: '年级不能为空'},]"
                    >
                        <el-input v-model="sportMeetAthlete.grade" placeholder="年级" maxlength="0"/>
                    </el-form-item>
                </el-col>
            </el-row>
            <el-row :gutter="15">
                <el-col :span="24">
                    <el-form-item
                            label="班级" prop="classNum"
                            :rules="[{required: true, message: '班级不能为空'},]"
                    >
                        <el-input v-model="sportMeetAthlete.classNum" placeholder="班级" maxlength="0"/>
                    </el-form-item>
                </el-col>
            </el-row>
            <el-row :gutter="15">
                <el-col :span="24">
                    <el-form-item
                            label="性别" prop="gender"
                            :rules="[{required: true, message: '性别不能为空'},]"
                    >
                        <el-input v-model="sportMeetAthlete.gender" placeholder="性别" maxlength="0"/>
                    </el-form-item>
                </el-col>
            </el-row>
            <el-row :gutter="15">
                <el-col :span="24">
                    <el-form-item
                            label="号码" prop="code"
                            :rules="[{required: true, message: '号码不能为空'},{max: 255, message: '号码不能超过255个字符'},]"
                    >
                        <el-input v-model="sportMeetAthlete.code" placeholder="号码" maxlength="255"/>
                    </el-form-item>
                </el-col>
            </el-row>
            <el-row :gutter="15">
                <el-col :span="24">
                    <el-form-item
                            label="姓名" prop="name"
                            :rules="[{required: true, message: '姓名不能为空'},{max: 255, message: '姓名不能超过255个字符'},]"
                    >
                        <el-input v-model="sportMeetAthlete.name" placeholder="姓名" maxlength="255"/>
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