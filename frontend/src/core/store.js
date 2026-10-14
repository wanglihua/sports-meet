import {reactive} from 'vue';
import {postNoErrorHandleNoMask} from "./prelude.js";

// 全局共享状态和一些配置值
const store = reactive({
    logoTitle: "",
    loadLogoTitle() {
        postNoErrorHandleNoMask("/api/admin/logo_title", {}, function (res) {
            store.logoTitle = res.title;
        });
    },
    navMenu: "",
    navMenuCollapsed: false,

    messageList: [],
    loadMessageList() {
        // 补上这个调用逻辑

        // notify 提示消息内容
    },

    paginationPageSizes: [10, 15, 20, 30, 50, 100],
    paginationDefaultPageSize: 15,
    paginationLayout: "total, sizes, prev, pager, next, jumper",
});

export {store};