CREATE TABLE tbl_pass_res_cate
(
    id          BIGINT       NOT NULL,
    name        VARCHAR(127) NOT NULL,
    description VARCHAR(255) NOT NULL,
    ordinal     BIGINT       NOT NULL,
    create_time TIMESTAMP    NOT NULL,
    update_time TIMESTAMP    NOT NULL,

    CONSTRAINT pk_pass_res_cate_id PRIMARY KEY (id)
);


CREATE UNIQUE INDEX ix_pass_res_cate_name ON tbl_pass_res_cate (name);
CREATE INDEX ix_pass_res_cate_ordinal ON tbl_pass_res_cate(ordinal);

COMMENT ON TABLE tbl_pass_res_cate IS '资源类别';
COMMENT ON COLUMN tbl_pass_res_cate.id IS 'id';
COMMENT ON COLUMN tbl_pass_res_cate.name IS '名称';
COMMENT ON COLUMN tbl_pass_res_cate.description IS '描述';
COMMENT ON COLUMN tbl_pass_res_cate.ordinal IS '排序号';
COMMENT ON COLUMN tbl_pass_res_cate.create_time IS '创建时间';
COMMENT ON COLUMN tbl_pass_res_cate.update_time IS '更新时间';
