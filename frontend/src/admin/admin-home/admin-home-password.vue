<script setup>
import {onMounted, reactive, ref} from "vue";
import PageHeader from "../page-header.vue";
import {post, showSuccess} from "../../core/prelude.js";

defineOptions({
    name: "admin-home-password",
});

const formRef = ref(null);

const form = reactive({
    loginName: "",
    userName: "",
    oldPassword: "",
    password: "",
    passwordAgain: "",
});

onMounted(() => {
    post("/api/admin/password_change_show", {}, function (res) {
        form.loginName = res.loginName;
        form.userName = res.userName;
        form.oldPassword = "";
        form.password = "";
        form.passwordAgain = "";
    });
});

function submitForm() {
    formRef.value.validate((valid) => {
        if (valid === true) {
            post("/api/admin/password_change_save", {
                oldPassword: form.oldPassword,
                password: form.password,
                passwordAgain: form.passwordAgain,
            }, function (res) {
                // form.oldPassword = "";
                // form.password = "";
                // form.passwordAgain = "";
                // formRef.value.clearValidate();
                showSuccess(res.message);
            });
        }
    });
}
</script>

<template>
    <page-header menu="admin-home">
        <el-breadcrumb-item>修改密码</el-breadcrumb-item>
    </page-header>
    <div class="page-main">
        <div class="page-action">
            <el-space>
                <el-button type="primary" @click="submitForm"><i class="iconfont icon-save"/>保存</el-button>
            </el-space>
        </div>
        <div class="page-query"></div>
        <div class="page-data">
            <div style="width: 600px;">
                <el-form ref="formRef" :model="form" size="large" label-width="80px" label-position="right">
                    <el-row :gutter="15">
                        <el-col :span="24">
                            <el-form-item label="登录名" prop="loginName">
                                <el-input v-model="form.loginName" placeholder="登录名" disabled/>
                            </el-form-item>
                        </el-col>
                    </el-row>
                    <el-row :gutter="15">
                        <el-col :span="24">
                            <el-form-item label="用户名" prop="userName">
                                <el-input v-model="form.userName" placeholder="用户名" disabled/>
                            </el-form-item>
                        </el-col>
                    </el-row>
                    <el-row :gutter="15">
                        <el-col :span="24">
                            <el-form-item
                                label="原密码" prop="oldPassword"
                                :rules="[
                                    {required: true, message: '原密码不能为空'},
                                    {min: 6, message: '原密码最短不能少于6个字符'},
                                    {max: 18, message: '原密码不能超过20个字符'},
                                ]"
                            >
                                <el-input type="password" v-model="form.oldPassword" placeholder="原密码" :show-password="true" minlength="6" maxlength="20"/>
                            </el-form-item>
                        </el-col>
                    </el-row>
                    <el-row :gutter="15">
                        <el-col :span="24">
                            <el-form-item
                                label="新密码" prop="password"
                                :rules="[
                                    {required: true, message: '密码不能为空'},
                                    {min: 6, message: '密码最短不能少于6个字符'},
                                    {max: 18, message: '密码不能超过20个字符'},
                                ]"
                            >
                                <el-input type="password" v-model="form.password" placeholder="密码" :show-password="true" minlength="6" maxlength="20"/>
                            </el-form-item>
                        </el-col>
                    </el-row>
                    <el-row :gutter="15">
                        <el-col :span="24">
                            <el-form-item
                                label="密码校对" prop="passwordAgain"
                                :rules="[
                                    {required: true, message: '密码校对不能为空'},
                                    {min: 6, message: '密码校对最短不能少于6个字符'},
                                    {max: 18, message: '密码校对不能超过20个字符'},
                                ]"
                            >
                                <el-input type="password" v-model="form.passwordAgain" placeholder="密码校对" :show-password="true" maxlength="20"/>
                            </el-form-item>
                        </el-col>
                    </el-row>
                </el-form>
            </div>
        </div>
    </div>
</template>

<style scoped>

</style>
