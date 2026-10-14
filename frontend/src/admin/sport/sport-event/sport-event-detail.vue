<script>
import {post, showSuccess} from "../../../core/prelude.js";

export default {
    name: "sportEvent-detail",
    props: {
        parent: Object,
    },
    data() {
        return {
            visible: false,
            title: "详细",

            sportEvent: {},
        };
    },
    methods: {
        show(id) {
            if (id <= 0) {
                this.title = "比赛新增";
            }

            if (id > 0) {
                this.title = "比赛编辑";
            }

            this.sportEvent = {};

            const that = this;
            post("/api/admin/sport_event_detail", {
                id: id,
            }, function (res) {
                that.sportEvent = res.sportEvent;
                that.visible = true;
            });
        },
        hide() {
            this.visible = false;
            this.sportEvent = {};
            this.$refs.detailForm.resetFields();
        },
        saveGroup() {
            const that = this;
            this.$refs.detailForm.validate((valid, fields) => {
                if (valid === true) {
                    post("/api/admin/sport_event_save", that.sportEvent, function (res) {
                        showSuccess(res.message);
                        that.hide();
                        that.parent.loadSportEventList();
                    });
                }
            });
        },
    },
}
</script>

<template>
    <el-dialog v-model="visible" :title="title" width="620" :draggable="true" :close-on-click-modal="false">
        <el-form ref="detailForm" :model="sportEvent" size="large" label-width="80px" label-position="right">
            <el-row :gutter="15">
                <el-col :span="24">
                    <el-form-item
                            label="运动会" prop="sportMeetId"
                            :rules="[{required: true, message: '运动会不能为空'},]"
                    >
                        <el-input v-model="sportEvent.sportMeetId" placeholder="运动会" maxlength="0"/>
                    </el-form-item>
                </el-col>
            </el-row>
            <el-row :gutter="15">
                <el-col :span="24">
                    <el-form-item
                            label="名称" prop="name"
                            :rules="[{required: true, message: '名称不能为空'},{max: 255, message: '名称不能超过255个字符'},]"
                    >
                        <el-input v-model="sportEvent.name" placeholder="名称" maxlength="255"/>
                    </el-form-item>
                </el-col>
            </el-row>
            <el-row :gutter="15">
                <el-col :span="24">
                    <el-form-item
                            label="年级" prop="grade"
                            :rules="[{required: true, message: '年级不能为空'},]"
                    >
                        <el-input v-model="sportEvent.grade" placeholder="年级" maxlength="0"/>
                    </el-form-item>
                </el-col>
            </el-row>
            <el-row :gutter="15">
                <el-col :span="24">
                    <el-form-item
                            label="性别" prop="gender"
                            :rules="[{required: true, message: '性别不能为空'},]"
                    >
                        <el-input v-model="sportEvent.gender" placeholder="性别" maxlength="0"/>
                    </el-form-item>
                </el-col>
            </el-row>
            <el-row :gutter="15">
                <el-col :span="24">
                    <el-form-item
                            label="类型" prop="type"
                            :rules="[{required: true, message: '类型不能为空'},]"
                    >
                        <el-input v-model="sportEvent.type" placeholder="类型" maxlength="0"/>
                    </el-form-item>
                </el-col>
            </el-row>
            <el-row :gutter="15">
                <el-col :span="24">
                    <el-form-item
                            label="排序号" prop="orderNum"
                            :rules="[{required: true, message: '排序号不能为空'},]"
                    >
                        <el-input v-model="sportEvent.orderNum" placeholder="排序号" maxlength="0"/>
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