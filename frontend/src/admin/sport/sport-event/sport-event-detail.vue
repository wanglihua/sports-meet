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
            gradeList: [],
            genderList: [],
            typeList: [],
            stageList: [],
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

                that.gradeList = res.gradeList;
                that.genderList = res.genderList;
                that.typeList = res.typeList;
                that.stageList = res.stageList;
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
                            label="年级" prop="grade"
                            :rules="[{required: true, message: '年级不能为空'},]"
                    >
                        <el-select v-model.number="sportEvent.grade" placeholder="年级">
                            <el-option :key="0" label="年级" :value="0"/>
                            <el-option v-for="item in gradeList" :key="item.id" :label="item.name" :value="item.id"/>
                        </el-select>
                    </el-form-item>
                </el-col>
            </el-row>
            <el-row :gutter="15">
                <el-col :span="24">
                    <el-form-item
                            label="性别" prop="gender"
                            :rules="[{required: true, message: '性别不能为空'},]"
                    >
                        <el-select v-model.number="sportEvent.gender" placeholder="性别">
                            <el-option :key="0" label="性别" :value="0"/>
                            <el-option v-for="item in genderList" :key="item.id" :label="item.name" :value="item.id"/>
                        </el-select>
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
                            label="类型" prop="type"
                            :rules="[{required: true, message: '类型不能为空'},]"
                    >
                        <el-select v-model.number="sportEvent.type" placeholder="类型">
                            <el-option :key="0" label="类型" :value="0"/>
                            <el-option v-for="item in typeList" :key="item.id" :label="item.name" :value="item.id"/>
                        </el-select>
                    </el-form-item>
                </el-col>
            </el-row>
            <el-row :gutter="15">
                <el-col :span="24">
                    <el-form-item
                            label="预决赛" prop="stage"
                            :rules="[{required: true, message: '预决赛不能为空'},]"
                    >
                        <el-select v-model.number="sportEvent.stage" placeholder="预决赛">
                            <el-option :key="0" label="预决赛" :value="0"/>
                            <el-option v-for="item in stageList" :key="item.id" :label="item.name" :value="item.id"/>
                        </el-select>
                    </el-form-item>
                </el-col>
            </el-row>
            <el-row :gutter="15">
                <el-col :span="24">
                    <el-form-item
                            label="排序号" prop="orderNum"
                            :rules="[{required: true, message: '排序号不能为空'},]"
                    >
                        <el-input v-model.number="sportEvent.orderNum" type="number" placeholder="排序号" step="10"/>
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