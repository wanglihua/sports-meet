<script setup>
import {ref} from "vue";
import {useRouter} from "vue-router";
import {postNoErrorHandle, showSuccess} from "./core/prelude.js";

defineOptions({
    name: "login",
});

const router = useRouter();

const loginFormRef = ref(null);

const loginName = ref("");
const password = ref("");
const showError = ref(false);
const errorMessage = ref("");

function login() {
    postNoErrorHandle("/api/admin/login", {
        loginName: loginName.value,
        password: password.value,
    }, function (res) {
        if (res.success === false) {
            showError.value = true;
            errorMessage.value = res.message;
            return;
        }

        showSuccess(res.message);
        router.push("/admin");
    });
}
</script>

<template>
    <div class="login-container">
        <div class="login">
            <div class="login-panel">
                <div class="login-title">用户登录</div>
                <div v-if="showError === true">
                    <el-alert :title="errorMessage" type="error" show-icon style="margin: 10px 0;"/>
                </div>
                <el-form ref="loginFormRef" size="large" label-position="top">
                    <el-form-item label="账号" prop="loginName" :show-message="false">
                        <el-input v-model="loginName" type="text" size="large" class="input-box" input-style="color: rgb(51, 126, 204);" placeholder="请输入账号" minlength="2" maxlength="128"/>
                    </el-form-item>
                    <el-form-item label="密码" prop="password">
                        <el-input v-model="password" type="password" show-password size="large" class="input-box" input-style="color: rgb(51, 126, 204);" placeholder="请输入密码" minlength="2" maxlength="18"/>
                    </el-form-item>
                    <el-form-item>
                        <input type="button" class="login-button" value="登录" @click="login"/>
                    </el-form-item>
                </el-form>
            </div>

        </div>
    </div>
</template>

<style scoped>
.login-container {
    width: 100%;
    height: 100vh;
    display: -webkit-flex;
    display: flex;
}

.login-container .login {
    order: 10;
    flex: 4 0 auto;
    min-width: 328px;
    background-color: white;
    box-shadow: 0 0 5px var(--el-border-color-dark);

    display: flex;
    justify-content: center;
    align-items: center;
}

.login .login-panel {
    min-width: 300px;
    max-width: 628px;
    width: 60%;
    transform: translateY(-40px);
}

.login-panel .login-title {
    font-size: 28px;
    font-weight: 400;
    color: var(--el-text-color-regular);
    margin-bottom: 10px;
}

.login-panel .input-box {
    border: 2px solid var(--el-color-primary);
    border-radius: 10px;
    --el-input-border-color: transparent;
    --el-input-hover-border-color: transparent;
    --el-input-focus-border-color: transparent;
    --el-input-border-radius: 10px;
    color: #4b5190;
}

.login-panel .account-type-group {
    width: 100%;
    display: flex;
    justify-content: space-between;
}

.login-panel .account-type-option {
    --el-radio-font-size: 16px;
    --el-radio-font-weight: 600;
    width: 100px;
    display: block;
    margin: 0;
}

.login-panel .login-button {
    width: 100%;
    height: 38px;
    text-align: center;
    line-height: 38px;
    background: linear-gradient(180deg, var(--el-color-primary-light-3) 0%, var(--el-color-primary-dark-2) 100%);
    box-shadow: 0 7px 16px 0 rgba(43, 64, 215, 0.51);
    opacity: 0.9;
    letter-spacing: 5px;
    color: #fff;
    border: none;
    font-size: 16px;
    font-weight: 600;
    border-radius: 10px;
    cursor: pointer;
}

</style>
