<script>
import mqtt from "mqtt";
import {getMqttUrl, postNoMask, postNoErrorHandleNoMask, store} from "../../../core/prelude.js";
import PageHeader from "../../page-header.vue";

let mqttClient = null;

export default {
    name: "job-list",
    components: {
        PageHeader,
    },
    data() {
        return {
            store,
            nameQuery: "",
            jobList: [],
            jobCount: 0,
        };
    },
    created() {
        this.connectMqtt();
        this.loadJobList();
    },
    unmounted() {
        if (mqttClient) {
            mqttClient.end();
        }
    },
    methods: {
        connectMqtt() {
            const that = this;
            postNoErrorHandleNoMask("/api/admin/job_data", {}, function (res) {
                const jobStatusTopic = res.jobStatusTopic;

                mqttClient = mqtt.connect(getMqttUrl());

                mqttClient.on("connect", () => {
                    mqttClient.subscribe(jobStatusTopic);
                });

                mqttClient.on("message", (topic, message) => {
                    if (topic === jobStatusTopic) {
                        that.loadJobList();
                    }
                });
            });
        },
        loadJobList() {
            const that = this;
            postNoMask("/api/admin/job_list", {
                name: that.nameQuery,
            }, function (res) {
                that.jobList = res.jobList;
                that.jobCount = res.jobCount;
            });
        },
    },
}
</script>

<template>
    <page-header menu="system_job">
        <el-breadcrumb-item>定时任务</el-breadcrumb-item>
    </page-header>
    <div class="page-main">
        <div class="page-action">
            <el-space>
                <el-button type="primary" plain @click="loadJobList">
                    <i class="iconfont icon-refresh"/>刷新
                </el-button>
            </el-space>
        </div>
        <div class="page-query">
            <el-space>
                <el-input v-model="nameQuery" style="width: 280px" placeholder="任务名称查询">
                    <template #prepend>任务名称</template>
                </el-input>
                <el-button type="default" plain @click="loadJobList"><i class="iconfont icon-search"/>查询</el-button>
            </el-space>
        </div>
        <div class="page-data">
            <div>
                <el-table :data="jobList" size="large" stripe style="width: 100%">
                    <el-table-column type="index" label="序号" width="60" align="center"/>
                    <el-table-column prop="name" label="任务名称" width="250"/>
                    <el-table-column prop="status" label="状态" width="150">
                        <template #default="cell">
                            <el-tag :type="cell.row.statusTag">{{ cell.row.statusName }}</el-tag>
                        </template>
                    </el-table-column>
                    <el-table-column prop="message" label="消息" width="300"/>
                    <el-table-column prop="prevTime" label="上次执行时间" width="200"/>
                    <el-table-column prop="nextTime" label="下次执行时间" width="200"/>
                    <el-table-column prop="id" label="">
                        <template #default>
                            <span></span>
                        </template>
                    </el-table-column>

                    <template #empty>
                        <div class="data-empty">
                            <span>当前没有符合要求的数据</span>
                        </div>
                    </template>
                </el-table>
            </div>
        </div>
    </div>
</template>

<style scoped>

</style>
