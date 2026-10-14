CREATE TABLE tbl_group
(
    id          BIGINT       NOT NULL,
    name        VARCHAR(127) NOT NULL,
    description VARCHAR(255) NOT NULL,
    create_time TIMESTAMP    NOT NULL,
    update_time TIMESTAMP    NOT NULL,

    CONSTRAINT pk_group_id PRIMARY KEY (id)
);


CREATE UNIQUE INDEX ix_group_name ON tbl_group (name);

COMMENT ON TABLE tbl_group IS '群组';
COMMENT ON COLUMN tbl_group.id IS 'id';
COMMENT ON COLUMN tbl_group.name IS '名称';
COMMENT ON COLUMN tbl_group.description IS '描述';
COMMENT ON COLUMN tbl_group.create_time IS '创建时间';
COMMENT ON COLUMN tbl_group.update_time IS '更新时间';
