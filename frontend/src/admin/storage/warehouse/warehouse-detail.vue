<script>
import {post, showSuccess} from "../../../core/prelude.js";

export default {
    name: "warehouse-detail",
    props: {
        parent: Object,
    },
    data() {
        return {
            visible: false,
            title: "详细",

            warehouse: {},
            statusList: [],
        };
    },
    methods: {
        show(id) {
            if (id <= 0) {
                this.title = "仓库新增";
            }

            if (id > 0) {
                this.title = "仓库编辑";
            }

            this.warehouse = {};

            const that = this;
            post("/api/admin/warehouse_detail", {
                id: id,
            }, function (res) {
                that.warehouse = res.warehouse;
                that.statusList = res.statusList;

                that.visible = true;
            });
        },
        hide() {
            this.visible = false;
            this.warehouse = {};
            this.$refs.detailForm.resetFields();
        },
        saveGroup() {
            const that = this;
            this.$refs.detailForm.validate((valid, fields) => {
                if (valid === true) {
                    post("/api/admin/warehouse_save", that.warehouse, function (res) {
                        showSuccess(res.message);
                        that.hide();
                        that.parent.loadWarehouseList();
                    });
                }
            });
        },
    },
}
</script>

<template>
    <el-dialog v-model="visible" :title="title" width="620" :draggable="true" :close-on-click-modal="false">
        <el-form ref="detailForm" :model="warehouse" size="large" label-width="80px" label-position="right">
            <el-row :gutter="15">
                <el-col :span="24">
                    <el-form-item
                            label="编码" prop="code"
                            :rules="[{required: true, message: '编码不能为空'},{max: 20, message: '编码不能超过20个字符'},]"
                    >
                        <el-input v-model="warehouse.code" placeholder="编码" maxlength="20"/>
                    </el-form-item>
                </el-col>
            </el-row>
            <el-row :gutter="15">
                <el-col :span="24">
                    <el-form-item
                            label="名称" prop="name"
                            :rules="[{required: true, message: '名称不能为空'},{max: 200, message: '名称不能超过200个字符'},]"
                    >
                        <el-input v-model="warehouse.name" placeholder="名称" maxlength="200"/>
                    </el-form-item>
                </el-col>
            </el-row>
            <el-row :gutter="15">
                <el-col :span="24">
                    <el-form-item
                            label="描述" prop="description"
                            :rules="[{required: true, message: '描述不能为空'},{max: 300, message: '描述不能超过300个字符'},]"
                    >
                        <el-input v-model="warehouse.description" placeholder="描述" type="textarea" :rows="3" maxlength="300"/>
                    </el-form-item>
                </el-col>
            </el-row>
            <el-row :gutter="15">
                <el-col :span="24">
                    <el-form-item
                            label="状态" prop="status"
                            :rules="[{required: true, message: '状态不能为空'},]"
                    >
                        <el-select v-model="warehouse.status" placeholder="状态">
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