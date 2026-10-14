CREATE TABLE tbl_pass_res
(
    id          BIGINT       NOT NULL,
    cate_id     BIGINT       NOT NULL,
    name        VARCHAR(127) NOT NULL,
    description VARCHAR(255) NOT NULL,
    ordinal     BIGINT       NOT NULL,
    create_time TIMESTAMP    NOT NULL,
    update_time TIMESTAMP    NOT NULL,

    CONSTRAINT pk_pass_res_id PRIMARY KEY (id),
    CONSTRAINT fk_pass_res_cate_id FOREIGN KEY (cate_id) REFERENCES tbl_pass_res_cate (id)
);

CREATE INDEX ix_pass_res_cate_id ON tbl_pass_res (cate_id);
CREATE INDEX ix_pass_res_ordinal ON tbl_pass_res(ordinal);

COMMENT ON TABLE tbl_pass_res IS '权限资源';
COMMENT ON COLUMN tbl_pass_res.id IS 'id';
COMMENT ON COLUMN tbl_pass_res.cate_id IS '类别';
COMMENT ON COLUMN tbl_pass_res.name IS '名称';
COMMENT ON COLUMN tbl_pass_res.description IS '描述';
COMMENT ON COLUMN tbl_pass_res.ordinal IS '排序号';
COMMENT ON COLUMN tbl_pass_res.create_time IS '创建时间';
COMMENT ON COLUMN tbl_pass_res.update_time IS '更新时间';
