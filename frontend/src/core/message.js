import {markRaw} from "vue";
import {ElMessage, ElMessageBox} from "element-plus";
import IconInfo from "./icon-info.vue";
import IconQuestion from "./icon-question.vue";
import IconSuccess from "./icon-success.vue";

const showSuccess = (message) => {
    /*

    import {ElNotification} from "element-plus"

    if (!title) {
        title = "成功";
    }

    ElNotification({
        title: title,
        message: message,
        type: "success",
    });

     */


    ElMessage({
        message: message,
        type: "success",
    });
};

const showError = (message, title, fn) => {
    if (!title) {
        title = "错误";
    }

    ElMessageBox.alert(
        message,
        title,
        {
            confirmButtonText: "确认",
            showCancelButton: false,
            type: "error",
            draggable: true,
            // center: true,
            closeOnClickModal: false,
            // buttonSize: "large",
        }
    ).then(() => {
        if (fn) {
            fn();
        }
    });
};

const showConfirm = (message, fn, title) => {
    if (!title) {
        title = "确认";
    }

    ElMessageBox.confirm(
        message,
        title,
        {
            confirmButtonText: "确认",
            cancelButtonText: "取消",
            type: "info",
            draggable: true,
            closeOnClickModal: false,
            icon: markRaw(IconQuestion),
        }
    ).then(() => {
        if (fn) {
            fn();
        }
    }).catch(() => {

    })
};

const showInfo = (message, fn, title) => {
    if (!title) {
        title = "提示";
    }

    ElMessageBox.alert(message, title, {
        confirmButtonText: "确认",
        type: 'info',
        draggable: true,
        closeOnClickModal: false,
        icon: markRaw(IconInfo),
        callback: () => {
            if (fn) {
                fn();
            }
        },
    }).then(() => {
    }).catch(() => {
    });
};

const showInfoSuccess = (message, fn, title) => {
    if (!title) {
        title = "成功";
    }

    ElMessageBox.alert(message, title, {
        confirmButtonText: "确认",
        type: 'info',
        draggable: true,
        closeOnClickModal: false,
        icon: markRaw(IconSuccess),
        callback: () => {
            if (fn) {
                fn();
            }
        },
    }).then(() => {
    }).catch(() => {
    });
};

export {showConfirm, showError, showInfo, showInfoSuccess, showSuccess};