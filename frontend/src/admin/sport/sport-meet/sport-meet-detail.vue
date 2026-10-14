<script>
import {post, showSuccess} from "../../../core/prelude.js";

export default {
    name: "sportMeet-detail",
    props: {
        parent: Object,
    },
    data() {
        return {
            visible: false,
            title: "详细",

            sportMeet: {},
        };
    },
    methods: {
        show(id) {
            if (id <= 0) {
                this.title = "运动会新增";
            }

            if (id > 0) {
                this.title = "运动会编辑";
            }

            this.sportMeet = {};

            const that = this;
            post("/api/admin/sport_meet_detail", {
                id: id,
            }, function (res) {
                that.sportMeet = res.sportMeet;
                that.visible = true;
            });
        },
        hide() {
            this.visible = false;
            this.sportMeet = {};
            this.$refs.detailForm.resetFields();
        },
        saveGroup() {
            const that = this;
            this.$refs.detailForm.validate((valid, fields) => {
                if (valid === true) {
                    post("/api/admin/sport_meet_save", that.sportMeet, function (res) {
                        showSuccess(res.message);
                        that.hide();
                        that.parent.loadSportMeetList();
                    });
                }
            });
        },
    },
}
</script>

<template>
    <el-dialog v-model="visible" :title="title" width="620" :draggable="true" :close-on-click-modal="false">
        <el-form ref="detailForm" :model="sportMeet" size="large" label-width="80px" label-position="right">
            <el-row :gutter="15">
                <el-col :span="24">
                    <el-form-item
                            label="名称" prop="name"
                            :rules="[{required: true, message: '名称不能为空'},{max: 255, message: '名称不能超过255个字符'},]"
                    >
                        <el-input v-model="sportMeet.name" placeholder="名称" maxlength="255"/>
                    </el-form-item>
                </el-col>
            </el-row>
            <el-row :gutter="15">
                <el-col :span="24">
                    <el-form-item
                            label="当前举行" prop="current"
                            :rules="[{required: true, message: '当前举行不能为空'},]"
                    >
                        <el-input v-model="sportMeet.current" placeholder="当前举行" maxlength="0"/>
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