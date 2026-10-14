<script>
import {post, showSuccess} from "../../../core/prelude.js";

export default {
    name: "group-detail",
    props: {
        parent: Object,
    },
    data() {
        return {
            visible: false,
            title: "详细",

            group: {},
        };
    },
    methods: {
        show(id) {
            if (id <= 0) {
                this.title = "群组新增";
            }

            if (id > 0) {
                this.title = "群组编辑";
            }

            this.group = {};

            const that = this;
            post("/api/admin/group_detail", {
                id: id,
            }, function (res) {
                that.group = res.group;
                that.visible = true;
            });
        },
        hide() {
            this.visible = false;
            this.group = {};
            this.$refs.detailForm.resetFields();
        },
        saveGroup() {
            const that = this;
            this.$refs.detailForm.validate((valid, fields) => {
                if (valid === true) {
                    post("/api/admin/group_save", that.group, function (res) {
                        showSuccess(res.message);
                        that.hide();
                        that.parent.loadGroupList();
                    });
                }
            });
        },
    },
}
</script>

<template>
    <el-dialog v-model="visible" :title="title" width="620" :draggable="true" :close-on-click-modal="false">
        <el-form ref="detailForm" :model="group" size="large" label-width="80px" label-position="right">
            <el-row :gutter="15">
                <el-col :span="24">
                    <el-form-item
                            label="名称" prop="name"
                            :rules="[{required: true, message: '名称不能为空'}, {max: 127, message: '名称不能超过127个字符'},]"
                    >
                        <el-input v-model="group.name" placeholder="名称" maxlength="127"/>
                    </el-form-item>
                </el-col>
            </el-row>
            <el-row :gutter="15">
                <el-col :span="24">
                    <el-form-item
                            label="描述" prop="description"
                            :rules="[{max: 255, message: '描述不能超过255个字符'},]"
                    >
                        <el-input v-model="group.description" placeholder="描述" type="textarea" :rows="3" maxlength="255"/>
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