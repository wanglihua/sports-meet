CREATE TABLE tbl_group_pass_res
(
    id          BIGINT    NOT NULL,
    group_id    BIGINT    NOT NULL,
    pass_res_id BIGINT    NOT NULL,
    create_time TIMESTAMP NOT NULL,

    CONSTRAINT pk_group_pass_res_id PRIMARY KEY (id),
    CONSTRAINT fk_group_pass_res_group_id FOREIGN KEY (group_id) REFERENCES tbl_group (id),
    CONSTRAINT fk_group_pass_res_pass_res_id FOREIGN KEY (pass_res_id) REFERENCES tbl_pass_res (id)
);

CREATE UNIQUE INDEX ix_group_pass_res_gp ON tbl_group_pass_res (group_id, pass_res_id);

COMMENT ON TABLE tbl_group_pass_res IS '群组资源授权';
COMMENT ON COLUMN tbl_group_pass_res.id IS 'Id';
COMMENT ON COLUMN tbl_group_pass_res.group_id IS '群组';
COMMENT ON COLUMN tbl_group_pass_res.pass_res_id IS '资源';
COMMENT ON COLUMN tbl_group_pass_res.create_time IS '创建时间';
