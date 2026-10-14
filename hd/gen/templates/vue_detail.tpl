<script>
import {post, showSuccess} from "../../../core/prelude.js";

export default {
    name: "{{ entity.NameCamelCase }}-detail",
    props: {
        parent: Object,
    },
    data() {
        return {
            visible: false,
            title: "详细",

            {{ entity.NameCamelCase }}: {},
        };
    },
    methods: {
        show(id) {
            if (id <= 0) {
                this.title = "{{ entity.Comment }}新增";
            }

            if (id > 0) {
                this.title = "{{ entity.Comment }}编辑";
            }

            this.{{ entity.NameCamelCase }} = {};

            const that = this;
            post("/api/admin/{{ entity.NameSnakeCase }}_detail", {
                id: id,
            }, function (res) {
                that.{{ entity.NameCamelCase }} = res.{{ entity.NameCamelCase }};
                that.visible = true;
            });
        },
        hide() {
            this.visible = false;
            this.{{ entity.NameCamelCase }} = {};
            this.$refs.detailForm.resetFields();
        },
        saveGroup() {
            const that = this;
            this.$refs.detailForm.validate((valid, fields) => {
                if (valid === true) {
                    post("/api/admin/{{ entity.NameSnakeCase }}_save", that.{{ entity.NameCamelCase }}, function (res) {
                        showSuccess(res.message);
                        that.hide();
                        that.parent.load{{ entity.NamePascalCase }}List();
                    });
                }
            });
        },
    },
}
</script>

<template>
    <el-dialog v-model="visible" :title="title" width="620" :draggable="true" :close-on-click-modal="false">
        <el-form ref="detailForm" :model="{{ entity.NameCamelCase }}" size="large" label-width="80px" label-position="right">{% for field in fieldListWithoutIdCreateUpdateTime %}
            <el-row :gutter="15">
                <el-col :span="24">
                    <el-form-item
                            label="{{ field.Comment }}" prop="{{ field.NameCamelCase }}"
                            :rules="{% if field.Nullable == false %}[{required: true, message: '{{ field.Comment }}不能为空'},{% endif %}{% if field.Type == "string" %}{max: {{ field.Length }}, message: '{{ field.Comment }}不能超过{{ field.Length }}个字符'},{% endif %}]"
                    >
                        <el-input v-model="{{ entity.NameCamelCase }}.{{ field.NameCamelCase }}" placeholder="{{ field.Comment }}" maxlength="{{ field.Length }}"/>
                    </el-form-item>
                </el-col>
            </el-row>{% endfor %}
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