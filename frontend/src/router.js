import {createRouter, createWebHistory} from "vue-router";

import AdminHome from "./admin/admin-home/admin-home.vue";
import AdminLayout from "./admin/admin-layout.vue";
import AdminHomePassword from "./admin/admin-home/admin-home-password.vue";
import AdminRoot from "./admin/admin-root.vue";
import Login from "./login.vue";
import PageNotFound from "./core/page-not-found.vue";
import GroupList from "./admin/auth/group/group-list.vue";
import UserList from "./admin/auth/user/user-list.vue";
import AdminUserList from "./admin/auth/admin-user/admin-user-list.vue";
import PassResList from "./admin/auth/pass-res/pass-res-list.vue";
import UserLoginLogList from "./admin/auth/user-login-log/user-login-log-list.vue";
import JobList from "./admin/system/job/job-list.vue";
import SportMeetList from "./admin/sport/sport-meet/sport-meet-list.vue";
import SportMeetAthleteList from "./admin/sport/sport-meet-athlete/sport-meet-athlete-list.vue";
import SportEventList from "./admin/sport/sport-event/sport-event-list.vue";
import SportEventScoreList from "./admin/sport/sport-event-score/sport-event-score-list.vue";

const routes = [
    {path: "/admin/login", component: Login},
    {
        path: "",
        component: AdminRoot,
        children: [
            {
                path: "",
                component: AdminLayout,
                children: [
                    {path: "", component: AdminHome},
                    {path: "/", component: AdminHome},
                    {path: "/admin", component: AdminHome},
                    {path: "/admin/password", component: AdminHomePassword},
                    {path: "/admin/sport/meet", component: SportMeetList},
                    {path: "/admin/sport/meet/athlete", component: SportMeetAthleteList},
                    {path: "/admin/sport/event", component: SportEventList},
                    {path: "/admin/sport/event/score/:eventId", component: SportEventScoreList},
                    {path: "/admin/group", component: GroupList},
                    {path: "/admin/user", component: UserList},
                    {path: "/admin/admin-user", component: AdminUserList},
                    {path: "/admin/pass-res", component: PassResList},
                    {path: "/admin/user-login-log", component: UserLoginLogList},
                    {path: "/admin/job/list", component: JobList},
                ],
            },
        ],
    },
    {path: "/:pathMatch(.*)*", component: PageNotFound},
]

const router = createRouter({
    history: createWebHistory(),
    routes,
});

export default router;
