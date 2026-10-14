<script>
import {post, showSuccess} from "../../../core/prelude.js";

export default {
    name: "user-detail",
    props: {
        parent: Object,
    },
    data() {
        return {
            visible: false,
            title: "详细",

            user: {},
            statusList: [],
        };
    },
    methods: {
        show(id) {
            if (id <= 0) {
                this.title = "用户新增";
            }

            if (id > 0) {
                this.title = "用户编辑";
            }

            this.user = {};

            const that = this;
            post("/api/admin/user_detail", {
                id: id,
            }, function (res) {
                that.user = res.user;
                that.statusList = res.statusList;

                that.visible = true;
            });
        },
        hide() {
            this.visible = false;
            this.user = {};
            this.$refs.detailForm.resetFields();
        },
        saveGroup() {
            const that = this;
            this.$refs.detailForm.validate((valid, fields) => {
                if (valid === true) {
                    post("/api/admin/user_save", that.user, function (res) {
                        showSuccess(res.message);
                        that.hide();
                        that.parent.loadUserList();
                    });
                }
            });
        },
    },
}
</script>

<template>
    <el-dialog v-model="visible" :title="title" width="620" :draggable="true" :close-on-click-modal="false">
        <el-form ref="detailForm" :model="user" size="large" label-width="80px" label-position="right">
            <el-row :gutter="15">
                <el-col :span="24">
                    <el-form-item
                            label="登录名" prop="loginName"
                            :rules="[{required: true, message: '登录名不能为空'},{max: 128, message: '登录名不能超过128个字符'},]"
                    >
                        <el-input v-model="user.loginName" placeholder="登录名" maxlength="128"/>
                    </el-form-item>
                </el-col>
            </el-row>
            <el-row :gutter="15">
                <el-col :span="24">
                    <el-form-item
                            label="用户名" prop="userName"
                            :rules="[{required: true, message: '用户名不能为空'},{max: 128, message: '用户名不能超过128个字符'},]"
                    >
                        <el-input v-model="user.userName" placeholder="用户名" maxlength="128"/>
                    </el-form-item>
                </el-col>
            </el-row>
            <el-row :gutter="15">
                <el-col :span="24">
                    <el-form-item
                            label="密码" prop="password"
                            :rules="[{required: false},{min: 6, message: '密码不能少于6个字符'},{max: 20, message: '密码不能超过20个字符'},]"
                    >
                        <el-input v-model="user.password" placeholder="密码" minlength="6" maxlength="20"/>
                    </el-form-item>
                </el-col>
            </el-row>
            <el-row :gutter="15">
                <el-col :span="24">
                    <el-form-item
                            label="密码重输" prop="passwordAgain"
                            :rules="[{required: false},{min: 6, message: '密码不能少于6个字符'},{max: 20, message: '密码不能超过20个字符'},]"
                    >
                        <el-input v-model="user.passwordAgain" placeholder="密码重输" minlength="6" maxlength="20"/>
                    </el-form-item>
                </el-col>
            </el-row>
            <el-row :gutter="15">
                <el-col :span="24">
                    <el-form-item
                            label="状态" prop="status"
                            :rules="[{required: true, message: '状态不能为空'},]"
                    >
                        <el-select v-model="user.status" placeholder="状态">
                            <el-option v-for="item in statusList" :key="item.id" :label="item.name" :value="item.id"/>
                        </el-select>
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