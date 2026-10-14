<script>
import {post, showSuccess} from "../../../core/prelude.js";

export default {
    name: "admin-user-add",
    props: {
        parent: Object,
    },
    data() {
        return {
            visible: false,
            title: "管理员新增",

            adminUser: {},
        };
    },
    methods: {
        show() {
            this.title = "管理员新增";
            this.adminUser = {};

            this.visible = true;
        },
        hide() {
            this.visible = false;
            this.adminUser = {};
            this.$refs.addForm.resetFields();
        },
        save() {
            const that = this;
            this.$refs.addForm.validate((valid, fields) => {
                if (valid === true) {
                    post("/api/admin/admin_user_add", {
                        loginName: that.adminUser.loginName,
                    }, function (res) {
                        showSuccess(res.message);
                        that.hide();
                        that.parent.loadAdminUserList();
                    });
                }
            });
        },
    },
}
</script>

<template>
    <el-dialog v-model="visible" :title="title" width="520" :draggable="true" :close-on-click-modal="false">
        <el-form ref="addForm" :model="adminUser" size="large" label-width="80px" label-position="right">
            <el-row :gutter="15">
                <el-col :span="24">
                    <el-form-item
                            label="登录名" prop="loginName"
                            :rules="[{required: true, message: '登录名不能为空'},{max: 128, message: '登录名不能超过128个字符'},]"
                    >
                        <el-input v-model="adminUser.loginName" placeholder="登录名" maxlength="128"/>
                    </el-form-item>
                </el-col>
            </el-row>
        </el-form>
        <template #footer>
            <el-space>
                <el-button @click="hide"><i class="iconfont icon-cancel"/>取消</el-button>
                <el-button type="primary" @click="save"><i class="iconfont icon-save"/>保存</el-button>
            </el-space>
        </template>
    </el-dialog>
</template>

<style scoped>

</style>
