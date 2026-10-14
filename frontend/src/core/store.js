import {reactive} from 'vue';

// 全局共享状态和一些配置值
const store = reactive({
    currentSportMeetName: "",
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